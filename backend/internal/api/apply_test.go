package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/game"
)

func TestApply(t *testing.T) {
	store := game.NewStore(nil)
	h := New(store).Handler()

	opening := bg.NewStartingBoard()
	opening.Turn = bg.White
	opening.SetDice(3, 1)

	// Black's only checker hits the blot on 6 with the 5. The 1 cannot be
	// played (2 and 7 are both closed), so the hit is the whole turn.
	hit := bg.Board{Turn: bg.Black, OffWhite: 10, OffBlack: 14}
	hit.Points[1] = -1
	hit.Points[2] = 2
	hit.Points[6] = 1
	hit.Points[7] = 2
	hit.SetDice(5, 1)

	bear := bg.Board{Turn: bg.White, OffWhite: 9}
	bear.Points[6] = 2
	bear.Points[5] = 2
	bear.Points[4] = 2
	bear.Points[24] = -15
	bear.SetDice(6, 5)

	ending := bg.Board{Turn: bg.White, OffWhite: 13}
	ending.Points[6] = 1
	ending.Points[5] = 1
	ending.Points[24] = -15
	ending.SetDice(6, 5)

	// 13/7 (6) and 13/8 (5) each stand alone; both continuations are closed
	// on 2. Only one die can be played, so it must be the larger.
	oneDie := bg.Board{Turn: bg.White, OffWhite: 14}
	oneDie.Points[13] = 1
	oneDie.Points[2] = -2
	oneDie.SetDice(6, 5)

	// Every white entry point is closed, so the roll is a pass.
	blocked := bg.Board{Turn: bg.White, BarWhite: 1, OffWhite: 14, OffBlack: 3}
	for p := 19; p <= 24; p++ {
		blocked.Points[p] = -2
	}
	blocked.SetDice(3, 1)

	normal := []bg.Play{{From: 8, To: 5}, {From: 6, To: 5}}
	normalWant := opening
	normalWant.Points[8]--
	normalWant.Points[6]--
	normalWant.Points[5] += 2

	hitPlays := []bg.Play{{From: 1, To: 6}}
	hitWant := hit
	hitWant.Points[1] = 0
	hitWant.Points[6] = -1
	hitWant.BarWhite = 1

	bearPlays := []bg.Play{{From: 6, To: 0}, {From: 5, To: 0}}
	bearWant := bear
	bearWant.Points[6]--
	bearWant.Points[5]--
	bearWant.OffWhite += 2

	endPlays := []bg.Play{{From: 6, To: 0}, {From: 5, To: 0}}
	endWant := ending
	endWant.Points[6] = 0
	endWant.Points[5] = 0
	endWant.OffWhite = 15

	tests := []struct {
		name    string
		board   bg.Board
		plays   []bg.Play
		reorder []bg.Play
		wantErr string
		want    *bg.Board
	}{
		{
			name:  "normal move",
			board: opening,
			plays: normal,
			want:  &normalWant,
		},
		{
			name:  "hit sends checker to the bar",
			board: hit,
			plays: hitPlays,
			want:  &hitWant,
		},
		{
			name:  "bear-off increments off count",
			board: bear,
			plays: bearPlays,
			want:  &bearWant,
		},
		{
			name:  "final bear-off sets gameOver and winner",
			board: ending,
			plays: endPlays,
			want:  &endWant,
		},
		{
			name:    "illegal move",
			board:   opening,
			plays:   []bg.Play{{From: 13, To: 10}, {From: 13, To: 11}},
			wantErr: "illegal move",
		},
		{
			name:    "partial move",
			board:   opening,
			plays:   []bg.Play{{From: 8, To: 5}},
			wantErr: "illegal move",
		},
		{
			name:  "empty plays when there is no legal move",
			board: blocked,
			plays: []bg.Play{},
			want:  &blocked,
		},
		{
			name:    "same plays in a different order",
			board:   opening,
			plays:   normal,
			reorder: []bg.Play{{From: 6, To: 5}, {From: 8, To: 5}},
			want:    &normalWant,
		},
		{
			name:    "empty plays while moves exist",
			board:   opening,
			plays:   []bg.Play{},
			wantErr: "illegal move",
		},
		{
			name:    "smaller die when the larger is playable",
			board:   oneDie,
			plays:   []bg.Play{{From: 13, To: 8}},
			wantErr: "illegal move",
		},
		{
			name:  "more than 4 plays",
			board: opening,
			plays: []bg.Play{
				{From: 8, To: 5},
				{From: 6, To: 5},
				{From: 13, To: 10},
				{From: 24, To: 23},
				{From: 13, To: 11},
			},
			wantErr: "at most 4 plays",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.wantErr == "" {
				if !reachesLegal(tt.board, tt.plays) {
					t.Fatalf("fixture plays are not a legal result: %+v legal %+v", tt.plays, tt.board.LegalMoves())
				}
			} else if reachesLegal(tt.board, tt.plays) {
				t.Fatalf("fixture plays should be illegal: %+v", tt.plays)
			}
			if tt.name == "partial move" && maxPlayCount(tt.board) <= len(tt.plays) {
				t.Fatalf("partial fixture uses %d plays, legal turns use at most %d", len(tt.plays), maxPlayCount(tt.board))
			}
			if tt.name == "smaller die when the larger is playable" {
				moves := tt.board.LegalMoves()
				only := []bg.Play{{From: 13, To: 7}}
				if len(moves) != 1 || !reflect.DeepEqual(moves[0].Plays, only) {
					t.Fatalf("legal moves %+v, want only 13/7", moves)
				}
			}

			rec := postJSON(t, h, "/api/v1/apply", applyRequest{
				Position: positionFromBoard(tt.board),
				Plays:    tt.plays,
			})
			if tt.wantErr != "" {
				assertApplyErr(t, rec, tt.wantErr)
				return
			}
			got := decodeApply(t, rec)
			assertApply(t, got, passTurn(*tt.want))
			if tt.name == "hit sends checker to the bar" && got.Position.BarWhite != int(tt.board.BarWhite)+1 {
				t.Fatalf("barWhite %d, want %d", got.Position.BarWhite, int(tt.board.BarWhite)+1)
			}
			if tt.name == "bear-off increments off count" && got.Position.OffWhite <= int(tt.board.OffWhite) {
				t.Fatalf("offWhite %d, want it above %d", got.Position.OffWhite, tt.board.OffWhite)
			}
			if tt.name == "final bear-off sets gameOver and winner" {
				if !got.GameOver || got.Winner == nil || *got.Winner != bg.White.String() {
					t.Fatalf("gameOver %v winner %v", got.GameOver, got.Winner)
				}
				if got.Position.Turn != bg.Black.String() {
					t.Fatalf("turn %s after the bear-off", got.Position.Turn)
				}
			}
			if tt.reorder != nil {
				if !reachesLegal(tt.board, tt.reorder) {
					t.Fatalf("reordered plays are not a legal result: %+v", tt.reorder)
				}
				rec2 := postJSON(t, h, "/api/v1/apply", applyRequest{
					Position: positionFromBoard(tt.board),
					Plays:    tt.reorder,
				})
				got2 := decodeApply(t, rec2)
				if !reflect.DeepEqual(got, got2) {
					t.Fatalf("order changed the result\n first %+v\nsecond %+v", got, got2)
				}
			}
		})
	}

	if store.SessionCount() != 0 {
		t.Fatalf("sessions %d, want 0", store.SessionCount())
	}
}

func TestApplyPreservesMatch(t *testing.T) {
	h := New(game.NewStore(nil)).Handler()
	opening := bg.NewStartingBoard()
	opening.Turn = bg.White
	opening.SetDice(3, 1)
	opening.MatchLength = 7
	opening.ScoreWhite = 6
	opening.ScoreBlack = 3

	rec := postJSON(t, h, "/api/v1/apply", applyRequest{
		Position: positionFromBoard(opening),
		Plays:    []bg.Play{{From: 8, To: 5}, {From: 6, To: 5}},
	})
	got := decodeApply(t, rec)
	if got.Position.MatchLength != 7 || got.Position.ScoreWhite != 6 ||
		got.Position.ScoreBlack != 3 || got.Position.Crawford {
		t.Fatalf("position match %+v", got.Position)
	}
	parsed, err := bg.ParseXGID(got.XGID)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.MatchLength != 7 || parsed.ScoreWhite != 6 || parsed.ScoreBlack != 3 || parsed.Crawford {
		t.Fatalf("xgid match len %d score %d-%d crawford %v",
			parsed.MatchLength, parsed.ScoreWhite, parsed.ScoreBlack, parsed.Crawford)
	}
}

func passTurn(b bg.Board) bg.Board {
	b.Turn = b.Turn.Opp()
	b.Dice = [2]int8{}
	b.Remaining = nil
	return b
}

func assertApplyErr(t *testing.T, rec *httptest.ResponseRecorder, want string) {
	t.Helper()
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status %d, want 400, body %s", rec.Code, rec.Body.Bytes())
	}
	var got struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("body %s: %v", rec.Body.Bytes(), err)
	}
	if got.Error != want {
		t.Fatalf("error %q, want %q", got.Error, want)
	}
}

func decodeApply(t *testing.T, rec *httptest.ResponseRecorder) applyResponse {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, want 200, body %s", rec.Code, rec.Body.Bytes())
	}
	var got applyResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("body %s: %v", rec.Body.Bytes(), err)
	}
	return got
}

func assertApply(t *testing.T, got applyResponse, want bg.Board) {
	t.Helper()
	wantResp := applyResponseFrom(want)
	if got.XGID != wantResp.XGID {
		t.Fatalf("xgid\n got %s\nwant %s", got.XGID, wantResp.XGID)
	}
	if got.PipWhite != wantResp.PipWhite || got.PipBlack != wantResp.PipBlack {
		t.Fatalf("pips got %d/%d want %d/%d", got.PipWhite, got.PipBlack, wantResp.PipWhite, wantResp.PipBlack)
	}
	if got.GameOver != wantResp.GameOver || !sameWinner(got.Winner, wantResp.Winner) {
		t.Fatalf("gameOver/winner got %v/%s want %v/%s", got.GameOver, winnerString(got.Winner), wantResp.GameOver, winnerString(wantResp.Winner))
	}
	if !reflect.DeepEqual(got.Position, wantResp.Position) {
		t.Fatalf("position\n got %+v\nwant %+v", got.Position, wantResp.Position)
	}
}

func sameWinner(a, b *string) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func winnerString(s *string) string {
	if s == nil {
		return "<nil>"
	}
	return *s
}

func reachesLegal(b bg.Board, plays []bg.Play) bool {
	if !playsOnBoard(plays) {
		return false
	}
	got := b.Clone()
	got.ApplyMoveForced(bg.Move{Plays: plays})
	for _, lm := range b.LegalMoves() {
		next := b.Clone()
		next.ApplyMoveForced(lm)
		if sameCheckers(got, next) {
			return true
		}
	}
	return false
}

func maxPlayCount(b bg.Board) int {
	n := 0
	for _, m := range b.LegalMoves() {
		if len(m.Plays) > n {
			n = len(m.Plays)
		}
	}
	return n
}
