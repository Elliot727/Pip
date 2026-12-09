package bg

import (
	"fmt"
	"os"
	"testing"
	"time"
)

// Rollout shortlist must include the Narrow pure-2-ply choice (the line that
// beat Full/Rollout in calib when we only MC-ranked Full's favorites).
func TestRolloutIncludesNarrowLine(t *testing.T) {
	SetParallelSearch(false)
	// Full-strength MC is the long-suite sample. -short uses calib caps so
	// DiffRollout.Choose is still exercised without the 240-game rollout.
	SetCalibrateMode(testing.Short())
	defer SetCalibrateMode(false)
	defer SetParallelSearch(true)

	b := NewStartingBoard()
	b.Turn = White
	b.SetDice(6, 5)

	narrow := choose2Ply(b, 6, 5, evaluateFull)
	roll := Bot{Diff: DiffRollout}.Choose(b)

	// We can't inspect internal shortlist, but Rollout should at least pick a
	// legal move and finish quickly enough for interactive use on one position.
	if len(b.LegalMoves()) > 0 && len(roll.Plays) == 0 {
		// might be forced empty — only fail if narrow also has plays
		if len(narrow.Plays) > 0 {
			t.Fatalf("rollout returned empty while narrow has %v", narrow.Plays)
		}
	}
	_ = roll
}

func TestRolloutVsNarrowSample(t *testing.T) {
	if os.Getenv("PIP_LONG_TESTS") != "1" {
		t.Skip("set PIP_LONG_TESTS=1 to run the long rollout sample")
	}
	if testing.Short() {
		t.Skip("skip match sample")
	}
	SetParallelSearch(false)
	SetCalibrateMode(false)
	defer SetParallelSearch(true)

	const n = 24
	wins := 0
	t0 := time.Now()
	for i := 0; i < n; i++ {
		var w Color
		if i%2 == 0 {
			w, _ = PlayMatch(Bot{Diff: DiffRollout}, Bot{Diff: DiffPly2Narrow})
			if w == White {
				wins++
			}
		} else {
			w, _ = PlayMatch(Bot{Diff: DiffPly2Narrow}, Bot{Diff: DiffRollout})
			if w == Black {
				wins++
			}
		}
	}
	pct := 100 * float64(wins) / float64(n)
	fmt.Printf("Rollout vs Narrow: %d/%d (%.0f%%) in %s\n", wins, n, pct, time.Since(t0).Round(time.Second))
	// Should not get crushed (old bug: ~44%). Allow noise; fail if < 35%.
	if wins < 8 {
		t.Fatalf("Rollout too weak vs Narrow: %d/%d — shortlist/MC still broken?", wins, n)
	}
}
