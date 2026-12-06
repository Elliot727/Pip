package rating

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
)

func TestIdlePeriodsSkipRecent(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	if n := idlePeriods(now.Unix(), now); n != 0 {
		t.Fatalf("same instant: %d", n)
	}
	if n := idlePeriods(now.Add(-InactivityPeriod+time.Second).Unix(), now); n != 0 {
		t.Fatalf("still inside the period: %d", n)
	}
	if n := idlePeriods(now.Add(-InactivityPeriod).Unix(), now); n != 1 {
		t.Fatalf("exactly one period: %d", n)
	}
	if n := idlePeriods(now.Add(-3*InactivityPeriod-time.Hour).Unix(), now); n != 3 {
		t.Fatalf("three periods: %d", n)
	}
	if n := idlePeriods(now.Add(-time.Duration(maxIdlePeriods+50)*InactivityPeriod).Unix(), now); n != maxIdlePeriods {
		t.Fatalf("cap: %d", n)
	}
}

func TestApplyInactivitySkipsRecentRows(t *testing.T) {
	database, err := db.Open(filepath.Join(t.TempDir(), "pip.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })

	now := time.Now()
	n, err := ApplyInactivity(database, now)
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("fresh seed rows are recent, aged %d", n)
	}

	idleID := BotID(bg.DiffPly3Rollout)
	before, err := database.GetRating(idleID)
	if err != nil {
		t.Fatal(err)
	}
	humanBefore, err := database.GetRating(HumanID)
	if err != nil {
		t.Fatal(err)
	}
	if err := database.SetRatingUpdatedAt(idleID, now.Add(-8*24*time.Hour).Unix()); err != nil {
		t.Fatal(err)
	}

	n, err = ApplyInactivity(database, now)
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("aged %d, want only the idle rollout bot", n)
	}
	after, err := database.GetRating(idleID)
	if err != nil {
		t.Fatal(err)
	}
	if after.Rating != before.Rating {
		t.Fatalf("rating moved: %.1f → %.1f", before.Rating, after.Rating)
	}
	if after.RD <= before.RD {
		t.Fatalf("idle RD did not increase: %.1f → %.1f", before.RD, after.RD)
	}
	humanAfter, err := database.GetRating(HumanID)
	if err != nil {
		t.Fatal(err)
	}
	if humanAfter.RD != humanBefore.RD || humanAfter.UpdatedAt != humanBefore.UpdatedAt {
		t.Fatalf("recent human changed: %+v → %+v", humanBefore, humanAfter)
	}

	n, err = ApplyInactivity(database, now)
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("second pass should skip the just-aged row, aged %d", n)
	}
}

func TestApplyInactivityAgesHumanAndBots(t *testing.T) {
	database, err := db.Open(filepath.Join(t.TempDir(), "pip.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })

	now := time.Now()
	old := now.Add(-2 * InactivityPeriod).Unix()
	if err := database.SetRatingUpdatedAt(HumanID, old); err != nil {
		t.Fatal(err)
	}
	if err := database.SetRatingUpdatedAt(BotID(bg.DiffRollout), old); err != nil {
		t.Fatal(err)
	}

	n, err := ApplyInactivity(database, now)
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("aged %d, want human and one bot", n)
	}
}
