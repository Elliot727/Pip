package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/game"
	"github.com/Elliot727/pip-backend/internal/gamelog"
	"github.com/Elliot727/pip-backend/internal/rating"
)

func newHandler(t *testing.T) (*game.Store, http.Handler) {
	t.Helper()
	database, err := db.Open(filepath.Join(t.TempDir(), "pip.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Errorf("close db: %v", err)
		}
	})
	store := game.NewStore(database)
	return store, New(store).Handler()
}

func doJSON(t *testing.T, h http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func decodeJSON(t *testing.T, rec *httptest.ResponseRecorder, dest any) {
	t.Helper()
	if err := json.Unmarshal(rec.Body.Bytes(), dest); err != nil {
		t.Fatalf("decode %s: %v body=%s", rec.Result().Status, err, rec.Body.String())
	}
}

// startQuietGame loads a white-to-play position so the bot never searches.
func startQuietGame(t *testing.T, h http.Handler) string {
	t.Helper()
	board := bg.NewStartingBoard()
	board.Turn = bg.White
	board.SetDice(3, 1)
	rec := doJSON(t, h, http.MethodPost, "/api/v1/game/xgid", map[string]string{
		"xgid":       bg.EncodeXGID(&board),
		"difficulty": "random",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("start game: %d %s", rec.Code, rec.Body.String())
	}
	var st struct {
		ID       string `json:"id"`
		GameOver bool   `json:"gameOver"`
	}
	decodeJSON(t, rec, &st)
	if st.ID == "" || st.GameOver {
		t.Fatalf("expected a live game, got %+v", st)
	}
	return st.ID
}

type playerSnap struct {
	Games  int
	Wins   int
	Losses int
	Rating float64
}

type ratingSnap struct {
	players   map[string]playerSnap
	pairGames int
}

func fetchRatings(t *testing.T, h http.Handler) ratingSnap {
	t.Helper()
	rec := doJSON(t, h, http.MethodGet, "/api/v1/ratings", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("ratings: %d %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Players []struct {
			ID     string  `json:"id"`
			Games  int     `json:"games"`
			Wins   int     `json:"wins"`
			Losses int     `json:"losses"`
			Rating float64 `json:"rating"`
		} `json:"players"`
		Pairs []struct {
			Games int `json:"games"`
		} `json:"pairs"`
	}
	decodeJSON(t, rec, &body)
	snap := ratingSnap{players: map[string]playerSnap{}}
	for _, p := range body.Players {
		snap.players[p.ID] = playerSnap{Games: p.Games, Wins: p.Wins, Losses: p.Losses, Rating: p.Rating}
	}
	for _, p := range body.Pairs {
		snap.pairGames += p.Games
	}
	return snap
}

func TestResignUpdatesRatingsOnce(t *testing.T) {
	_, h := newHandler(t)
	before := fetchRatings(t, h)
	id := startQuietGame(t, h)
	botID := rating.BotID(bg.DiffRandom)

	rec := doJSON(t, h, http.MethodPost, "/api/v1/game/"+id+"/resign", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("resign: %d %s", rec.Code, rec.Body.String())
	}
	var resigned struct {
		GameOver bool   `json:"gameOver"`
		Winner   string `json:"winner"`
	}
	decodeJSON(t, rec, &resigned)
	if !resigned.GameOver || resigned.Winner != "black" {
		t.Fatalf("resign response: %+v", resigned)
	}

	got := doJSON(t, h, http.MethodGet, "/api/v1/game/"+id, nil)
	if got.Code != http.StatusGone {
		t.Fatalf("get: %d %s", got.Code, got.Body.String())
	}

	after := fetchRatings(t, h)
	humanBefore := before.players[rating.HumanID]
	humanAfter := after.players[rating.HumanID]
	botBefore := before.players[botID]
	botAfter := after.players[botID]
	if humanAfter.Games != humanBefore.Games+1 || humanAfter.Losses != humanBefore.Losses+1 || humanAfter.Wins != humanBefore.Wins {
		t.Fatalf("human record: before %+v after %+v", humanBefore, humanAfter)
	}
	if humanAfter.Rating >= humanBefore.Rating {
		t.Fatalf("human rating did not drop: before %v after %v", humanBefore.Rating, humanAfter.Rating)
	}
	if botAfter.Games != botBefore.Games+1 || botAfter.Wins != botBefore.Wins+1 || botAfter.Losses != botBefore.Losses {
		t.Fatalf("bot record: before %+v after %+v", botBefore, botAfter)
	}
	if botAfter.Rating <= botBefore.Rating {
		t.Fatalf("bot rating did not rise: before %v after %v", botBefore.Rating, botAfter.Rating)
	}
	if after.pairGames != before.pairGames+1 {
		t.Fatalf("pair games: before %d after %d", before.pairGames, after.pairGames)
	}
	for pid, p := range after.players {
		if pid == rating.HumanID || pid == botID {
			continue
		}
		if p != before.players[pid] {
			t.Fatalf("rating changed for %s", pid)
		}
	}

	hist := doJSON(t, h, http.MethodGet, "/api/v1/history", nil)
	if hist.Code != http.StatusOK {
		t.Fatalf("history: %d %s", hist.Code, hist.Body.String())
	}
	var list struct {
		Games []struct {
			ID     string `json:"id"`
			Status string `json:"status"`
			Winner string `json:"winner"`
			Result string `json:"result"`
		} `json:"games"`
	}
	decodeJSON(t, hist, &list)
	if len(list.Games) != 1 {
		t.Fatalf("history len %d: %+v", len(list.Games), list.Games)
	}
	row := list.Games[0]
	if row.ID != id || row.Status != "finished" || row.Winner != "black" || row.Result != "resigned" {
		t.Fatalf("history row: %+v", row)
	}

	detail := doJSON(t, h, http.MethodGet, "/api/v1/history/"+id, nil)
	if detail.Code != http.StatusOK {
		t.Fatalf("history detail: %d %s", detail.Code, detail.Body.String())
	}
	var full struct {
		Result string `json:"result"`
		Log    struct {
			Events []struct {
				Kind   uint8 `json:"kind"`
				Winner uint8 `json:"winner"`
			} `json:"events"`
		} `json:"log"`
	}
	decodeJSON(t, detail, &full)
	if full.Result != "resigned" {
		t.Fatalf("detail result %q", full.Result)
	}
	if len(full.Log.Events) == 0 {
		t.Fatal("gamelog has no events")
	}
	end := full.Log.Events[len(full.Log.Events)-1]
	if end.Kind != gamelog.KindEnd || end.Winner != gamelog.SideBlack {
		t.Fatalf("end event: %+v", end)
	}

	again := doJSON(t, h, http.MethodPost, "/api/v1/game/"+id+"/resign", nil)
	if again.Code != http.StatusNotFound {
		t.Fatalf("second resign: %d %s", again.Code, again.Body.String())
	}
	final := fetchRatings(t, h)
	if final.players[rating.HumanID] != humanAfter || final.players[botID] != botAfter || final.pairGames != after.pairGames {
		t.Fatalf("second resign changed ratings: human %+v bot %+v pairs %d", final.players[rating.HumanID], final.players[botID], final.pairGames)
	}
	hist2 := doJSON(t, h, http.MethodGet, "/api/v1/history", nil)
	var list2 struct {
		Games []struct {
			ID string `json:"id"`
		} `json:"games"`
	}
	decodeJSON(t, hist2, &list2)
	if len(list2.Games) != 1 || list2.Games[0].ID != id {
		t.Fatalf("history after second resign: %+v", list2.Games)
	}
}

func TestResignErrors(t *testing.T) {
	_, h := newHandler(t)
	id := startQuietGame(t, h)
	if rec := doJSON(t, h, http.MethodPost, "/api/v1/game/"+id+"/resign", nil); rec.Code != http.StatusOK {
		t.Fatalf("setup resign: %d %s", rec.Code, rec.Body.String())
	}
	before := fetchRatings(t, h)

	tests := []struct {
		name string
		id   string
		want int
	}{
		{name: "unknown game", id: "missing-game", want: http.StatusNotFound},
		{name: "already finished", id: id, want: http.StatusNotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := doJSON(t, h, http.MethodPost, "/api/v1/game/"+tc.id+"/resign", nil)
			if rec.Code != tc.want {
				t.Fatalf("status %d, want %d, body %s", rec.Code, tc.want, rec.Body.String())
			}
			var body struct {
				Error string `json:"error"`
			}
			decodeJSON(t, rec, &body)
			if body.Error == "" {
				t.Fatal("expected an error message")
			}
		})
	}

	after := fetchRatings(t, h)
	if after.players[rating.HumanID] != before.players[rating.HumanID] || after.pairGames != before.pairGames {
		t.Fatal("404 resign changed ratings")
	}
}

func TestGetFinishedGameGone(t *testing.T) {
	_, h := newHandler(t)
	id := startQuietGame(t, h)
	if rec := doJSON(t, h, http.MethodPost, "/api/v1/game/"+id+"/resign", nil); rec.Code != http.StatusOK {
		t.Fatalf("resign: %d %s", rec.Code, rec.Body.String())
	}
	got := doJSON(t, h, http.MethodGet, "/api/v1/game/"+id, nil)
	if got.Code != http.StatusGone {
		t.Fatalf("finished get: %d %s", got.Code, got.Body.String())
	}
	missing := doJSON(t, h, http.MethodGet, "/api/v1/game/no-such-game", nil)
	if missing.Code != http.StatusNotFound {
		t.Fatalf("missing get: %d %s", missing.Code, missing.Body.String())
	}
}

func TestResignRejectsIllegalBackgammon(t *testing.T) {
	tests := []struct {
		name   string
		board  func() bg.Board
		human  string
		level  int
		want   int
		errHas string
	}{
		{name: "opening may resign backgammon", board: quietWhiteBoard, level: 3, want: http.StatusOK},
		{name: "white on the bar may resign backgammon", board: whiteOnBarBoard, level: 3, want: http.StatusOK},
		{name: "white has none in black home", board: whiteAllHomeBoard, level: 3, want: http.StatusBadRequest, errHas: "backgammon"},
		{name: "single still allowed without contact", board: whiteAllHomeBoard, level: 1, want: http.StatusOK},
		{name: "gammon still allowed without contact", board: whiteAllHomeBoard, level: 2, want: http.StatusOK},
		{name: "black has none in white home", board: blackAllHomeBoard, human: "black", level: 3, want: http.StatusBadRequest, errHas: "backgammon"},
		{name: "black on the one-point may resign backgammon", board: quietBlackBoard, human: "black", level: 3, want: http.StatusOK},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, h := newHandler(t)
			id := startBoardGame(t, h, tc.board(), tc.human)
			rec := doJSON(t, h, http.MethodPost, "/api/v1/game/"+id+"/resign", map[string]any{"level": tc.level})
			if rec.Code != tc.want {
				t.Fatalf("status %d, want %d, body %s", rec.Code, tc.want, rec.Body.String())
			}
			if tc.errHas != "" {
				var body struct {
					Error string `json:"error"`
				}
				decodeJSON(t, rec, &body)
				if !strings.Contains(body.Error, tc.errHas) {
					t.Fatalf("error %q, want %q", body.Error, tc.errHas)
				}
				live := doJSON(t, h, http.MethodGet, "/api/v1/game/"+id, nil)
				if live.Code != http.StatusOK {
					t.Fatalf("rejected resign ended the game: %d %s", live.Code, live.Body.String())
				}
			}
		})
	}
}

func TestResignMatchFourAwayPays2Vs4(t *testing.T) {
	tests := []struct {
		name      string
		level     int
		wantBlack int
		over      bool
		wantPts   int
	}{
		{name: "single", level: 1, wantBlack: 2},
		{name: "gammon", level: 2, wantBlack: 4, over: true, wantPts: 4},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, h := newHandler(t)
			id := startFourAwayCube2(t, h)
			rec := doJSON(t, h, http.MethodPost, "/api/v1/game/"+id+"/resign", map[string]any{"level": tc.level})
			if rec.Code != http.StatusOK {
				t.Fatalf("resign: %d %s", rec.Code, rec.Body.String())
			}
			var st matchState
			decodeJSON(t, rec, &st)
			if st.Match == nil {
				t.Fatal("missing match")
			}
			if st.Match.Length != 4 || st.Match.ScoreWhite != 0 || st.Match.ScoreBlack != tc.wantBlack ||
				st.Match.Over != tc.over || st.GameOver != tc.over {
				t.Fatalf("match %+v gameOver %v", st.Match, st.GameOver)
			}
			if !tc.over {
				return
			}
			if st.Result == nil || st.Result.Points != tc.wantPts || st.Winner != "black" {
				t.Fatalf("result %+v winner %s", st.Result, st.Winner)
			}
		})
	}
}

func TestResignRejectsInvalidLevel(t *testing.T) {
	tests := []struct {
		name string
		body any
	}{
		{name: "zero", body: map[string]any{"level": 0}},
		{name: "four", body: map[string]any{"level": 4}},
		{name: "negative", body: map[string]any{"level": -1}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, h := newHandler(t)
			id := startQuietGame(t, h)
			rec := doJSON(t, h, http.MethodPost, "/api/v1/game/"+id+"/resign", tc.body)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status %d, want 400, body %s", rec.Code, rec.Body.String())
			}
			var body struct {
				Error string `json:"error"`
			}
			decodeJSON(t, rec, &body)
			if !strings.Contains(body.Error, "1, 2, or 3") {
				t.Fatalf("error %q", body.Error)
			}
			live := doJSON(t, h, http.MethodGet, "/api/v1/game/"+id, nil)
			if live.Code != http.StatusOK {
				t.Fatalf("bad level ended the game: %d %s", live.Code, live.Body.String())
			}
		})
	}
}

func startBoardGame(t *testing.T, h http.Handler, board bg.Board, human string) string {
	t.Helper()
	body := map[string]any{
		"xgid":       bg.EncodeXGID(&board),
		"difficulty": "random",
	}
	if human != "" {
		body["humanColor"] = human
	}
	rec := doJSON(t, h, http.MethodPost, "/api/v1/game/xgid", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("start game: %d %s", rec.Code, rec.Body.String())
	}
	var st struct {
		ID       string `json:"id"`
		GameOver bool   `json:"gameOver"`
	}
	decodeJSON(t, rec, &st)
	if st.ID == "" || st.GameOver {
		t.Fatalf("expected a live game, got %+v", st)
	}
	return st.ID
}

func startFourAwayCube2(t *testing.T, h http.Handler) string {
	t.Helper()
	b := quietWhiteBoard()
	b.CubeValue = 2
	b.CubeOwner = bg.CubeWhite
	b.MatchLength = 4
	return startBoardGame(t, h, b, "")
}

func quietWhiteBoard() bg.Board {
	b := bg.NewStartingBoard()
	b.Turn = bg.White
	b.SetDice(3, 1)
	return b
}

func quietBlackBoard() bg.Board {
	b := bg.NewStartingBoard()
	b.Turn = bg.Black
	b.SetDice(3, 1)
	return b
}

func whiteAllHomeBoard() bg.Board {
	var b bg.Board
	b.Points[6] = 15
	b.Points[19] = -15
	b.Turn = bg.White
	b.SetDice(3, 1)
	b.CubeValue = 1
	return b
}

func whiteOnBarBoard() bg.Board {
	var b bg.Board
	b.BarWhite = 1
	b.Points[6] = 14
	b.Points[19] = -15
	b.Turn = bg.White
	b.SetDice(3, 1)
	b.CubeValue = 1
	return b
}

func blackAllHomeBoard() bg.Board {
	var b bg.Board
	b.Points[6] = 15
	b.Points[19] = -15
	b.Turn = bg.Black
	b.SetDice(3, 1)
	b.CubeValue = 1
	return b
}
