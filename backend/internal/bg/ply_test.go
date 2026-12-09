package bg

import (
	"testing"
	"time"
)

func opening31() Board {
	b := NewStartingBoard()
	b.Turn = White
	b.SetDice(3, 1)
	return b
}

func TestPly3And4ChooseLegal(t *testing.T) {
	SetCalibrateMode(true)
	defer SetCalibrateMode(false)

	b := opening31()
	keys := map[string]bool{moveKey(nil): true}
	for _, m := range b.LegalMoves() {
		keys[moveKey(m.Plays)] = true
	}
	diffs := []Difficulty{DiffPly3Narrow, DiffPly3Full, DiffPly4Narrow}
	if testing.Short() {
		// One deep-rung legal check. FastEnough tests still Choose ply3-narrow
		// and ply4-narrow once each.
		diffs = []Difficulty{DiffPly3Full}
	}
	for _, d := range diffs {
		m := Bot{Diff: d}.Choose(b)
		if !keys[moveKey(m.Plays)] {
			t.Errorf("%s chose illegal %v", d.Label(), m.Plays)
		}
	}
}

func TestPly3CalibFastEnough(t *testing.T) {
	SetCalibrateMode(true)
	defer SetCalibrateMode(false)

	b := opening31()
	t0 := time.Now()
	_ = Bot{Diff: DiffPly3Narrow}.Choose(b)
	el := time.Since(t0)
	t.Logf("ply3-narrow calib Choose: %s", el.Round(time.Millisecond))
	if el > 8*time.Second {
		t.Fatalf("3-ply narrow calib too slow: %v", el)
	}
}

func TestPly4CalibFastEnough(t *testing.T) {
	SetCalibrateMode(true)
	defer SetCalibrateMode(false)

	b := opening31()
	t0 := time.Now()
	_ = Bot{Diff: DiffPly4Narrow}.Choose(b)
	el := time.Since(t0)
	t.Logf("ply4-narrow calib Choose: %s", el.Round(time.Millisecond))
	if el > 10*time.Second {
		t.Fatalf("4-ply narrow calib too slow: %v", el)
	}
}
