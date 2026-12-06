package game

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
)

func openStore(t *testing.T) *Store {
	t.Helper()
	database, err := db.Open(filepath.Join(t.TempDir(), "pip.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Errorf("close db: %v", err)
		}
	})
	return NewStore(database)
}

func startQuiet(t *testing.T, store *Store) *Session {
	t.Helper()
	board := bg.NewStartingBoard()
	board.Turn = bg.White
	board.SetDice(3, 1)
	sess, err := store.LoadXGID(bg.EncodeXGID(&board), bg.DiffRandom, bg.White, bg.StyleStandard)
	if err != nil {
		t.Fatal(err)
	}
	if sess.GameOver {
		t.Fatal("quiet position finished during load")
	}
	return sess
}

func TestFinishDropsSession(t *testing.T) {
	store := openStore(t)
	sess := startQuiet(t, store)
	id := sess.ID
	if store.SessionCount() != 1 {
		t.Fatalf("sessions %d, want 1", store.SessionCount())
	}
	if _, err := store.Resign(id, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Get(id); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("Get after finish: %v", err)
	}
	if store.SessionCount() != 0 {
		t.Fatalf("sessions %d, want 0", store.SessionCount())
	}
	detail, err := store.GetHistory(id)
	if err != nil {
		t.Fatal(err)
	}
	if detail == nil || detail.Status != "finished" {
		t.Fatalf("history %+v", detail)
	}
}

func TestFinishDropsSessionWithoutDB(t *testing.T) {
	store := NewStore(nil)
	sess := startQuiet(t, store)
	if _, err := store.Resign(sess.ID, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Get(sess.ID); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("Get after finish: %v", err)
	}
}

func TestSweepAbandonedSession(t *testing.T) {
	store := openStore(t)
	old := startQuiet(t, store)
	live := startQuiet(t, store)
	if store.SessionCount() != 2 {
		t.Fatalf("sessions %d, want 2", store.SessionCount())
	}
	if _, err := store.Get(old.ID); err != nil {
		t.Fatalf("abandoned still live before sweep: %v", err)
	}

	store.mu.Lock()
	store.byID[old.ID].used = time.Now().Add(-sessionTTL - time.Minute)
	store.mu.Unlock()
	store.Sweep()

	if _, err := store.Get(old.ID); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("Get after sweep: %v", err)
	}
	if _, err := store.Get(live.ID); err != nil {
		t.Fatalf("live session swept: %v", err)
	}
	if store.SessionCount() != 1 {
		t.Fatalf("sessions %d, want 1", store.SessionCount())
	}
	abandoned, err := store.GetHistory(old.ID)
	if err != nil {
		t.Fatal(err)
	}
	if abandoned == nil || abandoned.Status != "abandoned" {
		t.Fatalf("abandoned history %+v", abandoned)
	}
	playing, err := store.GetHistory(live.ID)
	if err != nil {
		t.Fatal(err)
	}
	if playing == nil || playing.Status != "playing" {
		t.Fatalf("live history %+v", playing)
	}
}
