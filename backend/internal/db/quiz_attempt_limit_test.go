package db

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"
)

func TestListQuizAttemptsLimit(t *testing.T) {
	d, err := Open(filepath.Join(t.TempDir(), "pip.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })

	const n = 5000
	insertQuizAttempts(t, d, "human", n)

	total, err := d.CountQuizAttempts("human")
	if err != nil {
		t.Fatal(err)
	}
	if total != n {
		t.Fatalf("total %d, want %d", total, n)
	}

	start := time.Now()
	got, err := d.ListQuizAttemptsLimit("human", 100)
	elapsed := time.Since(start)
	if err != nil {
		t.Fatal(err)
	}
	if elapsed > 50*time.Millisecond {
		t.Fatalf("ListQuizAttemptsLimit took %s, want under 50ms", elapsed)
	}
	if len(got) != 100 {
		t.Fatalf("rows %d, want 100", len(got))
	}
	if got[0].Move != "m4901" || got[99].Move != "m5000" {
		t.Fatalf("want latest 100 oldest-first, got %s … %s", got[0].Move, got[99].Move)
	}
	for i := 1; i < len(got); i++ {
		if got[i].ID <= got[i-1].ID {
			t.Fatalf("not ascending at %d: %d then %d", i, got[i-1].ID, got[i].ID)
		}
	}

	one, err := d.ListQuizAttemptsLimit("human", 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(one) != 1 || one[0].Move != "m5000" {
		t.Fatalf("limit 1 got %+v", one)
	}

	none, err := d.ListQuizAttemptsLimit("human", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(none) != 0 {
		t.Fatalf("limit 0 got %d rows", len(none))
	}

	other, err := d.CountQuizAttempts("nobody")
	if err != nil {
		t.Fatal(err)
	}
	if other != 0 {
		t.Fatalf("other player total %d", other)
	}
}

func insertQuizAttempts(t *testing.T, d *DB, playerID string, n int) {
	t.Helper()
	tx, err := d.sql.Begin()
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
