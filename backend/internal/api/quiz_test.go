package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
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
