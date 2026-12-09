package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/game"
	"github.com/Elliot727/pip-backend/internal/gamelog"
	"github.com/Elliot727/pip-backend/internal/rating"
)

func TestImportXGFixture(t *testing.T) {
	store, h := newHandler(t)
	raw, err := os.ReadFile(filepath.Join("testdata", "xg", "opening-31.txt"))
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/import/xg", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "text/plain")
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	var detail struct {
		ID          string `json:"id"`
		BotName     string `json:"botName"`
		PlyCount    int    `json:"plyCount"`
		GradeCounts struct {
			Top int `json:"top"`
		} `json:"gradeCounts"`
		Log struct {
			Events []struct {
				Kind     int  `json:"kind"`
				Side     int  `json:"side"`
				Decision bool `json:"decision"`
			} `json:"events"`
		} `json:"log"`
	}
	decodeJSON(t, rec, &detail)
	if detail.ID == "" || detail.BotName != game.ImportBotName {
		t.Fatalf("detail %+v", detail)
	}
	if detail.PlyCount != 1 {
		t.Fatalf("plyCount %d", detail.PlyCount)
	}
	if detail.GradeCounts.Top < 1 {
		t.Fatalf("expected a graded White decision, grades %+v events %+v", detail.GradeCounts, detail.Log.Events)
	}
	got, err := store.GetHistory(detail.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Log == nil || len(got.Log.Events) < 2 {
		t.Fatalf("log %+v", got.Log)
	}
	var turn gamelog.Event
	for _, e := range got.Log.Events {
		if e.Kind == gamelog.KindTurn {
			turn = e
			break
		}
	}
	if turn.Side != gamelog.SideWhite || !turn.Decision || len(turn.Candidates) == 0 {
		t.Fatalf("turn %+v", turn)
	}
	sum, err := store.Ratings()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range sum.Players {
		if p.ID == rating.HumanID && p.Games != 0 {
			t.Fatalf("import rated the human: games=%d", p.Games)
		}
	}
}

func TestImportXGMalformed(t *testing.T) {
	_, h := newHandler(t)
	rec := doJSON(t, h, http.MethodPost, "/api/v1/import/xg", map[string]string{"text": "XGID=nope"})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "XGID") && !strings.Contains(rec.Body.String(), "no XGID") {
		t.Fatalf("body %s", rec.Body.String())
	}
}

func TestImportXGIllegalMove(t *testing.T) {
	_, h := newHandler(t)
	before := bg.NewStartingBoard()
	before.Turn = bg.White
	before.SetDice(3, 1)
	after := bg.NewStartingBoard()
	after.Turn = bg.Black
	after.Points[24] = 0
	dump := bg.EncodeXGID(&before) + "\n" + bg.EncodeXGID(&after) + "\n"
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/import/xg", strings.NewReader(dump))
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "XGID 2") {
		t.Fatalf("body %s", rec.Body.String())
	}
}

func TestImportXGBinary(t *testing.T) {
	_, h := newHandler(t)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/import/xg", bytes.NewReader([]byte{'X', 'G', 0, 1, 2}))
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "binary") {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
}

func TestImportXGJSONBody(t *testing.T) {
	_, h := newHandler(t)
	raw, err := os.ReadFile(filepath.Join("testdata", "xg", "opening-31.txt"))
	if err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal(map[string]string{"text": string(raw)})
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/import/xg", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
}

func TestImportMATFixture(t *testing.T) {
	store, h := newHandler(t)
	raw, err := os.ReadFile(filepath.Join("testdata", "imports", "sample.mat"))
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/import/mat", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "text/plain")
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Games []struct {
			ID          string `json:"id"`
			BotName     string `json:"botName"`
			Source      string `json:"source"`
			Winner      string `json:"winner"`
			PlyCount    int    `json:"plyCount"`
			GradeCounts struct {
				Top int `json:"top"`
			} `json:"gradeCounts"`
		} `json:"games"`
	}
	decodeJSON(t, rec, &body)
	if len(body.Games) != 2 {
		t.Fatalf("games %d body %s", len(body.Games), rec.Body.String())
	}
	g := body.Games[0]
	if g.ID == "" || g.Source != game.ImportSource || g.Winner != "white" {
		t.Fatalf("game %+v", g)
	}
	if g.PlyCount < 2 || g.GradeCounts.Top < 1 {
		t.Fatalf("expected graded history %+v", g)
	}
	got, err := store.GetHistory(g.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Source != game.ImportSource {
		t.Fatalf("detail source %q", got.Source)
	}
	var turn gamelog.Event
	for _, e := range got.Log.Events {
		if e.Kind == gamelog.KindTurn && e.Side == gamelog.SideWhite && e.Decision {
			turn = e
			break
		}
	}
	if len(turn.Candidates) == 0 {
		t.Fatalf("ungraded turn %+v", turn)
	}
	sum, err := store.Ratings()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range sum.Players {
		if p.ID == rating.HumanID && p.Games != 0 {
			t.Fatalf("import rated the human: games=%d", p.Games)
		}
	}
}

func TestImportMATMalformed(t *testing.T) {
	_, h := newHandler(t)
	raw, err := os.ReadFile(filepath.Join("testdata", "imports", "malformed.mat"))
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/import/mat", bytes.NewReader(raw))
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "game 1 move 1") {
		t.Fatalf("body %s", rec.Body.String())
	}
}

func TestImportMATCubeTakeAndDrop(t *testing.T) {
	store, h := newHandler(t)

	t.Run("take", func(t *testing.T) {
		raw, err := os.ReadFile(filepath.Join("testdata", "imports", "sample.mat"))
		if err != nil {
			t.Fatal(err)
		}
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/import/mat", bytes.NewReader(raw))
		req.Header.Set("Content-Type", "text/plain")
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status %d %s", rec.Code, rec.Body.String())
		}
		var body struct {
			Games []struct {
				ID string `json:"id"`
			} `json:"games"`
		}
		decodeJSON(t, rec, &body)
		if len(body.Games) < 1 {
			t.Fatalf("games %+v", body.Games)
		}
		got, err := store.GetHistory(body.Games[0].ID)
		if err != nil {
			t.Fatal(err)
		}
		if got.CubeValue != 2 || got.CubeOwner != "black" {
			t.Fatalf("history cube %d %s", got.CubeValue, got.CubeOwner)
		}
		if got.Match == nil || got.Match.Length != 7 || got.Match.ScoreWhite != 0 || got.Match.ScoreBlack != 0 {
			t.Fatalf("match %+v", got.Match)
		}
		var dbl, take gamelog.Event
		for _, e := range got.Log.Events {
			if e.Kind == gamelog.KindDouble {
				dbl = e
			}
			if e.Kind == gamelog.KindTake {
				take = e
			}
		}
		if !dbl.Decision || dbl.CubeAction != "double" || dbl.BestAction == "" {
			t.Fatalf("double %+v", dbl)
		}
		if take.CubeAction != "take" || take.Decision {
			t.Fatalf("take %+v", take)
		}
	})

	t.Run("drop", func(t *testing.T) {
		raw, err := os.ReadFile(filepath.Join("testdata", "imports", "cube-drop.mat"))
		if err != nil {
			t.Fatal(err)
		}
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/import/mat", bytes.NewReader(raw))
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status %d %s", rec.Code, rec.Body.String())
		}
		var body struct {
			Games []struct {
				ID     string `json:"id"`
				Winner string `json:"winner"`
			} `json:"games"`
		}
		decodeJSON(t, rec, &body)
		if len(body.Games) != 1 || body.Games[0].Winner != "white" {
			t.Fatalf("games %+v", body.Games)
		}
		got, err := store.GetHistory(body.Games[0].ID)
		if err != nil {
			t.Fatal(err)
		}
		if got.CubeValue != 1 {
			t.Fatalf("drop cube %d", got.CubeValue)
		}
		var drop gamelog.Event
		for _, e := range got.Log.Events {
			if e.Kind == gamelog.KindDrop {
				drop = e
			}
		}
		if drop.CubeAction != "drop" || drop.Points != 1 {
			t.Fatalf("drop %+v", drop)
		}
		sum, err := store.Ratings()
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range sum.Players {
			if p.ID == rating.HumanID && p.Games != 0 {
				t.Fatalf("import rated the human: games=%d", p.Games)
			}
		}
	})
}

func TestImportMATMalformedCube(t *testing.T) {
	_, h := newHandler(t)
	for _, name := range []string{"cube-beaver.mat", "cube-crawford.mat"} {
		raw, err := os.ReadFile(filepath.Join("testdata", "imports", name))
		if err != nil {
			t.Fatal(err)
		}
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/import/mat", bytes.NewReader(raw))
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("%s status %d %s", name, rec.Code, rec.Body.String())
		}
		if !strings.Contains(rec.Body.String(), "game 1 move 2") {
			t.Fatalf("%s body %s", name, rec.Body.String())
		}
	}
}

func TestImportMATJSONBody(t *testing.T) {
	_, h := newHandler(t)
	raw, err := os.ReadFile(filepath.Join("testdata", "imports", "sample.mat"))
	if err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal(map[string]string{"text": string(raw)})
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/import/mat", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
}
