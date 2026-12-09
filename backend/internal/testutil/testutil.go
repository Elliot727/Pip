// Package testutil holds shared helpers for backend tests.
//
// Import only from external test packages (package foo_test) or from
// packages that db, game, api, and bg do not import. This package
// imports those four, so an internal test in package api, db, game, or
// bg would create an import cycle.
//
// Helpers:
//
//	OpenDB — temp SQLite file under t.TempDir, closed with t.Cleanup.
//	NewServer — api.Server wired to a Store and OpenDB.
//	Do — JSON HTTP request against a Server; returns the recorder.
//	MustBoard — parse an XGID or fail the test.
//	StartBoard — the opening position (turn and dice unset).
//	WithDice — a copy of a board with those dice set.
//	FixedClock — a Clock that always returns the same time.
package testutil

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/Elliot727/pip-backend/internal/api"
	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/game"
)

// Clock is a time source. Production code is not wired to it.
type Clock func() time.Time

// OpenDB opens a temp SQLite database and closes it with t.Cleanup.
func OpenDB(t *testing.T) *db.DB {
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
	return database
}

// NewServer returns an API server, store, and database sharing one OpenDB.
func NewServer(t *testing.T) (*api.Server, *game.Store, *db.DB) {
	t.Helper()
	database := OpenDB(t)
	store := game.NewStore(database)
	return api.New(store), store, database
}

// Do sends method path with an optional JSON body and returns the recorder.
func Do(t *testing.T, srv *api.Server, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	return rec
}

// MustBoard parses xgid or fails the test.
func MustBoard(t *testing.T, xgid string) bg.Board {
	t.Helper()
	b, err := bg.ParseXGID(xgid)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// StartBoard returns the standard opening position.
func StartBoard() bg.Board {
	return bg.NewStartingBoard()
}

// WithDice returns a copy of b with dice d1 and d2.
func WithDice(b bg.Board, d1, d2 int) bg.Board {
	b.SetDice(int8(d1), int8(d2))
	return b
}

// FixedClock returns a Clock that always reports now.
func FixedClock(now time.Time) Clock {
	return func() time.Time { return now }
}
