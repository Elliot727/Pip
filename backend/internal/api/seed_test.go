package api

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/game"
	"github.com/Elliot727/pip-backend/internal/gamelog"
)

func TestSeededGamesReplayDice(t *testing.T) {
	const turns = 2
	tests := []struct {
		name string
		a, b *int64
		same bool
	}{
		{name: "same seed", a: seedPtr(42), b: seedPtr(42), same: true},
		{name: "different seeds", a: seedPtr(42), b: seedPtr(99), same: false},
		{name: "zero seed", a: seedPtr(0), b: seedPtr(0), same: true},
		{name: "negative seed", a: seedPtr(-11), b: seedPtr(-11), same: true},
		{name: "omitted seed", a: nil, b: nil, same: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := game.NewStore(nil)
			h := New(store).Handler()
			idA, seedA := startSeeded(t, h, tt.a)
			idB, seedB := startSeeded(t, h, tt.b)
			if tt.a == nil && seedA == seedB {
				t.Fatalf("omitted seeds collided: %d", seedA)
			}

			script := scriptedMoves(t, h, idA, turns)
			if tt.same {
				replayMoves(t, h, idB, script)
			} else {
				scriptedMoves(t, h, idB, turns)
			}

			logA := diceTrace(t, store, idA)
			logB := diceTrace(t, store, idB)
			if !strings.Contains(logA, " ") || !strings.Contains(logB, " ") {
				t.Fatalf("dice log missing turns: %q %q", logA, logB)
			}
			if tt.same && logA != logB {
				t.Fatalf("same seed dice logs differ\n%s\n%s", logA, logB)
			}
			if !tt.same && logA == logB {
				t.Fatalf("dice logs matched for seeds %d and %d: %s", seedA, seedB, logA)
			}
		})
	}
}

func seedPtr(v int64) *int64 { return &v }

func startSeeded(t *testing.T, h http.Handler, seed *int64) (string, int64) {
	t.Helper()
	body := map[string]any{"difficulty": "basic"}
	if seed != nil {
		body["seed"] = *seed
	}
	rec := doJSON(t, h, http.MethodPost, "/api/v1/game/start", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("start: %d %s", rec.Code, rec.Body.String())
	}
	var started struct {
		ID   string `json:"id"`
		Seed int64  `json:"seed"`
	}
	decodeJSON(t, rec, &started)
	if started.ID == "" {
		t.Fatal("start response missing id")
	}
	if seed != nil && started.Seed != *seed {
		t.Fatalf("start echoed seed %d, want %d", started.Seed, *seed)
	}

	rec = doJSON(t, h, http.MethodGet, "/api/v1/game/"+started.ID, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("get: %d %s", rec.Code, rec.Body.String())
	}
	var fetched struct {
		ID   string `json:"id"`
		Seed int64  `json:"seed"`
	}
	decodeJSON(t, rec, &fetched)
	if fetched.ID != started.ID || fetched.Seed != started.Seed {
		t.Fatalf("GET id/seed %s/%d, start %s/%d", fetched.ID, fetched.Seed, started.ID, started.Seed)
	}
	return started.ID, started.Seed
}

// scriptedMoves plays the first legal move for up to turns human turns.
func scriptedMoves(t *testing.T, h http.Handler, id string, turns int) [][]bg.Play {
	t.Helper()
	var script [][]bg.Play
	for len(script) < turns {
		var st struct {
			GameOver   bool      `json:"gameOver"`
			LegalMoves []bg.Move `json:"legalMoves"`
		}
		rec := doJSON(t, h, http.MethodGet, "/api/v1/game/"+id, nil)
		if rec.Code == http.StatusGone {
			break
		}
		if rec.Code != http.StatusOK {
			t.Fatalf("get: %d %s", rec.Code, rec.Body.String())
		}
		decodeJSON(t, rec, &st)
		if st.GameOver {
			break
		}
		rollIfNeeded(t, h, id)
		rec = doJSON(t, h, http.MethodGet, "/api/v1/game/"+id, nil)
		if rec.Code == http.StatusGone {
			break
		}
		if rec.Code != http.StatusOK {
			t.Fatalf("get: %d %s", rec.Code, rec.Body.String())
		}
		decodeJSON(t, rec, &st)
		if st.GameOver {
			break
		}
		if len(st.LegalMoves) == 0 {
			t.Fatal("no legal moves")
		}
		plays := append([]bg.Play(nil), st.LegalMoves[0].Plays...)
		script = append(script, plays)
		postPlays(t, h, id, plays)
	}
	if len(script) == 0 {
		t.Fatal("scripted no moves")
	}
	return script
}

func replayMoves(t *testing.T, h http.Handler, id string, script [][]bg.Play) {
	t.Helper()
	for _, plays := range script {
		rollIfNeeded(t, h, id)
		postPlays(t, h, id, plays)
	}
}

func rollIfNeeded(t *testing.T, h http.Handler, id string) {
	t.Helper()
	for i := 0; i < 4; i++ {
		rec := doJSON(t, h, http.MethodGet, "/api/v1/game/"+id, nil)
		if rec.Code == http.StatusGone {
			return
		}
		if rec.Code != http.StatusOK {
			t.Fatalf("get: %d %s", rec.Code, rec.Body.String())
		}
		var st struct {
			GameOver      bool    `json:"gameOver"`
			Turn          string  `json:"turn"`
			Dice          [2]int8 `json:"dice"`
			PendingDouble string  `json:"pendingDouble"`
		}
		decodeJSON(t, rec, &st)
		if st.GameOver {
			return
		}
		if st.PendingDouble == "black" {
			rec = doJSON(t, h, http.MethodPost, "/api/v1/game/"+id+"/take", nil)
			if rec.Code != http.StatusOK {
				t.Fatalf("take: %d %s", rec.Code, rec.Body.String())
			}
			continue
		}
		if st.Turn != "white" || (st.Dice[0] >= 1 && st.Dice[1] >= 1) {
			return
		}
		rec = doJSON(t, h, http.MethodPost, "/api/v1/game/"+id+"/roll", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("roll: %d %s", rec.Code, rec.Body.String())
		}
		return
	}
}

func postPlays(t *testing.T, h http.Handler, id string, plays []bg.Play) {
	t.Helper()
	rec := doJSON(t, h, http.MethodPost, "/api/v1/game/"+id+"/move", map[string]any{"plays": plays})
	if rec.Code != http.StatusOK {
		t.Fatalf("move: %d %s", rec.Code, rec.Body.String())
	}
}

func diceTrace(t *testing.T, store *game.Store, id string) string {
	t.Helper()
	sess, err := store.Get(id)
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "open:%d,%d", sess.LogHeader.OpenW, sess.LogHeader.OpenB)
	for _, e := range sess.LogEvents {
		if e.Kind == gamelog.KindTurn || e.Kind == gamelog.KindPass {
			fmt.Fprintf(&b, " %d:%d,%d", e.Kind, e.D1, e.D2)
		}
	}
	if !sess.GameOver {
		fmt.Fprintf(&b, " next:%d,%d", sess.TurnDice[0], sess.TurnDice[1])
	}
	return b.String()
}
