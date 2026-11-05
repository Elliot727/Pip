package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/game"
)

func TestCubeHandlers(t *testing.T) {
	t.Run("double then take", func(t *testing.T) {
		store, h := newHandler(t)
		id := startQuietGame(t, h)
		sess := mustSession(t, store, id)
		clearRoll(sess)

		rec := doJSON(t, h, http.MethodPost, "/api/v1/game/"+id+"/double", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
		}
		st := decodeState(t, rec)
		if st.GameOver || st.CubeValue != 2 || st.CubeOwner != "black" {
			t.Fatalf("state %+v", st)
		}
		if st.Dice[0] < 1 || st.Dice[1] < 1 {
			t.Fatalf("expected a roll after the take, dice %v", st.Dice)
		}
		if st.Result != nil {
			t.Fatalf("game still going, result %+v", st.Result)
		}
		parsed, err := bg.ParseXGID(st.XGID)
		if err != nil {
			t.Fatal(err)
		}
		if parsed.CubeValue != 2 || parsed.CubeOwner != bg.CubeBlack {
			t.Fatalf("xgid cube %d %s", parsed.CubeValue, parsed.CubeOwner)
		}
	})

	t.Run("drop ends at the current value", func(t *testing.T) {
		store, h := newHandler(t)
		id := startQuietGame(t, h)
		sess := mustSession(t, store, id)
		clearRoll(sess)
		sess.Board.CubeValue = 4
		sess.Board.CubeOwner = bg.CubeBlack
		sess.PendingDouble = bg.Black

		rec := doJSON(t, h, http.MethodPost, "/api/v1/game/"+id+"/drop", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
		}
		st := decodeState(t, rec)
		if !st.GameOver || st.Winner != "black" || st.CubeValue != 4 || st.CubeOwner != "black" {
			t.Fatalf("state %+v", st)
		}
		if st.Result == nil || st.Result.Winner != "black" || st.Result.Points != 4 {
			t.Fatalf("result %+v", st.Result)
		}
	})

	t.Run("take hands the cube to the human at 2x", func(t *testing.T) {
		store, h := newHandler(t)
		id := startQuietGame(t, h)
		sess := mustSession(t, store, id)
		clearRoll(sess)
		sess.Board.CubeValue = 2
		sess.Board.CubeOwner = bg.CubeBlack
		sess.PendingDouble = bg.Black

		rec := doJSON(t, h, http.MethodPost, "/api/v1/game/"+id+"/take", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
		}
		st := decodeState(t, rec)
		if st.GameOver || st.CubeValue != 4 || st.CubeOwner != "white" {
			t.Fatalf("state %+v", st)
		}
		parsed, err := bg.ParseXGID(st.XGID)
		if err != nil {
			t.Fatal(err)
		}
		if parsed.CubeValue != 4 || parsed.CubeOwner != bg.CubeWhite {
			t.Fatalf("xgid cube %d %s", parsed.CubeValue, parsed.CubeOwner)
		}
	})

	t.Run("illegal", func(t *testing.T) {
		tests := []struct {
			name   string
			method string
			path   string
			setup  func(*game.Session)
			want   int
		}{
			{
				name:   "double after rolling",
				method: http.MethodPost,
				path:   "/double",
				want:   http.StatusConflict,
			},
			{
				name:   "double wrong owner",
				method: http.MethodPost,
				path:   "/double",
				setup: func(s *game.Session) {
					clearRoll(s)
					s.Board.CubeValue = 2
					s.Board.CubeOwner = bg.CubeBlack
				},
				want: http.StatusConflict,
			},
			{
				name:   "beaver",
				method: http.MethodPost,
				path:   "/double",
				setup: func(s *game.Session) {
					clearRoll(s)
					s.Board.CubeValue = 2
					s.Board.CubeOwner = bg.CubeBlack
					s.PendingDouble = bg.Black
				},
				want: http.StatusConflict,
			},
			{
				name:   "double past 64",
				method: http.MethodPost,
				path:   "/double",
				setup: func(s *game.Session) {
					clearRoll(s)
					s.Board.CubeValue = 64
					s.Board.CubeOwner = bg.CubeWhite
				},
				want: http.StatusConflict,
			},
			{
				name:   "take with nothing pending",
				method: http.MethodPost,
				path:   "/take",
				want:   http.StatusConflict,
			},
			{
				name:   "drop with nothing pending",
				method: http.MethodPost,
				path:   "/drop",
				want:   http.StatusConflict,
			},
			{
				name:   "move while a double is pending",
				method: http.MethodPost,
				path:   "/move",
				setup: func(s *game.Session) {
					s.PendingDouble = bg.Black
				},
				want: http.StatusConflict,
			},
			{
				name:   "unknown game",
				method: http.MethodPost,
				path:   "/double",
				want:   http.StatusNotFound,
			},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				store, h := newHandler(t)
				id := startQuietGame(t, h)
				if tc.name != "unknown game" {
					if tc.setup != nil {
						tc.setup(mustSession(t, store, id))
					}
				} else {
					id = "missing-game"
				}
				var body any
				if tc.path == "/move" {
					body = map[string]any{"plays": []any{}}
				}
				var cube int8
				var owner bg.CubeOwner
				if tc.name != "unknown game" {
					before := mustSession(t, store, id)
					cube, owner = before.Board.CubeValue, before.Board.CubeOwner
				} else {
					id = "missing-game"
				}
				rec := doJSON(t, h, tc.method, "/api/v1/game/"+id+tc.path, body)
				if rec.Code != tc.want {
					t.Fatalf("status %d, want %d, body %s", rec.Code, tc.want, rec.Body.String())
				}
				var errBody struct {
					Error string `json:"error"`
				}
				decodeJSON(t, rec, &errBody)
				if errBody.Error == "" {
					t.Fatal("expected an error message")
				}
				if tc.name == "unknown game" {
					return
				}
				after := mustSession(t, store, id)
				if after.Board.CubeValue != cube || after.Board.CubeOwner != owner {
					t.Fatalf("cube changed to %d %s", after.Board.CubeValue, after.Board.CubeOwner)
				}
			})
		}
	})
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
			b := bg.Board{OffWhite: 14, Turn: bg.White, CubeValue: tc.cube, CubeOwner: tc.owner}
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

func mustSession(t *testing.T, store *game.Store, id string) *game.Session {
	t.Helper()
	sess, err := store.Get(id)
	if err != nil {
		t.Fatal(err)
	}
	return sess
}

func clearRoll(sess *game.Session) {
	sess.Board.Dice = [2]int8{}
	sess.Board.Remaining = nil
}

type cubeState struct {
	GameOver  bool        `json:"gameOver"`
	Winner    string      `json:"winner"`
	CubeValue int8        `json:"cubeValue"`
	CubeOwner string      `json:"cubeOwner"`
	Dice      [2]int8     `json:"dice"`
	XGID      string      `json:"xgid"`
	Result    *cubeResult `json:"result"`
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
