package api

import (
	"encoding/json"
	"math"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/game"
	"github.com/Elliot727/pip-backend/internal/rating"
)

func TestQuizAnswerPersistsOnlyBankPositions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pip.db")
	database, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	h := New(game.NewStore(database)).Handler()
	xgid := quizOpeningXGID()
	dice := [2]int{3, 1}
	plays := []bg.Play{{From: 8, To: 5}, {From: 6, To: 5}}

	before, err := database.QuizRating(rating.HumanID)
	if err != nil {
		t.Fatal(err)
	}
	outside := postQuiz(t, h, mustJSON(t, quizBody(xgid, dice, plays)))
	if outside.Code != http.StatusOK {
		t.Fatalf("status %d %s", outside.Code, outside.Body.Bytes())
	}
	var graded quizAnswerResponse
	if err := json.Unmarshal(outside.Body.Bytes(), &graded); err != nil {
		t.Fatal(err)
	}
	if graded.Rank != 1 || graded.Grade == "" || graded.Rating != nil || graded.RatingChange != nil {
		t.Fatalf("non-bank grade %+v", graded)
	}
	if strings.Contains(outside.Body.String(), `"rating"`) {
		t.Fatalf("non-bank body %s", outside.Body.String())
	}
	if n := countAttempts(t, database); n != 0 {
		t.Fatalf("attempts %d, want 0", n)
	}
	if got, err := database.QuizRating(rating.HumanID); err != nil || got != before {
		t.Fatalf("rating %v err %v, want %v", got, err, before)
	}

	if err := database.AddQuizPosition(xgid, dice); err != nil {
		t.Fatal(err)
	}
	nextRec := doJSON(t, h, http.MethodGet, "/api/v1/quiz/next?source=ranked", nil)
	if nextRec.Code != http.StatusOK {
		t.Fatalf("next %d %s", nextRec.Code, nextRec.Body.Bytes())
	}
	var next quizNextResponse
	if err := json.Unmarshal(nextRec.Body.Bytes(), &next); err != nil {
		t.Fatal(err)
	}
	if next.ID == 0 || next.XGID != xgid {
		t.Fatalf("next %+v", next)
	}

	// The id is the bank row. A different posted xgid must not replace it.
	banked := postQuiz(t, h, mustJSON(t, map[string]any{
		"id":    next.ID,
		"xgid":  "not-the-stored-row",
		"dice":  []int{1, 1},
		"plays": plays,
	}))
	if banked.Code != http.StatusOK {
		t.Fatalf("bank status %d %s", banked.Code, banked.Body.Bytes())
	}
	var rated quizAnswerResponse
	if err := json.Unmarshal(banked.Body.Bytes(), &rated); err != nil {
		t.Fatal(err)
	}
	if rated.Rank != 1 || rated.Rating == nil || rated.RatingChange == nil || *rated.RatingChange == 0 || *rated.Rating == before || rated.Rated == nil || !*rated.Rated {
		t.Fatalf("bank grade %+v, before %v", rated, before)
	}
	if n := countAttempts(t, database); n != 1 {
		t.Fatalf("attempts %d, want 1", n)
	}
	afterID, err := database.QuizRating(rating.HumanID)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(afterID-*rated.Rating) > 1e-9 {
		t.Fatalf("stored %v, response %v", afterID, *rated.Rating)
	}

	matched := postQuiz(t, h, mustJSON(t, quizBody(xgid, dice, plays)))
	if matched.Code != http.StatusOK {
		t.Fatalf("match status %d %s", matched.Code, matched.Body.Bytes())
	}
	var again quizAnswerResponse
	if err := json.Unmarshal(matched.Body.Bytes(), &again); err != nil {
		t.Fatal(err)
	}
	if again.Rating == nil || again.RatingChange == nil || *again.RatingChange != 0 || again.Rated == nil || *again.Rated {
		t.Fatalf("repeat xgid match %+v", again)
	}
	if math.Abs(*again.Rating-afterID) > 1e-9 {
		t.Fatalf("repeat rating %v, want unchanged %v", *again.Rating, afterID)
	}
	if n := countAttempts(t, database); n != 1 {
		t.Fatalf("attempts %d, want 1", n)
	}
	afterMatch, err := database.QuizRating(rating.HumanID)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(afterMatch-afterID) > 1e-9 {
		t.Fatalf("stored %v, want unchanged %v", afterMatch, afterID)
	}
}

func TestQuizRatingEndpoint(t *testing.T) {
	t.Run("nil store", func(t *testing.T) {
		rec := doJSON(t, New(nil).Handler(), http.MethodGet, "/api/v1/quiz/rating", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("status %d %s", rec.Code, rec.Body.Bytes())
		}
		var got quizRatingResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if got.Rating != rating.DefaultQuizRating || got.Total != 0 || len(got.Attempts) != 0 {
			t.Fatalf("got %+v", got)
		}
		if !strings.Contains(rec.Body.String(), `"attempts":[]`) || !strings.Contains(rec.Body.String(), `"total":0`) {
			t.Fatalf("body %s", rec.Body.String())
		}
	})

	t.Run("chronological", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "pip.db")
		database, err := db.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = database.Close() })
		record := func(score int, move string, loss float64) {
			t.Helper()
			b := bg.NewStartingBoard()
			b.Turn = bg.White
			b.ScoreWhite = score
			_, _, _, rated, err := database.RecordQuizAnswer(db.QuizAnswer{
				PlayerID:   rating.HumanID,
				XGID:       bg.EncodeXGID(&b),
				Dice:       "3,1",
				Move:       move,
				Loss:       loss,
				Difficulty: rating.DefaultQuizRating,
				Choices:    2,
			}, func(before float64) (float64, float64, error) {
				return rating.UpdateQuizRating(before, rating.DefaultQuizRating, loss, 2)
			})
			if err != nil || !rated {
				t.Fatalf("record %s rated=%v err %v", move, rated, err)
			}
		}
		record(0, "8/5 6/5", 0)
		record(1, "13/10 24/23", 0.05)

		rec := doJSON(t, New(game.NewStore(database)).Handler(), http.MethodGet, "/api/v1/quiz/rating", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("status %d %s", rec.Code, rec.Body.Bytes())
		}
		var got quizRatingResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		stored, err := database.QuizRating(rating.HumanID)
		if err != nil {
			t.Fatal(err)
		}
		if got.Total != 2 || len(got.Attempts) != 2 {
			t.Fatalf("total %d attempts %+v", got.Total, got.Attempts)
		}
		first, second := got.Attempts[0], got.Attempts[1]
		if first.ID >= second.ID || first.Move != "8/5 6/5" || second.Move != "13/10 24/23" {
			t.Fatalf("order %+v then %+v", first, second)
		}
		if first.RatingAfter != second.RatingBefore {
			t.Fatalf("rating chain %+v then %+v", first, second)
		}
		if math.Abs(got.Rating-stored) > 1e-9 || math.Abs(got.Rating-second.RatingAfter) > 1e-9 {
			t.Fatalf("rating %v, stored %v, last %v", got.Rating, stored, second.RatingAfter)
		}
	})
}
