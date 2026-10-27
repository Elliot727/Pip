package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/gamelog"
)

func TestQuizNext(t *testing.T) {
	opening := quizOpeningBoard()
	if n := len(opening.LegalMoves()); n <= 1 {
		t.Fatalf("opening legal moves %d, want more than one", n)
	}
	openingXGID := bg.EncodeXGID(&opening)

	cases := []struct {
		name    string
		path    string
		seed    func(t *testing.T, database *db.DB)
		status  int
		wantErr string
		want    *quizNextResponse
	}{
		{
			name:   "returns a blunder position",
			path:   "/api/v1/quiz/next?source=mine",
			seed:   seedQuizBlunder,
			status: http.StatusOK,
			want:   &quizNextResponse{XGID: openingXGID, Dice: [2]int{3, 1}},
		},
		{
			name:   "skips single-legal-play positions",
			path:   "/api/v1/quiz/next?source=mine",
			seed:   seedQuizSingleLegal,
			status: http.StatusNoContent,
		},
		{
			name:   "loaded xgid game is not served",
			path:   "/api/v1/quiz/next?source=mine",
			seed:   seedQuizLoadedXGID,
			status: http.StatusNoContent,
		},
		{
			name:   "empty history",
			path:   "/api/v1/quiz/next?source=mine",
			status: http.StatusNoContent,
		},
		{
			name:    "missing source",
			path:    "/api/v1/quiz/next",
			status:  http.StatusBadRequest,
			wantErr: "invalid source",
		},
		{
			name:    "unknown source",
			path:    "/api/v1/quiz/next?source=bot",
			status:  http.StatusBadRequest,
			wantErr: "want mine",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := newHistoryHandler(t, tc.seed)
			rec := doJSON(t, h, http.MethodGet, tc.path, nil)
			if rec.Code != tc.status {
				t.Fatalf("status %d, want %d, body %s", rec.Code, tc.status, rec.Body.Bytes())
			}
			if tc.wantErr != "" {
				var resp struct {
					Error string `json:"error"`
				}
				if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(resp.Error, tc.wantErr) {
					t.Fatalf("error %q, want substring %q", resp.Error, tc.wantErr)
				}
				return
			}
			if tc.status == http.StatusNoContent {
				if rec.Body.Len() != 0 {
					t.Fatalf("204 body %s", rec.Body.Bytes())
				}
				return
			}
			var got quizNextResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("body %s: %v", rec.Body.Bytes(), err)
			}
			if tc.want != nil && (got.XGID != tc.want.XGID || got.Dice != tc.want.Dice) {
				t.Fatalf("got %+v, want %+v", got, *tc.want)
			}
		})
	}
}

func quizOpeningBoard() bg.Board {
	b := bg.NewStartingBoard()
	b.Turn = bg.White
	b.SetDice(3, 1)
	return b
}

// seedQuizBlunder is the opening 3-1, a choice, stored at the blunder-bank cutoff.
func seedQuizBlunder(t *testing.T, database *db.DB) {
	t.Helper()
	events := []gamelog.Event{{
		Kind:      gamelog.KindTurn,
		Side:      gamelog.SideWhite,
		D1:        3,
		D2:        1,
		Decision:  true,
		LossMilli: 20,
		Plays:     []gamelog.Play{{From: 8, To: 5}, {From: 6, To: 5}},
	}}
	insertQuizLog(t, database, "blunder", events)
}

// seedQuizSingleLegal reaches a position whose only legal play is 13/11 and
// records that decision above the bank cutoff. It must not be served.
func seedQuizSingleLegal(t *testing.T, database *db.DB) {
	t.Helper()
	setup := []gamelog.Event{
		{Kind: gamelog.KindTurn, Side: gamelog.SideWhite, D1: 6, D2: 5, Plays: whiteSculpt()},
		{Kind: gamelog.KindTurn, Side: gamelog.SideBlack, D1: 6, D2: 5, Plays: blackSculpt()},
	}
	b := bg.NewStartingBoard()
	for _, e := range setup {
		b.Turn = gamelog.ColorFromSide(e.Side)
		b.ApplyMoveForced(bg.Move{Plays: playsFromLog(e)})
	}
	b.Turn = bg.White
	b.SetDice(6, 2)
	moves := b.LegalMoves()
	if len(moves) != 1 || len(moves[0].Plays) != 1 || moves[0].Plays[0] != (bg.Play{From: 13, To: 11}) {
		t.Fatalf("fixture legal moves %+v, want only 13/11", moves)
	}
	events := append(setup, gamelog.Event{
		Kind:      gamelog.KindTurn,
		Side:      gamelog.SideWhite,
		D1:        6,
		D2:        2,
		Decision:  true,
		LossMilli: 100,
		Plays:     []gamelog.Play{{From: 13, To: 11}},
	})
	insertQuizLog(t, database, "single", events)
}

func whiteSculpt() []gamelog.Play {
	return append(append(append(
		repeatOff(24, 2),
		repeatOff(8, 3)...),
		repeatOff(6, 5)...),
		repeatOff(13, 4)...)
}

func blackSculpt() []gamelog.Play {
	plays := append(append(append(
		repeatOff(1, 2),
		repeatOff(12, 5)...),
		repeatOff(17, 3)...),
		repeatOff(19, 1)...)
	plays = append(plays,
		gamelog.Play{From: 19, To: 7},
		gamelog.Play{From: 19, To: 7},
		gamelog.Play{From: 19, To: 5},
		gamelog.Play{From: 19, To: 5},
	)
	return plays
}

func repeatOff(from uint8, n int) []gamelog.Play {
	plays := make([]gamelog.Play, n)
	for i := range plays {
		plays[i] = gamelog.Play{From: from, To: 0}
	}
	return plays
}

// seedQuizLoadedXGID is a bar-entry decision that is legal only on a loaded
// position. Replaying it from the opening must drop the game.
func seedQuizLoadedXGID(t *testing.T, database *db.DB) {
	t.Helper()
	loaded := bg.Board{Turn: bg.White, BarWhite: 1, OffWhite: 14, OffBlack: 15}
	loaded.SetDice(3, 1)
	moves := loaded.LegalMoves()
	if len(moves) <= 1 || len(moves[0].Plays) == 0 {
		t.Fatalf("loaded legal moves %+v, want a choice", moves)
	}
	plays := moves[0].Plays
	opening := bg.NewStartingBoard()
	opening.Turn = bg.White
	opening.SetDice(3, 1)
	if _, err := positionAfterPlays(opening, plays); err == nil {
		t.Fatal("loaded plays are legal from the opening")
	}
	logged := make([]gamelog.Play, len(plays))
	for i, p := range plays {
		logged[i] = gamelog.Play{From: uint8(p.From), To: uint8(p.To)}
	}
	insertQuizLog(t, database, "xgid", []gamelog.Event{{
		Kind:      gamelog.KindTurn,
		Side:      gamelog.SideWhite,
		D1:        3,
		D2:        1,
		Decision:  true,
		LossMilli: 80,
		Plays:     logged,
	}})
}

func insertQuizLog(t *testing.T, database *db.DB, id string, events []gamelog.Event) {
	t.Helper()
	h := gamelog.Header{
		Version:  gamelog.VersionV4,
		Analysis: 1,
		First:    gamelog.SideWhite,
		BotLevel: uint8(bg.DiffBasic0),
		OpenW:    3,
		OpenB:    1,
	}
	if err := database.UpsertGame(id, utc(2026, 1, 1, 0, 0, 0), bg.DiffBasic0.Label(), h, events, "finished", gamelog.SideWhite, 0, ""); err != nil {
		t.Fatal(err)
	}
}
