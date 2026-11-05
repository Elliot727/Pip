package game

import (
	"bytes"
	"database/sql"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/rating"
)

func TestAppendRatingHistoryErrorLogged(t *testing.T) {
	tests := []struct {
		name string
		fail bool
	}{
		{name: "success is quiet", fail: false},
		{name: "store error is logged", fail: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "pip.db")
			database, err := db.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := database.Close(); err != nil {
					t.Errorf("close db: %v", err)
				}
			})

			const gameID = "g1"
			if tc.fail {
				sqlDB, err := sql.Open("sqlite", path)
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = sqlDB.Close() })
				_, err = sqlDB.Exec(`INSERT INTO rating_history (game_id, played_at, bot, result, rating, rd) VALUES (?, 1, 'basic', 'win', 1, 1)`, gameID)
				if err != nil {
					t.Fatal(err)
				}
			}

			before, err := database.GetRating(rating.HumanID)
			if err != nil {
				t.Fatal(err)
			}
			var buf bytes.Buffer
			log.SetOutput(&buf)
			t.Cleanup(func() { log.SetOutput(os.Stderr) })

			sess := &Session{ID: gameID, Winner: bg.Black.String(), Result: "resigned", Diff: bg.DiffBasic0}
			NewStore(database).recordHumanResult(sess)

			after, err := database.GetRating(rating.HumanID)
			if err != nil {
				t.Fatal(err)
			}
			if after.Games != before.Games+1 || !strings.Contains(sess.Message, "Rating") {
				t.Fatalf("rating update games %d→%d message %q", before.Games, after.Games, sess.Message)
			}

			logged := buf.String()
			want := "append rating history: game " + gameID + " player " + rating.HumanID + ":"
			if tc.fail != strings.Contains(logged, want) {
				t.Fatalf("log %q", logged)
			}
		})
	}
}
