package game

import (
	"bytes"
	"database/sql"
	"errors"
	"log"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/rating"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func TestPersistGameErrorLogged(t *testing.T) {
	tests := []struct {
		name string
		fail bool
	}{
		{name: "success is quiet", fail: false},
		{name: "store error is logged", fail: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			database := db.OpenTest(t)
			var err error
			t.Cleanup(func() {
				if err := database.Close(); err != nil && !tc.fail {
					t.Errorf("close db: %v", err)
				}
			})

			const gameID = "g1"
			store := NewStore(database)
			if tc.fail {
				if err := database.Close(); err != nil {
					t.Fatal(err)
				}
			}

			var buf bytes.Buffer
			log.SetOutput(&buf)
			t.Cleanup(func() { log.SetOutput(os.Stderr) })

			sess := &Session{
				ID:      gameID,
				Created: time.Now(),
				Board:   bg.NewStartingBoard(),
			}
			err = store.persist(sess, "playing")
			logged := buf.String()
			want := "persist game: game " + gameID + ":"
			if tc.fail {
				if err == nil || !errors.Is(err, ErrPersist) {
					t.Fatalf("err %v", err)
				}
				if !strings.Contains(logged, want) {
					t.Fatalf("log %q", logged)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(logged, want) {
				t.Fatalf("log %q", logged)
			}
		})
	}
}

func TestAbandonPlayingErrorLogged(t *testing.T) {
	database := db.OpenTest(t)
	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Errorf("close db: %v", err)
		}
	})

	store := NewStore(database)
	first := &Session{ID: "g1", Created: time.Now(), Board: bg.NewStartingBoard()}
	if err := store.persist(first, "playing"); err != nil {
		t.Fatal(err)
	}

	sqlDB, err := sql.Open("pgx", database.URL())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if _, err = sqlDB.Exec(`
CREATE FUNCTION fail_abandon() RETURNS trigger AS $$
BEGIN
  RAISE EXCEPTION 'abandon blocked';
END;
$$ LANGUAGE plpgsql;
CREATE TRIGGER fail_abandon BEFORE UPDATE ON game
FOR EACH ROW EXECUTE FUNCTION fail_abandon()`); err != nil {
		t.Fatal(err)
	}
	if err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	second := &Session{ID: "g2", Created: time.Now(), Board: bg.NewStartingBoard()}
	if err := store.persist(second, "playing"); err != nil {
		t.Fatalf("upsert should succeed: %v", err)
	}
	want := "abandon playing: game g2:"
	if !strings.Contains(buf.String(), want) {
		t.Fatalf("log %q", buf.String())
	}
}

func TestApplyMatchErrorLogged(t *testing.T) {
	tests := []struct {
		name string
		fail bool
	}{
		{name: "success is quiet", fail: false},
		{name: "store error is logged", fail: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			database := db.OpenTest(t)
			var err error
			t.Cleanup(func() {
				if err := database.Close(); err != nil && !tc.fail {
					t.Errorf("close db: %v", err)
				}
			})

			const gameID = "g1"
			before, err := database.GetRating(rating.HumanID)
			if err != nil {
				t.Fatal(err)
			}
			if tc.fail {
				if err := database.Close(); err != nil {
					t.Fatal(err)
				}
			}

			var buf bytes.Buffer
			log.SetOutput(&buf)
			t.Cleanup(func() { log.SetOutput(os.Stderr) })

			sess := &Session{ID: gameID, Winner: bg.Black.String(), Result: "resigned", Diff: bg.DiffBasic0}
			NewStore(database).recordHumanResult(sess)

			logged := buf.String()
			want := "apply match: game " + gameID + " player " + rating.HumanID + ":"
			if tc.fail {
				if !strings.Contains(logged, want) {
					t.Fatalf("log %q", logged)
				}
				return
			}
			after, err := database.GetRating(rating.HumanID)
			if err != nil {
				t.Fatal(err)
			}
			if after.Games != before.Games+1 || !strings.Contains(sess.Message, "Rating") {
				t.Fatalf("rating update games %d→%d message %q", before.Games, after.Games, sess.Message)
			}
			if strings.Contains(logged, want) {
				t.Fatalf("log %q", logged)
			}
		})
	}
}

func TestStartPersistErrorDropsSession(t *testing.T) {
	database := db.OpenTest(t)
	if err := database.Close(); err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	store := NewStore(database)
	_, err := store.Start(bg.DiffBasic0, nil, 0, bg.White, bg.StyleStandard)
	if !errors.Is(err, ErrPersist) {
		t.Fatalf("err %v", err)
	}
	if store.SessionCount() != 0 {
		t.Fatalf("leaked %d sessions", store.SessionCount())
	}
	if !strings.Contains(buf.String(), "persist game: game ") {
		t.Fatalf("log %q", buf.String())
	}
}
