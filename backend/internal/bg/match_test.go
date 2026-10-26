package bg

import "testing"

func TestPlayMatchTerminates(t *testing.T) {
	// Random vs random should finish quickly
	for i := 0; i < 5; i++ {
		w, plies := PlayMatch(Bot{Diff: DiffRandom}, Bot{Diff: DiffRandom})
		if w != White && w != Black {
			t.Fatalf("no winner after %d plies", plies)
		}
		if plies <= 0 {
			t.Fatal("expected some plies")
		}
	}
}

func TestPlayMatchSeededIsDeterministic(t *testing.T) {
	w1, p1 := PlayMatchSeeded(Bot{Diff: DiffRandom}, Bot{Diff: DiffBasic0}, 1234, 5678)
	w2, p2 := PlayMatchSeeded(Bot{Diff: DiffRandom}, Bot{Diff: DiffBasic0}, 1234, 5678)
	if w1 != w2 || p1 != p2 {
		t.Fatalf("same seeds differed: (%v,%d) vs (%v,%d)", w1, p1, w2, p2)
	}
}

func TestPlayMatchStrongerUsuallyWins(t *testing.T) {
	// Basic should beat random most of the time over a sample
	wins := 0
	const n = 40
	for i := 0; i < n; i++ {
		// Strong as white half the time
		var w Color
		if i%2 == 0 {
			w, _ = PlayMatch(Bot{Diff: DiffBasic0}, Bot{Diff: DiffRandom})
			if w == White {
				wins++
			}
		} else {
			w, _ = PlayMatch(Bot{Diff: DiffRandom}, Bot{Diff: DiffBasic0})
			if w == Black {
				wins++
			}
		}
	}
	// Expect >60% for basic over random
	if wins < n*6/10 {
		t.Fatalf("basic won only %d/%d vs random (expected majority)", wins, n)
	}
}
