package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/Elliot727/pip-backend/internal/api"
	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/game"
	"github.com/Elliot727/pip-backend/internal/gamelog"
)

func TestFixtureDBRequiresURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	var stdout, stderr bytes.Buffer
	if code := run(nil, &stdout, &stderr); code != 2 {
		t.Fatalf("exit %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), usageText) {
		t.Fatalf("stderr %q", stderr.String())
	}
}

func TestFixtureDBRefusesOverwrite(t *testing.T) {
	database := db.OpenTest(t)
	if code := runFixture(t, database.URL(), defaultSeed, false); code != 0 {
		t.Fatal("first build failed")
	}
	var stdout, stderr bytes.Buffer
	if code := run([]string{"-url", database.URL(), "-seed", strconv.FormatUint(defaultSeed, 10)}, &stdout, &stderr); code != 1 {
		t.Fatalf("exit %d, want 1 stdout %s stderr %s", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stderr.String(), "refusing to overwrite") || !strings.Contains(stderr.String(), "-force") {
		t.Fatalf("stderr %q", stderr.String())
	}
}

func TestFixtureDBForceRebuilds(t *testing.T) {
	database := db.OpenTest(t)
	if code := runFixture(t, database.URL(), defaultSeed, false); code != 0 {
		t.Fatal("first build failed")
	}
	var stdout, stderr bytes.Buffer
	args := []string{"-url", database.URL(), "-force", "-seed", strconv.FormatUint(defaultSeed, 10)}
	if code := run(args, &stdout, &stderr); code != 0 {
		t.Fatalf("force exit %d stderr %s", code, stderr.String())
	}
}

func TestFixtureDBSameSeedSameLogs(t *testing.T) {
	a := db.CreateEmptyURL(t)
	b := db.CreateEmptyURL(t)
	if code := runFixture(t, a, defaultSeed, false); code != 0 {
		t.Fatal("build a failed")
	}
	if code := runFixture(t, b, defaultSeed, false); code != 0 {
		t.Fatal("build b failed")
	}
	gotA := fingerprints(t, a)
	gotB := fingerprints(t, b)
	if len(gotA) == 0 {
		t.Fatal("no games")
	}
	if strings.Join(gotA, "\n") != strings.Join(gotB, "\n") {
		t.Fatalf("same seed produced different logs\nA:\n%s\nB:\n%s", strings.Join(gotA, "\n"), strings.Join(gotB, "\n"))
	}

	other := db.CreateEmptyURL(t)
	if code := runFixture(t, other, defaultSeed+1, false); code != 0 {
		t.Fatal("build other failed")
	}
	gotOther := fingerprints(t, other)
	if strings.Join(gotA, "\n") == strings.Join(gotOther, "\n") {
		t.Fatal("different seeds produced identical logs")
	}
}

func TestFixtureDBHistoryListsBlackAndImport(t *testing.T) {
	database := db.OpenTest(t)
	if code := runFixture(t, database.URL(), defaultSeed, false); code != 0 {
		t.Fatal("build failed")
	}

	h := api.New(game.NewStore(database)).Handler()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/history", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("history %d %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Games []db.GameSummary `json:"games"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Games) < 4 {
		t.Fatalf("history games %d, want at least 4", len(body.Games))
	}

	basicName := bg.Bot{Diff: bg.DiffBasic0}.Name()
	aggressiveName := bg.Bot{Diff: bg.DiffAggressive0}.Name()
	var sawImport, sawBlackBot, sawBasic, sawCube bool
	for _, g := range body.Games {
		if g.Source == game.ImportSource {
			sawImport = true
			detail, err := database.GetGame(g.ID)
			if err != nil {
				t.Fatal(err)
			}
			for _, e := range detail.Log.Events {
				if e.Kind == gamelog.KindDouble && e.Decision && e.CubeAction != "" {
					sawCube = true
				}
			}
		}
		if g.BotName == aggressiveName {
			sawBlackBot = true
		}
		if g.BotName == basicName {
			sawBasic = true
		}
	}
	if !sawImport {
		t.Fatal("history missing imported .mat games")
	}
	if !sawBlackBot {
		t.Fatal("history missing Black-human game (aggressive bot)")
	}
	if !sawBasic {
		t.Fatal("history missing basic-bot game")
	}
	if !sawCube {
		t.Fatal("imported games have no graded v6 cube double")
	}

	quiz, err := database.CountQuizPositions()
	if err != nil {
		t.Fatal(err)
	}
	if quiz < 15 {
		t.Fatalf("quiz rows %d, want the 15 opening lessons plus generated rows", quiz)
	}
	cube, err := database.ActiveQuizCubePosition(cubeSeeds[0].XGID, cubeSeeds[0].Prompt)
	if err != nil || cube == nil {
		t.Fatalf("cube bank empty: %v", err)
	}
}

func runFixture(t *testing.T, url string, seed uint64, force bool) int {
	t.Helper()
	args := []string{"-url", url, "-seed", strconv.FormatUint(seed, 10)}
	if force {
		args = append(args, "-force")
	}
	var stdout, stderr bytes.Buffer
	code := run(args, &stdout, &stderr)
	if code != 0 {
		t.Logf("stdout %s stderr %s", stdout.String(), stderr.String())
	}
	return code
}

func fingerprints(t *testing.T, url string) []string {
	t.Helper()
	database, err := db.Open(url)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = database.Close() }()
	games, _, err := database.ListGames(db.HistoryQuery{Limit: db.HistoryMaxLimit})
	if err != nil {
		t.Fatal(err)
	}
	out := make([]string, 0, len(games))
	for _, g := range games {
		detail, err := database.GetGame(g.ID)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, gameFingerprint(detail))
	}
	sort.Strings(out)
	return out
}
