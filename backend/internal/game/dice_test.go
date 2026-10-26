package game

import (
	"math"
	"testing"
)

func TestRollDieRange(t *testing.T) {
	for i := 0; i < 1000; i++ {
		d := rollDie()
		if d < 1 || d > 6 {
			t.Fatalf("die out of range: %d", d)
		}
	}
}

func TestRollDieDistribution(t *testing.T) {
	const n = 60_000
	var counts [7]int
	for i := 0; i < n; i++ {
		counts[rollDie()]++
	}
	// Each face ≈ n/6; allow ±3% relative (very loose for CI)
	expected := float64(n) / 6
	for face := 1; face <= 6; face++ {
		c := float64(counts[face])
		rel := math.Abs(c-expected) / expected
		if rel > 0.05 {
			t.Fatalf("face %d count %d expected ~%.0f (rel err %.2f%%) — RNG bias?",
				face, counts[face], expected, rel*100)
		}
	}
}

func TestRollDiceIndependent(t *testing.T) {
	// Doubles should be ~1/6 of rolls, not near 0 or 50%
	const n = 12_000
	doubles := 0
	for i := 0; i < n; i++ {
		a, b := rollDice()
		if a == b {
			doubles++
		}
		if a < 1 || a > 6 || b < 1 || b > 6 {
			t.Fatalf("bad dice %d %d", a, b)
		}
	}
	rate := float64(doubles) / float64(n)
	// E[double] = 6/36 = 1/6 ≈ 0.1667
	if rate < 0.12 || rate > 0.22 {
		t.Fatalf("double rate %.3f (want ~0.167) — dice look dependent or stuck", rate)
	}
}

func TestOpeningRerollTies(t *testing.T) {
	// Simulate opening: re-roll until different — must terminate and both in 1..6
	for trial := 0; trial < 200; trial++ {
		var dW, dB int8
		for {
			dW, dB = rollDie(), rollDie()
			if dW != dB {
				break
			}
		}
		if dW < 1 || dW > 6 || dB < 1 || dB > 6 {
			t.Fatal("bad opening dice")
		}
	}
}
