package api

import (
	"bytes"
	"context"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/game"
	"github.com/Elliot727/pip-backend/internal/rating"
)

func TestQuizAnswer(t *testing.T) {
	h := New(nil).Handler()
	xgid := quizOpeningXGID()
	dice := [2]int{3, 1}
	best := []bg.Play{{From: 8, To: 5}, {From: 6, To: 5}}
	worse := []bg.Play{{From: 13, To: 10}, {From: 24, To: 23}}

	cases := []struct {
		name    string
		body    any
		raw     string
		status  int
		wantErr string
		check   func(*testing.T, quizAnswerResponse)
	}{
		{
			name:   "best move is rank 1",
			body:   quizBody(xgid, dice, best),
			status: http.StatusOK,
			check: func(t *testing.T, got quizAnswerResponse) {
				if got.Rank != 1 || got.Loss != 0 {
					t.Fatalf("rank %d loss %v, want 1 and 0", got.Rank, got.Loss)
				}
				if got.Grade != bg.GradeLabel(got.Loss) || got.Grade != "top" {
					t.Fatalf("grade %q, want %q", got.Grade, bg.GradeLabel(got.Loss))
				}
				if got.Best != "8/5 6/5" {
					t.Fatalf("best %q, want 8/5 6/5", got.Best)
				}
			},
		},
		{
			name:   "worse move ranks below best",
			body:   quizBody(xgid, dice, worse),
			status: http.StatusOK,
			check: func(t *testing.T, got quizAnswerResponse) {
				want := quizRanking(t, worse)
				if got.Rank != want.Rank || got.Loss != want.Loss || got.Grade != want.Grade || got.Best != want.Best {
					t.Fatalf("got %+v, want %+v", got, want)
				}
				if got.Rank <= 1 || got.Loss <= 0 {
					t.Fatalf("rank %d loss %v, want a worse move", got.Rank, got.Loss)
				}
				if got.Grade != bg.GradeLabel(got.Loss) {
					t.Fatalf("grade %q, want %q", got.Grade, bg.GradeLabel(got.Loss))
				}
				if got.Best != "8/5 6/5" {
					t.Fatalf("best %q, want 8/5 6/5", got.Best)
				}
			},
		},
		{
			name:    "illegal move",
			body:    quizBody(xgid, dice, []bg.Play{{From: 13, To: 10}, {From: 13, To: 11}}),
			status:  http.StatusBadRequest,
			wantErr: "illegal move",
		},
		{
			name:    "partial move",
			body:    quizBody(xgid, dice, []bg.Play{{From: 8, To: 5}}),
			status:  http.StatusBadRequest,
			wantErr: "illegal move",
		},
		{
			name: "more than 4 plays",
			body: quizBody(xgid, dice, []bg.Play{
				{From: 8, To: 5},
				{From: 6, To: 5},
				{From: 13, To: 10},
				{From: 24, To: 23},
				{From: 13, To: 11},
			}),
			status:  http.StatusBadRequest,
			wantErr: "at most 4 plays",
		},
		{
			name:    "bad xgid",
			body:    quizBody("not-an-xgid", dice, best),
			status:  http.StatusBadRequest,
			wantErr: "invalid XGID",
		},
		{
			name:    "bad dice",
			body:    quizBody(xgid, [2]int{7, 1}, best),
			status:  http.StatusBadRequest,
			wantErr: "dice must be 1–6",
		},
		{
			name:    "missing dice",
			body:    map[string]any{"xgid": xgid, "plays": best},
			status:  http.StatusBadRequest,
			wantErr: "dice must be 1–6",
		},
		{
			name:    "invalid json",
			raw:     "{",
			status:  http.StatusBadRequest,
			wantErr: "invalid json",
		},
		{
			name:    "malformed dice",
			body:    map[string]any{"xgid": xgid, "dice": "31", "plays": best},
			status:  http.StatusBadRequest,
			wantErr: "invalid json",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var raw []byte
			if tc.raw != "" {
				raw = []byte(tc.raw)
			} else {
				raw = mustJSON(t, tc.body)
			}
			rec := postQuiz(t, h, raw)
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
			var got quizAnswerResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("body %s: %v", rec.Body.Bytes(), err)
			}
			if tc.check != nil {
				tc.check(t, got)
			}
		})
	}
}

func quizOpeningXGID() string {
	b := bg.NewStartingBoard()
	b.Turn = bg.White
	return bg.EncodeXGID(&b)
}

func quizBody(xgid string, dice [2]int, plays []bg.Play) map[string]any {
	return map[string]any{
		"xgid":  xgid,
		"dice":  []int{dice[0], dice[1]},
		"plays": plays,
	}
}

func quizRanking(t *testing.T, plays []bg.Play) quizAnswerResponse {
	t.Helper()
	b := bg.NewStartingBoard()
	b.Turn = bg.White
	b.SetDice(3, 1)
	ranked, err := assembleAnalysis(context.Background(), b, &bg.Move{Plays: plays}, 0, "")
	if err != nil {
		t.Fatal(err)
	}
	if ranked.PlayedIndex == nil || len(ranked.Candidates) == 0 {
		t.Fatal("played move missing from ranking")
	}
	played := ranked.Candidates[*ranked.PlayedIndex]
	return quizAnswerResponse{
		Rank:  *ranked.PlayedIndex + 1,
		Loss:  played.Loss,
		Grade: played.Grade,
		Best:  ranked.Candidates[0].Notation,
	}
}

func postQuiz(t *testing.T, h http.Handler, raw []byte) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/quiz/answer", bytes.NewReader(raw))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestQuizAnswerRepeatUnrated(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pip.db")
	database, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	xgid := quizOpeningXGID()
	dice := [2]int{3, 1}
	best := []bg.Play{{From: 8, To: 5}, {From: 6, To: 5}}
	worse := []bg.Play{{From: 13, To: 10}, {From: 24, To: 23}}
	if err := database.AddQuizPosition(xgid, dice); err != nil {
		t.Fatal(err)
	}
	h := New(game.NewStore(database)).Handler()
	before, err := database.QuizRating(rating.HumanID)
	if err != nil {
		t.Fatal(err)
	}

	first := postQuiz(t, h, mustJSON(t, quizBody(xgid, dice, best)))
	if first.Code != http.StatusOK {
		t.Fatalf("first %d %s", first.Code, first.Body.Bytes())
	}
	var graded quizAnswerResponse
	if err := json.Unmarshal(first.Body.Bytes(), &graded); err != nil {
		t.Fatal(err)
	}
	if graded.Rated == nil || !*graded.Rated || graded.Rating == nil || graded.RatingChange == nil || *graded.RatingChange == 0 || *graded.Rating == before {
		t.Fatalf("first %+v, before %v", graded, before)
	}
	if n := countAttempts(t, database); n != 1 {
		t.Fatalf("attempts %d, want 1", n)
	}

	second := postQuiz(t, h, mustJSON(t, quizBody(xgid, dice, best)))
	if second.Code != http.StatusOK {
		t.Fatalf("second %d %s", second.Code, second.Body.Bytes())
	}
	var again quizAnswerResponse
	if err := json.Unmarshal(second.Body.Bytes(), &again); err != nil {
		t.Fatal(err)
	}
	if again.Rated == nil || *again.Rated || again.RatingChange == nil || *again.RatingChange != 0 || again.Rating == nil || math.Abs(*again.Rating-*graded.Rating) > 1e-9 {
		t.Fatalf("repeat %+v, first rating %v", again, *graded.Rating)
	}
	if n := countAttempts(t, database); n != 1 {
		t.Fatalf("repeat attempts %d, want 1", n)
	}

	third := postQuiz(t, h, mustJSON(t, quizBody(xgid, dice, worse)))
	if third.Code != http.StatusOK {
		t.Fatalf("worse %d %s", third.Code, third.Body.Bytes())
	}
	var otherMove quizAnswerResponse
	if err := json.Unmarshal(third.Body.Bytes(), &otherMove); err != nil {
		t.Fatal(err)
	}
	if otherMove.Rated == nil || *otherMove.Rated || otherMove.RatingChange == nil || *otherMove.RatingChange != 0 {
		t.Fatalf("other move %+v", otherMove)
	}
	if n := countAttempts(t, database); n != 1 {
		t.Fatalf("other-move attempts %d, want 1", n)
	}
	stored, err := database.QuizRating(rating.HumanID)
	if err != nil || math.Abs(stored-*graded.Rating) > 1e-9 {
		t.Fatalf("stored %v want %v err %v", stored, *graded.Rating, err)
	}
}
