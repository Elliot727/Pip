package main

import (
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Elliot727/pip-backend/internal/api"
	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/game"
)

const moneyTakeXGID = "XGID=----EE-------------ee-----:0:0:1:00:0:0:1:0:10"

func TestGenerateCubeBank(t *testing.T) {
	const seed = uint64(20261114)
	const doubleWant, takeWant, maxAttempts = 2, 2, 80
	newRNG := func() *rand.Rand {
		return rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	}
	seeds, attempts := generateCubeBank(newRNG(), doubleWant, takeWant, maxAttempts)
	if len(seeds) != doubleWant+takeWant {
		t.Fatalf("seeds %d, want %d (attempts %d)", len(seeds), doubleWant+takeWant, attempts)
	}
	again, _ := generateCubeBank(newRNG(), doubleWant, takeWant, maxAttempts)
	if len(again) != len(seeds) {
		t.Fatalf("second run %d seeds, first %d", len(again), len(seeds))
	}
	seen := map[string]struct{}{}
	prompts := map[string]int{}
	for i, row := range seeds {
		if again[i] != row {
			t.Fatalf("seed %d changed between runs", i)
		}
		k := row.XGID + "\x00" + row.Prompt
		if _, ok := seen[k]; ok {
			t.Fatalf("duplicate (%s, %s)", row.XGID, row.Prompt)
		}
		seen[k] = struct{}{}
		if row.Prompt != db.CubePromptDouble && row.Prompt != db.CubePromptTake {
			t.Fatalf("seed %d prompt %q", i, row.Prompt)
		}
		prompts[row.Prompt]++
		board, err := bg.ParseXGID(row.XGID)
		if err != nil {
			t.Fatalf("seed %d: %v", i, err)
		}
		if board.Dice[0] != 0 || board.Dice[1] != 0 || len(board.Remaining) != 0 {
			t.Fatalf("seed %d is rolled: dice %v remaining %v", i, board.Dice, board.Remaining)
		}
		if !canOfferCubeSeed(board) {
			t.Fatalf("seed %d cannot offer the cube", i)
		}
		if !keepCubePosition(board) {
			t.Fatalf("seed %d failed contact/race filter", i)
		}
	}
	if prompts[db.CubePromptDouble] != doubleWant || prompts[db.CubePromptTake] != takeWant {
		t.Fatalf("prompts %+v, want double=%d take=%d", prompts, doubleWant, takeWant)
	}
}

func TestKeepCubePositionRejectsOneSidedBearOff(t *testing.T) {
	var b bg.Board
	b.Points[6] = 5
	b.Points[5] = 5
	b.Points[4] = 5
	b.Points[12] = -5
	b.Points[19] = -5
	b.Points[24] = -5
	b.Turn = bg.White
	if bg.HasContact(&b) {
		t.Fatal("fixture is contact, want a one-sided bear-off")
	}
	if !b.CanBearOff(bg.White) || b.CanBearOff(bg.Black) {
		t.Fatal("fixture should be White bearing off, Black not")
	}
	if keepCubePosition(b) {
		t.Fatal("one-sided bear-off kept")
	}
}

func TestImportCubeJSONL(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pip.db")
	database, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()

	line := `{"xgid":"` + moneyTakeXGID + `","prompt":"double"}`
	got, err := importCubeJSONL(strings.NewReader(line+"\n"), database)
	if err != nil {
		t.Fatal(err)
	}
	if got.inserted != 1 || got.skipped != 0 {
		t.Fatalf("result %+v, want inserted 1", got)
	}
	again, err := importCubeJSONL(strings.NewReader(line+"\n"), database)
	if err != nil {
		t.Fatal(err)
	}
	if again.inserted != 0 || again.skipped != 1 {
		t.Fatalf("duplicate %+v, want skipped 1", again)
	}
	take, err := importCubeJSONL(strings.NewReader(`{"xgid":"`+moneyTakeXGID+`","prompt":"take"}`+"\n"), database)
	if err != nil {
		t.Fatal(err)
	}
	if take.inserted != 1 || take.skipped != 0 {
		t.Fatalf("take %+v, want inserted 1", take)
	}

	_, err = importCubeJSONL(strings.NewReader(`{"xgid":"not-an-xgid","prompt":"double"}`+"\n"), database)
	if err == nil || !strings.Contains(err.Error(), "illegal XGID") {
		t.Fatalf("err %v, want illegal XGID", err)
	}
	rolled := "XGID=----EE-------------ee-----:0:0:1:31:0:0:1:0:10"
	_, err = importCubeJSONL(strings.NewReader(`{"xgid":"`+rolled+`","prompt":"double"}`+"\n"), database)
	if err == nil || !strings.Contains(err.Error(), "pre-roll") {
		t.Fatalf("err %v, want pre-roll", err)
	}
	_, err = importCubeJSONL(strings.NewReader(`{"xgid":"`+moneyTakeXGID+`","prompt":"beaver"}`+"\n"), database)
	if err == nil || !strings.Contains(err.Error(), "invalid cube prompt") {
		t.Fatalf("err %v, want invalid cube prompt", err)
	}
}

func TestSeedCubeQuizNextNot204(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pip.db")
	database, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()

	empty := api.New(game.NewStore(database)).Handler()
	rec := httptest.NewRecorder()
	empty.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/quiz/next?kind=cube", nil))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("empty bank %d %s, want 204", rec.Code, rec.Body.Bytes())
	}

	rng := rand.New(rand.NewPCG(20261114, 20261114^0x9e3779b97f4a7c15))
	seeds, attempts := generateCubeBank(rng, 1, 1, 80)
	if len(seeds) != 2 {
		t.Fatalf("seeds %d, want 2 (attempts %d)", len(seeds), attempts)
	}
	for _, row := range seeds {
		if err := database.AddQuizCubePosition(row.XGID, row.Prompt); err != nil {
			t.Fatal(err)
		}
	}
	got, err := database.RandomQuizCubePosition()
	if err != nil || got == nil {
		t.Fatalf("bank %+v err %v, want a row", got, err)
	}

	h := api.New(game.NewStore(database)).Handler()
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/quiz/next?kind=cube", nil))
	if rec.Code == http.StatusNoContent {
		t.Fatal("quiz/next?kind=cube returned 204 after seed")
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("quiz/next?kind=cube %d %s", rec.Code, rec.Body.Bytes())
	}
	if !strings.Contains(rec.Body.String(), `"kind":"cube"`) {
		t.Fatalf("body %s, want kind=cube", rec.Body.Bytes())
	}
}

func TestSeedCubeRerunAddsNothing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pip.db")
	database, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()

	rng := rand.New(rand.NewPCG(20261114, 20261114^0x9e3779b97f4a7c15))
	seeds, attempts := generateCubeBank(rng, 1, 1, 80)
	if len(seeds) != 2 {
		t.Fatalf("seeds %d, want 2 (attempts %d)", len(seeds), attempts)
	}
	insert := func() {
		t.Helper()
		for _, row := range seeds {
			if err := database.AddQuizCubePosition(row.XGID, row.Prompt); err != nil {
				t.Fatal(err)
			}
		}
	}
	insert()
	ids := map[string]int64{}
	for _, row := range seeds {
		got, err := database.ActiveQuizCubePosition(row.XGID, row.Prompt)
		if err != nil || got == nil {
			t.Fatalf("after seed %+v err %v", got, err)
		}
		ids[row.XGID+"\x00"+row.Prompt] = got.ID
	}
	insert()
	for _, row := range seeds {
		got, err := database.ActiveQuizCubePosition(row.XGID, row.Prompt)
		if err != nil || got == nil {
			t.Fatalf("after rerun %+v err %v", got, err)
		}
		want := ids[row.XGID+"\x00"+row.Prompt]
		if got.ID != want {
			t.Fatalf("rerun replaced (%s, %s) id %d with %d", row.XGID, row.Prompt, want, got.ID)
		}
	}
}
