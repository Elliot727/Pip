package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/game"
	"github.com/Elliot727/pip-backend/internal/gamelog"
)

// startToRoll loads a white-to-play position with no dice. That is how a turn
// begins: double, take, drop, or roll. The bot is random so it never searches.
func startToRoll(t *testing.T, h http.Handler) string {
	t.Helper()
	board := bg.NewStartingBoard()
	board.Turn = bg.White
	rec := doJSON(t, h, http.MethodPost, "/api/v1/game/xgid", map[string]string{
		"xgid":       bg.EncodeXGID(&board),
		"difficulty": "random",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("start: %d %s", rec.Code, rec.Body.String())
	}
	st := decodeState(t, rec)
	if st.Dice != [2]int8{} || st.CubeValue != 1 || st.CubeOwner != "centre" {
		t.Fatalf("turn should start unrolled, got %+v", st)
	}
	return st.ID
}

func TestWhiteTurnRollAndDouble(t *testing.T) {
	offer := func(value int8, owner bg.CubeOwner) func(*game.Session) {
		return func(s *game.Session) {
			s.Board.CubeValue = value
			s.Board.CubeOwner = owner
			s.PendingDouble = bg.Black
		}
	}
	tests := []struct {
		name      string
		setup     func(*game.Session)
		rollFirst bool
		steps     []struct {
			path string
			want int
		}
		cube   int8
		owner  string
		points int
		over   bool
	}{
		{
			name: "double then roll",
			steps: []struct {
				path string
				want int
			}{{"/double", 200}, {"/roll", 200}, {"/roll", 409}, {"/double", 409}},
			cube: 2, owner: "black",
		},
		{
			name: "roll then double is illegal",
			steps: []struct {
				path string
				want int
			}{{"/roll", 200}, {"/double", 409}},
			cube: 1, owner: "centre",
		},
		{
			name:  "roll when it is not white",
			setup: func(s *game.Session) { s.Board.Turn = bg.Black },
			steps: []struct {
				path string
				want int
			}{{"/roll", 409}},
			cube: 1, owner: "centre",
		},
		{
			name:  "wrong owner",
			setup: func(s *game.Session) { s.Board.CubeValue = 2; s.Board.CubeOwner = bg.CubeBlack },
			steps: []struct {
				path string
				want int
			}{{"/double", 409}},
			cube: 2, owner: "black",
		},
		{
			name:  "beaver",
			setup: offer(2, bg.CubeBlack),
			steps: []struct {
				path string
				want int
			}{{"/double", 409}},
			cube: 2, owner: "black",
		},
		{
			name:  "past 64",
			setup: func(s *game.Session) { s.Board.CubeValue = 64; s.Board.CubeOwner = bg.CubeWhite },
			steps: []struct {
				path string
				want int
			}{{"/double", 409}},
			cube: 64, owner: "white",
		},
		{
			name: "take or drop with nothing pending",
			steps: []struct {
				path string
				want int
			}{{"/take", 409}, {"/drop", 409}},
			cube: 1, owner: "centre",
		},
		{
			name:  "take hands the cube to white at 2x",
			setup: offer(2, bg.CubeBlack),
			steps: []struct {
				path string
				want int
			}{{"/take", 200}},
			cube: 4, owner: "white",
		},
		{
			name:  "drop ends at the current value",
			setup: offer(4, bg.CubeBlack),
			steps: []struct {
				path string
				want int
			}{{"/drop", 200}},
			cube: 4, owner: "black",
			points: 4, over: true,
		},
		{
			name:      "move while a double is pending",
			rollFirst: true,
			setup:     func(s *game.Session) { s.PendingDouble = bg.Black },
			steps: []struct {
				path string
				want int
			}{{"/move", 409}},
			cube: 1, owner: "centre",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store, h := newHandler(t)
			id := startToRoll(t, h)
			if tc.rollFirst {
				rec := doJSON(t, h, http.MethodPost, "/api/v1/game/"+id+"/roll", nil)
				if rec.Code != http.StatusOK {
					t.Fatalf("roll: %d %s", rec.Code, rec.Body.String())
				}
			}
			if tc.setup != nil {
				tc.setup(mustSession(t, store, id))
			}
			var last cubeState
			for i, step := range tc.steps {
				var body any
				if step.path == "/move" {
					body = map[string]any{"plays": []bg.Play{{From: 1, To: 0}}}
				}
				rec := doJSON(t, h, http.MethodPost, "/api/v1/game/"+id+step.path, body)
				if rec.Code != step.want {
					t.Fatalf("step %d %s: status %d, want %d, body %s", i, step.path, rec.Code, step.want, rec.Body.String())
				}
				if step.want == http.StatusOK {
					last = decodeState(t, rec)
					if step.path == "/double" && last.Dice != [2]int8{} {
						t.Fatalf("double rolled the dice: %v", last.Dice)
					}
					if step.path == "/roll" && (last.Dice[0] < 1 || last.Dice[1] < 1) {
						t.Fatalf("roll left dice %v", last.Dice)
					}
					continue
				}
				var errBody struct {
					Error string `json:"error"`
				}
				decodeJSON(t, rec, &errBody)
				if errBody.Error == "" {
					t.Fatal("expected an error message")
				}
			}
			got := last
			if got.CubeValue == 0 {
				rec := doJSON(t, h, http.MethodGet, "/api/v1/game/"+id, nil)
				got = decodeState(t, rec)
			}
			if got.CubeValue != tc.cube || got.CubeOwner != tc.owner || got.GameOver != tc.over {
				t.Fatalf("state %+v, want cube %d %s over %v", got, tc.cube, tc.owner, tc.over)
			}
			if tc.over {
				if got.Result == nil || got.Result.Points != tc.points || got.Result.Winner != "black" {
					t.Fatalf("result %+v, want %d", got.Result, tc.points)
				}
				parsed, err := bg.ParseXGID(got.XGID)
				if err != nil {
					t.Fatal(err)
				}
				if parsed.CubeValue != tc.cube || parsed.CubeOwner != bg.CubeBlack {
					t.Fatalf("xgid cube %d %s", parsed.CubeValue, parsed.CubeOwner)
				}
			}
		})
	}
}

func TestJacobyGammonScoresOne(t *testing.T) {
	tests := []struct {
		name   string
		cube   int8
		owner  bg.CubeOwner
		points int
	}{
		{name: "centred cube", cube: 1, owner: bg.CubeCentre, points: 1},
		{name: "cube at 2", cube: 2, owner: bg.CubeWhite, points: 4},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, h := newHandler(t)
			b := bg.Board{OffWhite: 14, Turn: bg.White, CubeValue: tc.cube, CubeOwner: tc.owner, Rules: bg.RuleJacoby}
			b.Points[1] = 1
			b.Points[12] = -15
			b.SetDice(1, 2)
			rec := doJSON(t, h, http.MethodPost, "/api/v1/game/xgid", map[string]string{
				"xgid":       bg.EncodeXGID(&b),
				"difficulty": "random",
			})
			if rec.Code != http.StatusOK {
				t.Fatalf("load %d %s", rec.Code, rec.Body.String())
			}
			var started struct {
				ID string `json:"id"`
			}
			decodeJSON(t, rec, &started)
			rec = doJSON(t, h, http.MethodPost, "/api/v1/game/"+started.ID+"/move", map[string]any{
				"plays": []bg.Play{{From: 1, To: 0}},
			})
			if rec.Code != http.StatusOK {
				t.Fatalf("move %d %s", rec.Code, rec.Body.String())
			}
			st := decodeState(t, rec)
			if !st.GameOver || st.Winner != "white" {
				t.Fatalf("state %+v", st)
			}
			if st.Result == nil || st.Result.Points != tc.points || st.Result.Winner != "white" {
				t.Fatalf("result %+v, want %d", st.Result, tc.points)
			}
		})
	}
}

func TestJacobyOffXGIDGammonScoresTwo(t *testing.T) {
	_, h := newHandler(t)
	b := bg.Board{OffWhite: 14, Turn: bg.White, CubeValue: 1, CubeOwner: bg.CubeCentre}
	b.Points[1] = 1
	b.Points[12] = -15
	b.SetDice(1, 2)
	rec := doJSON(t, h, http.MethodPost, "/api/v1/game/xgid", map[string]string{
		"xgid":       bg.EncodeXGID(&b),
		"difficulty": "random",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("load %d %s", rec.Code, rec.Body.String())
	}
	var started struct {
		ID string `json:"id"`
	}
	decodeJSON(t, rec, &started)
	rec = doJSON(t, h, http.MethodPost, "/api/v1/game/"+started.ID+"/move", map[string]any{
		"plays": []bg.Play{{From: 1, To: 0}},
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("move %d %s", rec.Code, rec.Body.String())
	}
	st := decodeState(t, rec)
	if !st.GameOver || st.Result == nil || st.Result.Points != 2 || st.Result.Winner != "white" {
		t.Fatalf("result %+v, want jacoby-off gammon 2", st.Result)
	}
}

func mustSession(t *testing.T, store *game.Store, id string) *game.Session {
	t.Helper()
	sess, err := store.Get(id)
	if err != nil {
		t.Fatal(err)
	}
	return sess
}

func TestBotLeavesAClearNoDouble(t *testing.T) {
	_, h := newHandler(t)
	b := bg.NewStartingBoard()
	b.Turn = bg.Black
	rec := doJSON(t, h, http.MethodPost, "/api/v1/game/xgid", map[string]string{
		"xgid":       bg.EncodeXGID(&b),
		"difficulty": "random",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("load %d %s", rec.Code, rec.Body.String())
	}
	st := decodeState(t, rec)
	if st.PendingDouble != "" || st.CubeValue != 1 || st.CubeOwner != "centre" || st.Turn != "white" {
		t.Fatalf("bot doubled or sat on the opening: %+v", st)
	}
}

func TestBotDoublesAndDropsFromTheMarket(t *testing.T) {
	t.Setenv("PIP_BOT_OFFERS_DOUBLE", "1")
	_, h := newHandler(t)
	offered := loadCube(t, h, "XGID=-------------N----------a-:0:0:-1:00:0:0:0:0:10")
	if offered.PendingDouble != "black" || offered.CubeValue != 1 || offered.GameOver {
		t.Fatalf("bot should offer the cash: %+v", offered)
	}
	dropped := doJSON(t, h, http.MethodPost, "/api/v1/game/"+offered.ID+"/drop", nil)
	if dropped.Code != http.StatusOK {
		t.Fatalf("drop %d %s", dropped.Code, dropped.Body.String())
	}
	st := decodeState(t, dropped)
	if !st.GameOver || st.Winner != "black" || st.Result == nil || st.Result.Points != 1 {
		t.Fatalf("drop result %+v", st)
	}

	cash := loadCube(t, h, "XGID=-A----------------------n-:0:0:1:00:0:0:0:0:10")
	if cash.PendingDouble != "" || cash.Turn != "white" || cash.Dice != [2]int8{} {
		t.Fatalf("white should be to act on the cube: %+v", cash)
	}
	rec := doJSON(t, h, http.MethodPost, "/api/v1/game/"+cash.ID+"/double", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("double %d %s", rec.Code, rec.Body.String())
	}
	st = decodeState(t, rec)
	if !st.GameOver || st.Winner != "white" || st.Result == nil || st.Result.Points != 1 || st.Result.Winner != "white" {
		t.Fatalf("bot should drop the cash: %+v", st)
	}
}

func TestBotOfferFlagOffNeverSticks(t *testing.T) {
	t.Setenv("PIP_BOT_OFFERS_DOUBLE", "")
	_, h := newHandler(t)

	// This race is a double. With the flag off the bot rolls instead of
	// leaving pendingDouble set, which is what used to block /roll.
	st := loadCube(t, h, "XGID=-------------N----------a-:0:0:-1:00:0:0:0:0:10")
	if st.PendingDouble != "" {
		t.Fatalf("pending double with the flag off: %+v", st)
	}
	if !st.GameOver && st.Turn == "black" && st.Dice == [2]int8{} {
		t.Fatalf("stuck before the bot rolled: %+v", st)
	}

	rec := doJSON(t, h, http.MethodPost, "/api/v1/game/start", map[string]any{"difficulty": "random"})
	if rec.Code != http.StatusOK {
		t.Fatalf("start %d %s", rec.Code, rec.Body.String())
	}
	started := decodeState(t, rec)
	for step := 0; step < 4; step++ {
		cur := getCube(t, h, started.ID)
		if cur.PendingDouble != "" {
			t.Fatalf("step %d pending %q", step, cur.PendingDouble)
		}
		if cur.GameOver {
			return
		}
		if cur.Turn != "white" {
			t.Fatalf("step %d turn %s, want white", step, cur.Turn)
		}
		acted := rec
		if cur.Dice[0] < 1 || cur.Dice[1] < 1 {
			acted = doJSON(t, h, http.MethodPost, "/api/v1/game/"+started.ID+"/roll", nil)
			if acted.Code != http.StatusOK {
				t.Fatalf("roll %d %s", acted.Code, acted.Body.String())
			}
			cur = decodeState(t, acted)
			if cur.PendingDouble != "" || (!cur.GameOver && (cur.Dice[0] < 1 || cur.Dice[1] < 1)) {
				t.Fatalf("roll did not clear the cube wait: %+v", cur)
			}
			if cur.GameOver {
				return
			}
		}
		var ready struct {
			LegalMoves []bg.Move `json:"legalMoves"`
		}
		decodeJSON(t, acted, &ready)
		if len(ready.LegalMoves) == 0 {
			got := getCube(t, h, started.ID)
			if got.GameOver {
				return
			}
			t.Fatalf("no move after the roll: %+v", got)
		}
		postPlays(t, h, started.ID, ready.LegalMoves[0].Plays)
		after := getCube(t, h, started.ID)
		if after.PendingDouble != "" {
			t.Fatalf("move left a pending double: %+v", after)
		}
		if !after.GameOver && after.Turn == "black" && after.Dice == [2]int8{} {
			t.Fatalf("stuck on the bot after a move: %+v", after)
		}
	}
}

func getCube(t *testing.T, h http.Handler, id string) cubeState {
	t.Helper()
	rec := doJSON(t, h, http.MethodGet, "/api/v1/game/"+id, nil)
	if rec.Code == http.StatusGone {
		return cubeState{GameOver: true}
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("get %d %s", rec.Code, rec.Body.String())
	}
	return decodeState(t, rec)
}

func TestCubeActionGrades(t *testing.T) {
	_, h := newHandler(t)

	t.Run("cash double is top", func(t *testing.T) {
		cash := loadCube(t, h, "XGID=-A----------------------n-:0:0:1:00:0:0:0:0:10")
		rec := doJSON(t, h, http.MethodPost, "/api/v1/game/"+cash.ID+"/double", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("double %d %s", rec.Code, rec.Body.String())
		}
		st := decodeState(t, rec)
		if st.LastGrade == nil || st.LastGrade.Kind != "cube" || st.LastGrade.CubeAction != "double" || st.LastGrade.Label != "top" {
			t.Fatalf("cash double grade %+v", st.LastGrade)
		}
		detail := doJSON(t, h, http.MethodGet, "/api/v1/history/"+cash.ID, nil)
		if detail.Code != http.StatusOK {
			t.Fatalf("history %d %s", detail.Code, detail.Body.String())
		}
		var full struct {
			GradeCounts struct {
				Top int `json:"top"`
			} `json:"gradeCounts"`
			Log struct {
				Header struct {
					Version uint8 `json:"version"`
				} `json:"header"`
				Events []struct {
					Kind       uint8  `json:"kind"`
					Decision   bool   `json:"decision"`
					CubeAction string `json:"cubeAction"`
					LossMilli  uint16 `json:"lossMilli"`
				} `json:"events"`
			} `json:"log"`
		}
		decodeJSON(t, detail, &full)
		if full.Log.Header.Version != gamelog.VersionV6 {
			t.Fatalf("log version %d", full.Log.Header.Version)
		}
		if len(full.Log.Events) == 0 || full.Log.Events[0].Kind != gamelog.KindDouble || !full.Log.Events[0].Decision || full.Log.Events[0].CubeAction != "double" {
			t.Fatalf("cube event %+v", full.Log.Events)
		}
		if full.GradeCounts.Top < 1 {
			t.Fatalf("history should count the cube grade %+v", full.GradeCounts)
		}
	})

	t.Run("opening roll is top no-double", func(t *testing.T) {
		id := startToRoll(t, h)
		rec := doJSON(t, h, http.MethodPost, "/api/v1/game/"+id+"/roll", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("roll %d %s", rec.Code, rec.Body.String())
		}
		st := decodeState(t, rec)
		if st.LastGrade == nil || st.LastGrade.Kind != "cube" || st.LastGrade.CubeAction != "no double" || st.LastGrade.Label != "top" {
			t.Fatalf("opening roll grade %+v", st.LastGrade)
		}
	})

	t.Run("opening double is not top", func(t *testing.T) {
		id := startToRoll(t, h)
		rec := doJSON(t, h, http.MethodPost, "/api/v1/game/"+id+"/double", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("double %d %s", rec.Code, rec.Body.String())
		}
		st := decodeState(t, rec)
		if st.LastGrade == nil || st.LastGrade.CubeAction != "double" || st.LastGrade.BestAction != "no double" || st.LastGrade.Label == "top" {
			t.Fatalf("opening double grade %+v", st.LastGrade)
		}
	})

	t.Run("crawford roll is not a cube grade", func(t *testing.T) {
		st := loadCube(t, h, "XGID=-A----------------------n-:0:0:1:00:6:0:1:7:10")
		rec := doJSON(t, h, http.MethodPost, "/api/v1/game/"+st.ID+"/roll", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("roll %d %s", rec.Code, rec.Body.String())
		}
		got := decodeState(t, rec)
		if got.LastGrade != nil && got.LastGrade.Kind == "cube" {
			t.Fatalf("crawford roll graded a cube action: %+v", got.LastGrade)
		}
	})
}

func TestCubeTakeAndDropGrades(t *testing.T) {
	t.Setenv("PIP_BOT_OFFERS_DOUBLE", "1")
	_, h := newHandler(t)

	offered := loadCube(t, h, "XGID=-------------N----------a-:0:0:-1:00:0:0:0:0:10")
	if offered.PendingDouble != "black" {
		t.Fatalf("bot should offer: %+v", offered)
	}
	dropped := doJSON(t, h, http.MethodPost, "/api/v1/game/"+offered.ID+"/drop", nil)
	if dropped.Code != http.StatusOK {
		t.Fatalf("drop %d %s", dropped.Code, dropped.Body.String())
	}
	st := decodeState(t, dropped)
	if st.LastGrade == nil || st.LastGrade.CubeAction != "drop" || st.LastGrade.Label != "top" {
		t.Fatalf("drop grade %+v", st.LastGrade)
	}

	again := loadCube(t, h, "XGID=-------------N----------a-:0:0:-1:00:0:0:0:0:10")
	took := doJSON(t, h, http.MethodPost, "/api/v1/game/"+again.ID+"/take", nil)
	if took.Code != http.StatusOK {
		t.Fatalf("take %d %s", took.Code, took.Body.String())
	}
	st = decodeState(t, took)
	if st.LastGrade == nil || st.LastGrade.CubeAction != "take" || st.LastGrade.BestAction != "drop" || st.LastGrade.Label == "top" {
		t.Fatalf("taking a cash should not be top: %+v", st.LastGrade)
	}
}

func TestBotDoesNotDoubleInCrawford(t *testing.T) {
	_, h := newHandler(t)
	st := loadCube(t, h, "XGID=-------------N----------a-:0:0:-1:00:6:0:1:7:10")
	if st.PendingDouble != "" || st.CubeValue != 1 || st.Turn == "black" && st.Dice == [2]int8{} {
		t.Fatalf("bot doubled in the Crawford game: %+v", st)
	}
}

func loadCube(t *testing.T, h http.Handler, xgid string) cubeState {
	t.Helper()
	rec := doJSON(t, h, http.MethodPost, "/api/v1/game/xgid", map[string]string{
		"xgid":       xgid,
		"difficulty": "random",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("load %d %s", rec.Code, rec.Body.String())
	}
	return decodeState(t, rec)
}

type cubeState struct {
	ID            string      `json:"id"`
	GameOver      bool        `json:"gameOver"`
	Winner        string      `json:"winner"`
	Turn          string      `json:"turn"`
	CubeValue     int8        `json:"cubeValue"`
	CubeOwner     string      `json:"cubeOwner"`
	PendingDouble string      `json:"pendingDouble"`
	Dice          [2]int8     `json:"dice"`
	XGID          string      `json:"xgid"`
	Result        *cubeResult `json:"result"`
	LastGrade     *cubeGrade  `json:"lastGrade"`
}

type cubeGrade struct {
	Label      string  `json:"label"`
	Loss       float64 `json:"loss"`
	Rank       int     `json:"rank"`
	Kind       string  `json:"kind"`
	CubeAction string  `json:"cubeAction"`
	BestAction string  `json:"bestAction"`
}

type cubeResult struct {
	Winner string `json:"winner"`
	Points int    `json:"points"`
}

func decodeState(t *testing.T, rec *httptest.ResponseRecorder) cubeState {
	t.Helper()
	var st cubeState
	decodeJSON(t, rec, &st)
	return st
}

func TestHistoryIncludesCubeAndMatch(t *testing.T) {
	_, h := newHandler(t)
	id := startToRoll(t, h)
	dbl := doJSON(t, h, http.MethodPost, "/api/v1/game/"+id+"/double", nil)
	if dbl.Code != http.StatusOK {
		t.Fatalf("double: %d %s", dbl.Code, dbl.Body.String())
	}
	st := decodeState(t, dbl)
	detail := doJSON(t, h, http.MethodGet, "/api/v1/history/"+id, nil)
	if detail.Code != http.StatusOK {
		t.Fatalf("history: %d %s", detail.Code, detail.Body.String())
	}
	var full struct {
		CubeValue int    `json:"cubeValue"`
		CubeOwner string `json:"cubeOwner"`
		Match     *struct {
			Length int `json:"length"`
		} `json:"match"`
		Log struct {
			Header struct {
				Version     uint8 `json:"version"`
				MatchLength uint8 `json:"matchLength"`
				CubeValue   uint8 `json:"cubeValue"`
			} `json:"header"`
			Events []struct {
				Kind      uint8 `json:"kind"`
				CubeValue uint8 `json:"cubeValue"`
				CubeOwner uint8 `json:"cubeOwner"`
			} `json:"events"`
		} `json:"log"`
	}
	decodeJSON(t, detail, &full)
	if full.Log.Header.Version < 5 {
		t.Fatalf("want v5+ log, got %+v", full.Log.Header)
	}
	if full.Match != nil {
		t.Fatalf("money game sent match: %+v", full.Match)
	}
	if full.CubeValue != int(st.CubeValue) || full.CubeOwner != st.CubeOwner {
		t.Fatalf("history cube %d %s want %d %s", full.CubeValue, full.CubeOwner, st.CubeValue, st.CubeOwner)
	}
	var sawDouble, sawTakeOrDrop bool
	for _, e := range full.Log.Events {
		if e.Kind == 4 {
			sawDouble = true
		}
		if e.Kind == 5 || e.Kind == 6 {
			sawTakeOrDrop = true
		}
	}
	if !sawDouble || !sawTakeOrDrop {
		t.Fatalf("cube events missing: %+v", full.Log.Events)
	}
}

func TestHistoryIncludesMatchScore(t *testing.T) {
	_, h := newHandler(t)
	rec := doJSON(t, h, http.MethodPost, "/api/v1/game/start", map[string]any{
		"difficulty":  "random",
		"matchLength": 7,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("start: %d %s", rec.Code, rec.Body.String())
	}
	st := decodeState(t, rec)
	detail := doJSON(t, h, http.MethodGet, "/api/v1/history/"+st.ID, nil)
	if detail.Code != http.StatusOK {
		t.Fatalf("history: %d %s", detail.Code, detail.Body.String())
	}
	var full struct {
		CubeValue int `json:"cubeValue"`
		Match     *struct {
			Length     int  `json:"length"`
			ScoreWhite int  `json:"scoreWhite"`
			ScoreBlack int  `json:"scoreBlack"`
			Game       int  `json:"game"`
			Crawford   bool `json:"crawford"`
		} `json:"match"`
	}
	decodeJSON(t, detail, &full)
	if full.Match == nil || full.Match.Length != 7 || full.Match.ScoreWhite != 0 || full.CubeValue != 1 {
		t.Fatalf("match history %+v cube %d", full.Match, full.CubeValue)
	}
}
