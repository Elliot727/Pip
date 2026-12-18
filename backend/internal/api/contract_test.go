package api

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/game"
)

// Update the golden file: go test -short ./internal/api/ -run Contract -update
var updateContract = flag.Bool("update", false, "update testdata/api_contract.json")

type contractEntry struct {
	Method string              `json:"method"`
	Path   string              `json:"path"`
	Status int                 `json:"status"`
	Keys   []string            `json:"keys"`
	Nested map[string][]string `json:"nested,omitempty"`
}

func TestContractRoutesDocumented(t *testing.T) {
	registered := registeredRoutes(t)
	readme := readmeRoutes(t)
	for _, r := range registered {
		if !readme[r] {
			t.Errorf("route %s missing from README API table", r)
		}
	}
	for r := range readme {
		if !containsRoute(registered, r) {
			t.Errorf("README API table has %s, not registered in server.go", r)
		}
	}
}

func TestContractSnapshot(t *testing.T) {
	registered := registeredRoutes(t)
	database := db.OpenTest(t)
	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Errorf("close db: %v", err)
		}
	})
	store := game.NewStore(database)
	h := New(store).Handler()

	if err := database.AddCuratedQuizPosition(quizOpeningXGID(), [2]int{3, 1}, "core"); err != nil {
		t.Fatal(err)
	}

	xg, err := os.ReadFile(filepath.Join("testdata", "xg", "opening-31.txt"))
	if err != nil {
		t.Fatal(err)
	}
	importRec := doRaw(t, h, http.MethodPost, "/api/v1/import/xg", "text/plain", xg)
	if importRec.Code != http.StatusOK {
		t.Fatalf("import xg: %d %s", importRec.Code, importRec.Body.String())
	}
	var imported struct {
		ID string `json:"id"`
	}
	decodeJSON(t, importRec, &imported)
	if imported.ID == "" {
		t.Fatal("import xg missing id")
	}

	mat, err := os.ReadFile(filepath.Join("testdata", "imports", "sample.mat"))
	if err != nil {
		t.Fatal(err)
	}

	startRec := doJSON(t, h, http.MethodPost, "/api/v1/game/start", map[string]any{
		"difficulty": "basic",
		"seed":       int64(1),
	})
	if startRec.Code != http.StatusOK {
		t.Fatalf("start: %d %s", startRec.Code, startRec.Body.String())
	}
	var started map[string]any
	decodeJSON(t, startRec, &started)
	gameID, _ := started["id"].(string)
	if gameID == "" {
		t.Fatal("start missing id")
	}
	plays := firstLegalPlays(started)

	type probe struct {
		method, route, path, contentType string
		body                             any
		raw                              []byte
	}
	badJSON := []byte("{")
	stateless := []probe{
		{method: "GET", route: "/health", path: "/health"},
		{method: "POST", route: "/api/auth/signup", path: "/api/auth/signup", body: map[string]any{"handle": "contract_user", "password": "password10"}},
		{method: "POST", route: "/api/auth/signin", path: "/api/auth/signin", body: map[string]any{"handle": "nope", "password": "password10"}},
		{method: "POST", route: "/api/auth/signout", path: "/api/auth/signout"},
		{method: "GET", route: "/api/auth/me", path: "/api/auth/me"},
		{method: "POST", route: "/api/auth/import-local", path: "/api/auth/import-local"},
		{method: "GET", route: "/api/profiles/me", path: "/api/profiles/me"},
		{method: "PATCH", route: "/api/profiles/me", path: "/api/profiles/me", body: map[string]any{"country": "GB"}},
		{method: "GET", route: "/api/profiles/{handle}", path: "/api/profiles/contract_user"},
		{method: "GET", route: "/api/profiles/{handle}", path: "/api/profiles/nobody_here"},
		{method: "POST", route: "/api/v1/position/parse", path: "/api/v1/position/parse", body: map[string]any{"xgid": quizOpeningXGID()}},
		{method: "POST", route: "/api/v1/position/parse", path: "/api/v1/position/parse", body: map[string]any{"xgid": "nope"}},
		{method: "POST", route: "/api/v1/position/encode", path: "/api/v1/position/encode", body: startingMovesBody()},
		{method: "POST", route: "/api/v1/position/encode", path: "/api/v1/position/encode", raw: badJSON, contentType: "application/json"},
		{method: "POST", route: "/api/v1/apply", path: "/api/v1/apply", body: map[string]any{
			"position": startingMovesBody(),
			"plays":    []bg.Play{{From: 8, To: 5}, {From: 6, To: 5}},
		}},
		{method: "POST", route: "/api/v1/apply", path: "/api/v1/apply", raw: badJSON, contentType: "application/json"},
		{method: "POST", route: "/api/v1/moves", path: "/api/v1/moves", body: startingMovesBody()},
		{method: "POST", route: "/api/v1/moves", path: "/api/v1/moves", raw: badJSON, contentType: "application/json"},
		{method: "POST", route: "/api/v1/analyze", path: "/api/v1/analyze", body: nestedOpening()},
		{method: "POST", route: "/api/v1/analyze", path: "/api/v1/analyze", raw: badJSON, contentType: "application/json"},
		{method: "GET", route: "/api/v1/history", path: "/api/v1/history"},
		{method: "GET", route: "/api/v1/history", path: "/api/v1/history?result=nope"},
		{method: "GET", route: "/api/v1/history/details", path: "/api/v1/history/details"},
		{method: "GET", route: "/api/v1/history/details", path: "/api/v1/history/details?result=nope"},
		{method: "GET", route: "/api/v1/history/{id}", path: "/api/v1/history/" + imported.ID},
		{method: "POST", route: "/api/v1/import/xg", path: "/api/v1/import/xg", raw: xg, contentType: "text/plain"},
		{method: "POST", route: "/api/v1/import/xg", path: "/api/v1/import/xg", raw: []byte("nope"), contentType: "text/plain"},
		{method: "POST", route: "/api/v1/import/mat", path: "/api/v1/import/mat", raw: mat, contentType: "text/plain"},
		{method: "POST", route: "/api/v1/import/mat", path: "/api/v1/import/mat", raw: []byte("nope"), contentType: "text/plain"},
		{method: "GET", route: "/api/v1/bots", path: "/api/v1/bots"},
		{method: "GET", route: "/api/v1/config/grades", path: "/api/v1/config/grades"},
		{method: "GET", route: "/api/v1/trainer/opening", path: "/api/v1/trainer/opening?d1=3&d2=1"},
		{method: "GET", route: "/api/v1/trainer/opening", path: "/api/v1/trainer/opening?d1=9&d2=1"},
		{method: "GET", route: "/api/v1/quiz/next", path: "/api/v1/quiz/next?source=ranked"},
		{method: "GET", route: "/api/v1/quiz/next", path: "/api/v1/quiz/next?source=nope"},
		{method: "POST", route: "/api/v1/quiz/answer", path: "/api/v1/quiz/answer", body: quizBody(quizOpeningXGID(), [2]int{3, 1}, []bg.Play{{From: 8, To: 5}, {From: 6, To: 5}})},
		{method: "POST", route: "/api/v1/quiz/answer", path: "/api/v1/quiz/answer", raw: badJSON, contentType: "application/json"},
		{method: "GET", route: "/api/v1/quiz/rating", path: "/api/v1/quiz/rating"},
		{method: "GET", route: "/api/v1/quiz/rating", path: "/api/v1/quiz/rating?limit=nope"},
		{method: "POST", route: "/api/v1/spectate", path: "/api/v1/spectate", body: map[string]any{
			"whiteDifficulty": "random",
			"blackDifficulty": "random",
			"seed":            int64(1),
		}},
		{method: "POST", route: "/api/v1/spectate", path: "/api/v1/spectate", body: map[string]any{"whiteDifficulty": "nope"}},
		{method: "GET", route: "/api/v1/nope", path: "/api/v1/nope"},
		{method: "DELETE", route: "/api/v1/history/x", path: "/api/v1/history/x"},
	}
	live := []probe{
		{method: "POST", route: "/api/v1/game/start", path: "/api/v1/game/start", body: map[string]any{"difficulty": "basic", "seed": int64(1)}},
		{method: "POST", route: "/api/v1/game/start", path: "/api/v1/game/start", body: map[string]any{"difficulty": "nope"}},
		{method: "GET", route: "/api/v1/game/{id}", path: "/api/v1/game/" + gameID},
		{method: "POST", route: "/api/v1/xgid/encode", path: "/api/v1/xgid/encode", body: map[string]any{"id": gameID}},
		{method: "POST", route: "/api/v1/xgid/encode", path: "/api/v1/xgid/encode", body: map[string]any{}},
		{method: "POST", route: "/api/v1/game/{id}/move", path: "/api/v1/game/" + gameID + "/move", raw: badJSON, contentType: "application/json"},
		{method: "POST", route: "/api/v1/game/{id}/move", path: "/api/v1/game/" + gameID + "/move", body: map[string]any{"plays": plays}},
		{method: "POST", route: "/api/v1/game/{id}/double", path: "/api/v1/game/" + gameID + "/double"},
		{method: "POST", route: "/api/v1/game/{id}/roll", path: "/api/v1/game/" + gameID + "/roll"},
		{method: "POST", route: "/api/v1/game/{id}/take", path: "/api/v1/game/" + gameID + "/take"},
		{method: "POST", route: "/api/v1/game/{id}/drop", path: "/api/v1/game/" + gameID + "/drop"},
		{method: "POST", route: "/api/v1/game/{id}/resign", path: "/api/v1/game/" + gameID + "/resign", raw: badJSON, contentType: "application/json"},
		{method: "POST", route: "/api/v1/game/{id}/resign", path: "/api/v1/game/" + gameID + "/resign", body: map[string]any{}},
		{method: "POST", route: "/api/v1/game/xgid", path: "/api/v1/game/xgid", body: map[string]any{"xgid": quizOpeningXGID(), "difficulty": "basic"}},
		{method: "POST", route: "/api/v1/game/xgid", path: "/api/v1/game/xgid", body: map[string]any{"xgid": "nope", "difficulty": "basic"}},
		{method: "GET", route: "/api/v1/ratings", path: "/api/v1/ratings"},
		{method: "GET", route: "/api/v1/ratings/human/history", path: "/api/v1/ratings/human/history"},
		{method: "GET", route: "/api/v1/ratings/human/history", path: "/api/v1/ratings/human/history?limit=nope"},
	}
	probes := append(stateless, live...)

	got := make([]contractEntry, 0, len(probes))
	seen := map[string]bool{}
	for _, p := range probes {
		rec := doProbe(t, h, p.method, p.path, p.contentType, p.body, p.raw)
		keys, nested := responseShape(rec.Body.Bytes())
		got = append(got, contractEntry{
			Method: p.method,
			Path:   p.route,
			Status: rec.Code,
			Keys:   keys,
			Nested: nested,
		})
		seen[p.method+" "+p.route] = true
	}
	for _, r := range registered {
		if !seen[r] {
			t.Errorf("registered route %s has no snapshot probe", r)
		}
	}

	goldenPath := filepath.Join("testdata", "api_contract.json")
	out, err := json.MarshalIndent(got, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	out = append(out, '\n')
	if *updateContract {
		if err := os.WriteFile(goldenPath, out, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(goldenPath)
	if err != nil {
		t.Fatalf("read golden: %v (run go test -short ./internal/api/ -run Contract -update)", err)
	}
	if !bytes.Equal(want, out) {
		t.Fatalf("api contract mismatch (-golden +got)\n%s", contractDiff(string(want), string(out)))
	}
}

func doProbe(t *testing.T, h http.Handler, method, path, contentType string, body any, raw []byte) *httptest.ResponseRecorder {
	t.Helper()
	if raw != nil {
		ct := contentType
		if ct == "" {
			ct = "application/json"
		}
		return doRaw(t, h, method, path, ct, raw)
	}
	return doJSON(t, h, method, path, body)
}

func doRaw(t *testing.T, h http.Handler, method, path, contentType string, body []byte) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func firstLegalPlays(state map[string]any) any {
	moves, _ := state["legalMoves"].([]any)
	if len(moves) == 0 {
		return []any{}
	}
	m, _ := moves[0].(map[string]any)
	if m == nil {
		return []any{}
	}
	if plays, ok := m["plays"]; ok {
		return plays
	}
	return []any{}
}

func responseShape(body []byte) ([]string, map[string][]string) {
	trim := bytes.TrimSpace(body)
	if len(trim) == 0 {
		return []string{}, nil
	}
	var v any
	if err := json.Unmarshal(trim, &v); err != nil {
		return []string{}, nil
	}
	nested := map[string][]string{}
	var keys []string
	switch root := v.(type) {
	case map[string]any:
		keys = sortedKeys(root)
		collectNested("", root, nested, 0)
	case []any:
		merged := mergeObjects(root)
		keys = sortedKeys(merged)
		collectNested("", merged, nested, 0)
	default:
		keys = []string{}
	}
	if len(nested) == 0 {
		nested = nil
	}
	return keys, nested
}

func collectNested(prefix string, obj map[string]any, out map[string][]string, depth int) {
	if depth >= 2 {
		return
	}
	for _, k := range sortedKeys(obj) {
		path := k
		if prefix != "" {
			path = prefix + "." + k
		}
		switch child := obj[k].(type) {
		case map[string]any:
			out[path] = sortedKeys(child)
			collectNested(path, child, out, depth+1)
		case []any:
			merged := mergeObjects(child)
			if len(merged) == 0 {
				continue
			}
			out[path] = sortedKeys(merged)
			collectNested(path, merged, out, depth+1)
		}
	}
}

func mergeObjects(items []any) map[string]any {
	merged := map[string]any{}
	for _, item := range items {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		for k, v := range m {
			cur, exists := merged[k]
			if !exists {
				merged[k] = v
				continue
			}
			curArr, curOK := cur.([]any)
			nextArr, nextOK := v.([]any)
			if curOK && nextOK {
				merged[k] = append(curArr, nextArr...)
			}
		}
	}
	return merged
}

func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func registeredRoutes(t *testing.T) []string {
	t.Helper()
	src, err := os.ReadFile(filepath.Join(packageDir(), "server.go"))
	if err != nil {
		t.Fatal(err)
	}
	re := regexp.MustCompile(`mux\.HandleFunc\("([A-Z]+) ([^"]+)"`)
	matches := re.FindAllStringSubmatch(string(src), -1)
	if len(matches) == 0 {
		t.Fatal("no HandleFunc routes in server.go")
	}
	out := make([]string, 0, len(matches))
	seen := map[string]bool{}
	for _, m := range matches {
		r := m[1] + " " + m[2]
		if seen[r] {
			continue
		}
		seen[r] = true
		out = append(out, r)
	}
	return out
}

func readmeRoutes(t *testing.T) map[string]bool {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(packageDir(), "..", "..", "..", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	re := regexp.MustCompile("(?m)^\\|\\s*([A-Z]+)\\s*\\|\\s*`(/[^`]+)`\\s*\\|")
	out := map[string]bool{}
	for _, m := range re.FindAllStringSubmatch(string(raw), -1) {
		out[m[1]+" "+m[2]] = true
	}
	if len(out) == 0 {
		t.Fatal("no API table rows in README.md")
	}
	return out
}

func containsRoute(routes []string, want string) bool {
	for _, r := range routes {
		if r == want {
			return true
		}
	}
	return false
}

func packageDir() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "."
	}
	return filepath.Dir(file)
}

func contractDiff(want, got string) string {
	wlines := strings.Split(want, "\n")
	glines := strings.Split(got, "\n")
	n := len(wlines)
	if len(glines) > n {
		n = len(glines)
	}
	var b strings.Builder
	shown := 0
	for i := 0; i < n && shown < 80; i++ {
		var w, g string
		if i < len(wlines) {
			w = wlines[i]
		}
		if i < len(glines) {
			g = glines[i]
		}
		if w == g {
			continue
		}
		fmt.Fprintf(&b, "- %s\n+ %s\n", w, g)
		shown++
	}
	if b.Len() == 0 {
		return "(no line diff; trailing whitespace?)"
	}
	return b.String()
}
