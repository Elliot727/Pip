package testutil_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/testutil"
)

func TestOpenDB(t *testing.T) {
	database := testutil.OpenDB(t)
	got, err := database.RandomQuizPosition("", "")
	if err != nil {
		t.Fatal(err)
	}
	if got != nil {
		t.Fatalf("empty bank %+v", got)
	}
}

func TestNewServerAndDo(t *testing.T) {
	srv, store, database := testutil.NewServer(t)
	if srv == nil || store == nil || database == nil {
		t.Fatal("nil server, store, or db")
	}
	if srv.Store != store {
		t.Fatal("server store is not the returned store")
	}
	rec := testutil.Do(t, srv, http.MethodGet, "/health", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("health %d %s", rec.Code, rec.Body.String())
	}
	var health struct {
		Status string `json:"status"`
		DB     string `json:"db"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &health); err != nil {
		t.Fatal(err)
	}
	if health.Status != "ok" || health.DB != "ok" {
		t.Fatalf("health %+v", health)
	}
}

func TestMustBoardAndDice(t *testing.T) {
	start := testutil.StartBoard()
	want := bg.NewStartingBoard()
	if bg.EncodeXGID(&start) != bg.EncodeXGID(&want) {
		t.Fatalf("StartBoard %s, want %s", bg.EncodeXGID(&start), bg.EncodeXGID(&want))
	}
	withDice := testutil.WithDice(start, 3, 1)
	if withDice.Dice != [2]int8{3, 1} {
		t.Fatalf("dice %+v", withDice.Dice)
	}
	if start.Dice != [2]int8{} {
		t.Fatalf("StartBoard mutated %+v", start.Dice)
	}
	withDice.Turn = bg.White
	xgid := bg.EncodeXGID(&withDice)
	got := testutil.MustBoard(t, xgid)
	if bg.EncodeXGID(&got) != xgid {
		t.Fatalf("MustBoard %s, want %s", bg.EncodeXGID(&got), xgid)
	}
}

func TestFixedClock(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	clk := testutil.FixedClock(now)
	if !clk().Equal(now) || !clk().Equal(clk()) {
		t.Fatalf("clock %v, want %v", clk(), now)
	}
}
