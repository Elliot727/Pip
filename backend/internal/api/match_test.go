package api

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/game"
)

func TestStartMatchLength(t *testing.T) {
	tests := []struct {
		name      string
		body      map[string]any
		wantCode  int
		wantLen   int
		crawford  bool
		wantMatch bool
	}{
		{name: "omitted is money", body: map[string]any{"difficulty": "random"}, wantCode: 200},
		{name: "zero is money", body: map[string]any{"difficulty": "random", "matchLength": 0}, wantCode: 200},
		{name: "seven", body: map[string]any{"difficulty": "random", "matchLength": 7}, wantCode: 200, wantLen: 7, wantMatch: true},
		{name: "one point starts crawford", body: map[string]any{"difficulty": "random", "matchLength": 1}, wantCode: 200, wantLen: 1, crawford: true, wantMatch: true},
		{name: "met max", body: map[string]any{"difficulty": "random", "matchLength": 25}, wantCode: 200, wantLen: 25, wantMatch: true},
		{name: "clips met", body: map[string]any{"difficulty": "random", "matchLength": 26}, wantCode: 400},
		{name: "negative", body: map[string]any{"difficulty": "random", "matchLength": -3}, wantCode: 400},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, h := newHandler(t)
			rec := doJSON(t, h, http.MethodPost, "/api/v1/game/start", tc.body)
			if rec.Code != tc.wantCode {
				t.Fatalf("status %d, want %d, body %s", rec.Code, tc.wantCode, rec.Body.String())
			}
			if tc.wantCode != http.StatusOK {
				return
			}
			var st matchState
			decodeJSON(t, rec, &st)
			if tc.wantMatch {
				if st.Match == nil || st.Match.Length != tc.wantLen || st.Match.Crawford != tc.crawford ||
					st.Match.Game != 1 || st.Match.ScoreWhite != 0 || st.Match.ScoreBlack != 0 || st.Match.Over {
					t.Fatalf("match %+v", st.Match)
				}
				parsed, err := bg.ParseXGID(st.XGID)
				if err != nil {
					t.Fatal(err)
				}
				if parsed.MatchLength != tc.wantLen || parsed.Crawford != tc.crawford || parsed.ScoreWhite != 0 || parsed.ScoreBlack != 0 {
					t.Fatalf("xgid match len %d crawford %v score %d-%d", parsed.MatchLength, parsed.Crawford, parsed.ScoreWhite, parsed.ScoreBlack)
				}
				return
			}
			if st.Match != nil {
				t.Fatalf("money game returned a match: %+v", st.Match)
			}
			parsed, err := bg.ParseXGID(st.XGID)
			if err != nil {
				t.Fatal(err)
			}
			if parsed.MatchLength != 0 || parsed.ScoreWhite != 0 || parsed.ScoreBlack != 0 || parsed.Crawford {
				t.Fatalf("money xgid %+v", parsed)
			}
		})
	}
}

func TestLoadXGIDMatchLengthCap(t *testing.T) {
	_, h := newHandler(t)
	rec := doJSON(t, h, http.MethodPost, "/api/v1/game/xgid", map[string]string{
		"xgid":       "XGID=-b----E-C---eE---c-e----B-:0:0:1:00:0:0:0:26:10",
		"difficulty": "random",
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status %d, want 400, body %s", rec.Code, rec.Body.String())
	}
	ok := doJSON(t, h, http.MethodPost, "/api/v1/game/xgid", map[string]string{
		"xgid":       "XGID=-b----E-C---eE---c-e----B-:0:0:1:00:0:0:0:25:10",
		"difficulty": "random",
	})
	if ok.Code != http.StatusOK {
		t.Fatalf("25-point load %d, want 200, body %s", ok.Code, ok.Body.String())
	}
}

func TestMatchScoring(t *testing.T) {
	tests := []struct {
		name      string
		length    int
		cube      int8
		owner     bg.CubeOwner
		kind      string
		wantPts   int
		wantWhite int
		wantGame  int
		crawford  bool
		over      bool
	}{
		{name: "centred gammon scores 2 and is crawford", length: 3, cube: 1, owner: bg.CubeCentre, kind: "gammon", wantPts: 2, wantWhite: 2, wantGame: 2, crawford: true},
		{name: "gammon at 2 ends a 3-point match", length: 3, cube: 2, owner: bg.CubeWhite, kind: "gammon", wantPts: 4, wantWhite: 4, wantGame: 1, over: true},
		{name: "backgammon at 4 scores 12", length: 15, cube: 4, owner: bg.CubeWhite, kind: "backgammon", wantPts: 12, wantWhite: 12, wantGame: 2},
		{name: "single at 2 scores 2", length: 7, cube: 2, owner: bg.CubeBlack, kind: "single", wantPts: 2, wantWhite: 2, wantGame: 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, h := newHandler(t)
			st := bearOffLast(t, h, tc.length, tc.cube, tc.owner, tc.kind)
			if st.Match == nil {
				t.Fatal("missing match")
			}
			m := st.Match
			if m.Length != tc.length || m.ScoreWhite != tc.wantWhite || m.ScoreBlack != 0 ||
				m.Crawford != tc.crawford || m.Game != tc.wantGame || m.Over != tc.over || st.GameOver != tc.over {
				t.Fatalf("match %+v gameOver %v", m, st.GameOver)
			}
			if tc.over {
				if st.Result == nil || st.Result.Points != tc.wantPts || st.Result.Winner != "white" || st.Winner != "white" {
					t.Fatalf("result %+v winner %s", st.Result, st.Winner)
				}
			} else if st.Result != nil {
				t.Fatalf("continued game still has result %+v", st.Result)
			}
			parsed, err := bg.ParseXGID(st.XGID)
			if err != nil {
				t.Fatal(err)
			}
			if parsed.MatchLength != tc.length || parsed.ScoreWhite != tc.wantWhite || parsed.ScoreBlack != 0 || parsed.Crawford != tc.crawford {
				t.Fatalf("xgid score %d-%d len %d crawford %v", parsed.ScoreWhite, parsed.ScoreBlack, parsed.MatchLength, parsed.Crawford)
			}
			if again := bg.EncodeXGID(&parsed); again != st.XGID {
				t.Fatalf("round-trip\n got %s\nwant %s", again, st.XGID)
			}
		})
	}
}

func TestCrawfordThenAllowsDoubling(t *testing.T) {
	store, h := newHandler(t)
	st := bearOffLast(t, h, 3, 1, bg.CubeCentre, "gammon")
	if st.Match == nil || !st.Match.Crawford || st.Match.ScoreWhite != 2 || st.Match.ScoreBlack != 0 || st.Match.Game != 2 || st.GameOver {
		t.Fatalf("after gammon: %+v over %v", st.Match, st.GameOver)
	}
	setWhiteToRoll(t, store, st.ID)
	refuse := doJSON(t, h, http.MethodPost, "/api/v1/game/"+st.ID+"/double", nil)
	if refuse.Code != http.StatusConflict || !strings.Contains(refuse.Body.String(), "Crawford") {
		t.Fatalf("crawford double: %d %s", refuse.Code, refuse.Body.String())
	}
	still := getMatch(t, h, st.ID)
	if still.CubeValue != 1 || still.CubeOwner != "centre" || !still.Match.Crawford {
		t.Fatalf("double changed the crawford game: %+v", still)
	}

	resigned := doJSON(t, h, http.MethodPost, "/api/v1/game/"+st.ID+"/resign", nil)
	if resigned.Code != http.StatusOK {
		t.Fatalf("resign: %d %s", resigned.Code, resigned.Body.String())
	}
	var next matchState
	decodeJSON(t, resigned, &next)
	if next.GameOver || next.Match == nil || next.Match.Crawford || next.Match.Over ||
		next.Match.ScoreWhite != 2 || next.Match.ScoreBlack != 1 || next.Match.Game != 3 {
		t.Fatalf("post-crawford %+v over %v", next.Match, next.GameOver)
	}
	setWhiteToRoll(t, store, st.ID)
	took := doJSON(t, h, http.MethodPost, "/api/v1/game/"+st.ID+"/double", nil)
	if took.Code != http.StatusOK {
		t.Fatalf("post-crawford double: %d %s", took.Code, took.Body.String())
	}
	decodeJSON(t, took, &next)
	if next.CubeValue != 2 || next.CubeOwner != "black" || next.Match.Crawford {
		t.Fatalf("after double %+v cube %d %s", next.Match, next.CubeValue, next.CubeOwner)
	}
	parsed, err := bg.ParseXGID(next.XGID)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.ScoreWhite != 2 || parsed.ScoreBlack != 1 || parsed.MatchLength != 3 || parsed.Crawford || parsed.CubeValue != 2 {
		t.Fatalf("xgid %+v", parsed)
	}
	if again := bg.EncodeXGID(&parsed); again != next.XGID {
		t.Fatalf("round-trip\n got %s\nwant %s", again, next.XGID)
	}
}

func TestSeededThreePointMatch(t *testing.T) {
	// Seed 19 plays four games with the basic bot and ends in the Crawford game.
	const seed = int64(19)
	_, h := newHandler(t)
	first := playSeededMatch(t, h, seed)
	second := playSeededMatch(t, h, seed)
	if len(first) < 2 || len(first) != len(second) {
		t.Fatalf("trace lengths %d and %d", len(first), len(second))
	}
	for i := range first {
		if first[i] != second[i] {
			t.Fatalf("replay diverged at ply %d\n%s\n%s", i, first[i], second[i])
		}
	}
	last := first[len(first)-1]
	if !strings.Contains(last, "over=true") {
		t.Fatalf("match did not finish: %s", last)
	}
	var white, black, game int
	var crawford, over bool
	if _, err := fmt.Sscanf(last, "game=%d score=%d-%d crawford=%t over=%t", &game, &white, &black, &crawford, &over); err != nil {
		t.Fatalf("parse %q: %v", last, err)
	}
	if !over || game < 1 {
		t.Fatalf("final %s", last)
	}
	if (white >= 3) == (black >= 3) {
		t.Fatalf("want exactly one side at 3 or more, got %d-%d (crawford %v)", white, black, crawford)
	}
	joined := strings.Join(first, "\n")
	if !strings.Contains(joined, "game=2 ") || !strings.Contains(joined, "crawford=true") {
		t.Fatalf("seed 19 should chain a game and reach Crawford\n%s", last)
	}
}

func bearOffLast(t *testing.T, h http.Handler, length int, cube int8, owner bg.CubeOwner, kind string) matchState {
	t.Helper()
	b := bg.Board{
		OffWhite:    14,
		Turn:        bg.White,
		CubeValue:   cube,
		CubeOwner:   owner,
		MatchLength: length,
	}
	b.Points[1] = 1
	switch kind {
	case "gammon":
		b.Points[12] = -15
	case "backgammon":
		b.BarBlack = 1
		b.Points[12] = -14
	case "single":
		b.OffBlack = 1
		b.Points[12] = -14
	default:
		t.Fatalf("kind %s", kind)
	}
	b.SetDice(1, 2)
	rec := doJSON(t, h, http.MethodPost, "/api/v1/game/xgid", map[string]any{
		"xgid":       bg.EncodeXGID(&b),
		"difficulty": "random",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("load %d %s", rec.Code, rec.Body.String())
	}
	var started matchState
	decodeJSON(t, rec, &started)
	rec = doJSON(t, h, http.MethodPost, "/api/v1/game/"+started.ID+"/move", map[string]any{
		"plays": []bg.Play{{From: 1, To: 0}},
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("move %d %s", rec.Code, rec.Body.String())
	}
	var st matchState
	decodeJSON(t, rec, &st)
	if st.ID == "" {
		st.ID = started.ID
	}
	return st
}

func playSeededMatch(t *testing.T, h http.Handler, seed int64) []string {
	t.Helper()
	rec := doJSON(t, h, http.MethodPost, "/api/v1/game/start", map[string]any{
		"difficulty":  "basic",
		"matchLength": 3,
		"seed":        seed,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("start %d %s", rec.Code, rec.Body.String())
	}
	var started matchState
	decodeJSON(t, rec, &started)
	var trace []string
	for step := 0; step < 400; step++ {
		st, ok := getLiveMatch(t, h, started.ID)
		if !ok {
			return trace
		}
		trace = append(trace, formatMatchLine(st))
		if st.GameOver || (st.Match != nil && st.Match.Over) {
			return trace
		}
		if st.Match != nil && st.Match.Crawford && st.Turn == "white" && st.Dice == [2]int8{} {
			refused := doJSON(t, h, http.MethodPost, "/api/v1/game/"+started.ID+"/double", nil)
			if refused.Code != http.StatusConflict {
				t.Fatalf("crawford double %d %s", refused.Code, refused.Body.String())
			}
		}
		rollIfNeeded(t, h, started.ID)
		st, ok = getLiveMatch(t, h, started.ID)
		if !ok {
			return trace
		}
		if st.GameOver || (st.Match != nil && st.Match.Over) {
			trace = append(trace, formatMatchLine(st))
			return trace
		}
		if len(st.LegalMoves) == 0 {
			t.Fatalf("no legal moves at %s", formatMatchLine(st))
		}
		rec = doJSON(t, h, http.MethodPost, "/api/v1/game/"+started.ID+"/move", map[string]any{
			"plays": st.LegalMoves[0].Plays,
		})
		if rec.Code != http.StatusOK {
			t.Fatalf("move: %d %s", rec.Code, rec.Body.String())
		}
		var after matchState
		decodeJSON(t, rec, &after)
		if after.GameOver || (after.Match != nil && after.Match.Over) {
			trace = append(trace, formatMatchLine(after))
			return trace
		}
	}
	t.Fatal("3-point match did not finish")
	return nil
}

func formatMatchLine(st matchState) string {
	m := st.Match
	if m == nil {
		return "money"
	}
	over := st.GameOver || m.Over
	return fmt.Sprintf("game=%d score=%d-%d crawford=%t over=%t turn=%s dice=%d%d",
		m.Game, m.ScoreWhite, m.ScoreBlack, m.Crawford, over, st.Turn, st.Dice[0], st.Dice[1])
}

func getMatch(t *testing.T, h http.Handler, id string) matchState {
	t.Helper()
	st, ok := getLiveMatch(t, h, id)
	if !ok {
		t.Fatalf("get %s: gone", id)
	}
	return st
}

func getLiveMatch(t *testing.T, h http.Handler, id string) (matchState, bool) {
	t.Helper()
	rec := doJSON(t, h, http.MethodGet, "/api/v1/game/"+id, nil)
	if rec.Code == http.StatusGone {
		return matchState{}, false
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("get %d %s", rec.Code, rec.Body.String())
	}
	var st matchState
	decodeJSON(t, rec, &st)
	return st, true
}

func setWhiteToRoll(t *testing.T, store *game.Store, id string) {
	t.Helper()
	sess := mustSession(t, store, id)
	sess.Board.Turn = bg.White
	sess.Board.Dice = [2]int8{}
	sess.Board.Remaining = nil
	sess.PendingDouble = bg.None
	sess.GameOver = false
	sess.HumanTurn = true
}

type matchState struct {
	ID         string       `json:"id"`
	GameOver   bool         `json:"gameOver"`
	Winner     string       `json:"winner"`
	Turn       string       `json:"turn"`
	Dice       [2]int8      `json:"dice"`
	CubeValue  int8         `json:"cubeValue"`
	CubeOwner  string       `json:"cubeOwner"`
	XGID       string       `json:"xgid"`
	LegalMoves []bg.Move    `json:"legalMoves"`
	Result     *matchResult `json:"result"`
	Match      *matchScore  `json:"match"`
}

type matchResult struct {
	Winner string `json:"winner"`
	Points int    `json:"points"`
}

type matchScore struct {
	Length     int  `json:"length"`
	ScoreWhite int  `json:"scoreWhite"`
	ScoreBlack int  `json:"scoreBlack"`
	Crawford   bool `json:"crawford"`
	Game       int  `json:"game"`
	Over       bool `json:"over"`
}

func TestHistoryShowsPersistedMatch(t *testing.T) {
	_, h := newHandler(t)
	st := bearOffLast(t, h, 3, 2, bg.CubeWhite, "gammon")
	if st.Match == nil || !st.Match.Over {
		t.Fatalf("want finished match, got %+v", st.Match)
	}

	hist := doJSON(t, h, http.MethodGet, "/api/v1/history", nil)
	if hist.Code != http.StatusOK {
		t.Fatalf("history %d %s", hist.Code, hist.Body.String())
	}
	var list struct {
		Games []struct {
			ID    string `json:"id"`
			Match *struct {
				ID         string `json:"id"`
				Length     int    `json:"length"`
				ScoreWhite int    `json:"scoreWhite"`
				ScoreBlack int    `json:"scoreBlack"`
			} `json:"match"`
		} `json:"games"`
	}
	decodeJSON(t, hist, &list)
	if len(list.Games) != 1 || list.Games[0].ID != st.ID || list.Games[0].Match == nil ||
		list.Games[0].Match.ID != st.ID || list.Games[0].Match.Length != 3 ||
		list.Games[0].Match.ScoreWhite != 4 || list.Games[0].Match.ScoreBlack != 0 {
		t.Fatalf("history %+v", list.Games)
	}

	filtered := doJSON(t, h, http.MethodGet, "/api/v1/history?match="+st.ID, nil)
	if filtered.Code != http.StatusOK {
		t.Fatalf("filter %d %s", filtered.Code, filtered.Body.String())
	}
	decodeJSON(t, filtered, &list)
	if len(list.Games) != 1 || list.Games[0].Match == nil || list.Games[0].Match.ID != st.ID {
		t.Fatalf("match filter %+v", list.Games)
	}
}

func TestHistoryMoneyGameHasNoMatch(t *testing.T) {
	_, h := newHandler(t)
	id := startQuietGame(t, h)
	res := doJSON(t, h, http.MethodPost, "/api/v1/game/"+id+"/resign", map[string]int{"level": 1})
	if res.Code != http.StatusOK {
		t.Fatalf("resign %d %s", res.Code, res.Body.String())
	}
	hist := doJSON(t, h, http.MethodGet, "/api/v1/history", nil)
	if hist.Code != http.StatusOK {
		t.Fatalf("history %d %s", hist.Code, hist.Body.String())
	}
	var list struct {
		Games []struct {
			ID    string `json:"id"`
			Match *struct {
				ID string `json:"id"`
			} `json:"match"`
		} `json:"games"`
	}
	decodeJSON(t, hist, &list)
	if len(list.Games) != 1 || list.Games[0].ID != id || list.Games[0].Match != nil {
		t.Fatalf("money history %+v", list.Games)
	}
}
