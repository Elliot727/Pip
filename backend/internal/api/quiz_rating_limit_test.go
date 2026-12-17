package api

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/game"
	"github.com/Elliot727/pip-backend/internal/rating"
	_ "modernc.org/sqlite"
)

func TestQuizRatingLimit(t *testing.T) {
	t.Run("invalid", func(t *testing.T) {
		h := New(nil).Handler()
		for _, q := range []string{"limit=0", "limit=abc", "limit=1001", "limit=-1"} {
			rec := doJSON(t, h, http.MethodGet, "/api/v1/quiz/rating?"+q, nil)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("%s status %d %s", q, rec.Code, rec.Body.Bytes())
			}
			if !strings.Contains(rec.Body.String(), "invalid limit") {
				t.Fatalf("%s body %s", q, rec.Body.String())
			}
		}
	})

	t.Run("limit 1 is latest", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "pip.db")
		database, err := db.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = database.Close() })
		recordQuizMoves(t, database, "8/5 6/5", "13/10 24/23")

		rec := doJSON(t, New(game.NewStore(database)).Handler(), http.MethodGet, "/api/v1/quiz/rating?limit=1", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("status %d %s", rec.Code, rec.Body.Bytes())
		}
		var got quizRatingResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if got.Total != 2 || len(got.Attempts) != 1 || got.Attempts[0].Move != "13/10 24/23" {
			t.Fatalf("got %+v", got)
		}
	})

	t.Run("5000 default is latest 100", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "pip.db")
		database, err := db.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := database.Close(); err != nil {
			t.Fatal(err)
		}
		bulkQuizAttempts(t, path, rating.HumanID, 5000)

		database, err = db.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = database.Close() })

		rec := doJSON(t, New(game.NewStore(database)).Handler(), http.MethodGet, "/api/v1/quiz/rating", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("status %d %s", rec.Code, rec.Body.Bytes())
		}
		var got quizRatingResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if got.Total != 5000 || len(got.Attempts) != 100 {
			t.Fatalf("total %d attempts %d", got.Total, len(got.Attempts))
		}
		if got.Attempts[0].Move != "m4901" || got.Attempts[99].Move != "m5000" {
			t.Fatalf("order %s … %s", got.Attempts[0].Move, got.Attempts[99].Move)
		}
		for i := 1; i < len(got.Attempts); i++ {
			if got.Attempts[i].ID <= got.Attempts[i-1].ID {
				t.Fatalf("not ascending at %d", i)
			}
		}
	})
}

func recordQuizMoves(t *testing.T, database *db.DB, moves ...string) {
	t.Helper()
	for i, move := range moves {
		b := bg.NewStartingBoard()
		b.Turn = bg.White
		b.ScoreWhite = i
		_, _, _, rated, err := database.RecordQuizAnswer(db.QuizAnswer{
			PlayerID:   rating.HumanID,
			XGID:       bg.EncodeXGID(&b),
			Dice:       "3,1",
			Move:       move,
			Loss:       0,
			Difficulty: rating.DefaultQuizRating,
			Choices:    2,
		}, func(before float64) (float64, float64, error) {
			return rating.UpdateQuizRating(before, rating.DefaultQuizRating, 0, 2)
		})
		if err != nil || !rated {
			t.Fatalf("record %s rated=%v err %v", move, rated, err)
		}
	}
}

func bulkQuizAttempts(t *testing.T, path, playerID string, n int) {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	tx, err := sqlDB.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	stmt, err := tx.Prepare(`
INSERT INTO quiz_attempt (player_id, played_at, xgid, dice, move, equity_loss, rating_before, rating_after)
VALUES (?, ?, ?, ?, ?, 0, ?, ?)`)
	if err != nil {
		t.Fatal(err)
	}
	defer stmt.Close()
	for i := 1; i <= n; i++ {
		_, err = stmt.Exec(playerID, int64(i), "XGID=limit-test", "3,1", fmt.Sprintf("m%d", i), float64(i), float64(i+1))
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
}
