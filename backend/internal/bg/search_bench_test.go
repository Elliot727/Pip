package bg

import (
	"fmt"
	"testing"
	"time"
)

func TestTrue2PlyIsFastEnough(t *testing.T) {
	if testing.Short() {
		t.Skip("heavy search benchmark")
	}
	SetParallelSearch(false)
	SetCalibrateMode(true)
	defer SetCalibrateMode(false)
	defer SetParallelSearch(true)

	b := NewStartingBoard()
	b.Turn = White
	b.SetDice(3, 1)

	ResetSearchStats()
	t0 := time.Now()
	_ = Bot{Diff: DiffPly2Full}.Choose(b)
	el := time.Since(t0)
	st := SnapshotSearchStats()
	fmt.Printf("one Choose ply2-full (calib caps): %v\n  stats: %+v\n", el.Round(time.Millisecond), st)
	if el > 800*time.Millisecond {
		t.Fatalf("single 2-ply Choose too slow: %v (want <800ms after tree fix)", el)
	}
}

func TestMatchPly2VsBasicUnder5s(t *testing.T) {
	if testing.Short() {
		t.Skip("heavy search benchmark")
	}
	SetParallelSearch(false)
	SetCalibrateMode(true)
	defer SetCalibrateMode(false)
	defer SetParallelSearch(true)

	ResetSearchStats()
	t0 := time.Now()
	w, plies := PlayMatchSeeded(Bot{Diff: DiffBasic0}, Bot{Diff: DiffPly2Full}, 101, 201)
	el := time.Since(t0)
	st := SnapshotSearchStats()
	fmt.Printf("basic vs ply2-full match: %v plies=%d winner=%v\n  stats: choose=%d legal=%d evals=%d clones=%d dice=%d\n",
		el.Round(time.Millisecond), plies, w, st.ChooseCalls, st.LegalCalls, st.Evals, st.BoardClones, st.DiceNodes)
	// Pre-fix was 15–30s; target single-digit seconds
	if el > 8*time.Second {
		t.Fatalf("match still too slow: %v", el)
	}
}

func TestMatchPly2FullVsWideUnder12s(t *testing.T) {
	if testing.Short() {
		t.Skip("heavy search benchmark")
	}
	SetParallelSearch(false)
	SetCalibrateMode(true)
	defer SetCalibrateMode(false)
	defer SetParallelSearch(true)

	t0 := time.Now()
	_, _ = PlayMatchSeeded(Bot{Diff: DiffPly2Full}, Bot{Diff: DiffPly2Wide}, 102, 202)
	el := time.Since(t0)
	fmt.Printf("ply2-full vs ply2-wide match: %v\n", el.Round(time.Millisecond))
	if el > 12*time.Second {
		t.Fatalf("match still too slow: %v", el)
	}
}
