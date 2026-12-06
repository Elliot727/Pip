package main

import (
	"math/rand/v2"
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
)

func TestGenerateQuizBank(t *testing.T) {
	const seed = uint64(20261114)
	const coreWant, advancedWant, maxAttempts = 2, 2, 80
	newRNG := func() *rand.Rand {
		return rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	}
	seeds, attempts := generateQuizBank(newRNG(), coreWant, advancedWant, maxAttempts)
	if len(seeds) != coreWant+advancedWant {
		t.Fatalf("seeds %d, want %d (attempts %d)", len(seeds), coreWant+advancedWant, attempts)
	}
	again, _ := generateQuizBank(newRNG(), coreWant, advancedWant, maxAttempts)
	if len(again) != len(seeds) {
		t.Fatalf("second run %d seeds, first %d", len(again), len(seeds))
	}
	for i, seed := range seeds {
		if again[i] != seed {
			t.Fatalf("seed %d changed between runs", i)
		}
		board, err := bg.DecodeXGID(seed.XGID)
		if err != nil {
			t.Fatalf("seed %d: %v", i, err)
		}
		if board.Turn != bg.White {
			t.Fatalf("seed %d turn %s, want white", i, board.Turn)
		}
		if int(board.Dice[0]) != seed.Dice[0] || int(board.Dice[1]) != seed.Dice[1] {
			t.Fatalf("seed %d dice %v, board %v", i, seed.Dice, board.Dice)
		}
		if !keepQuizPosition(board) {
			t.Fatalf("seed %d failed contact/race filter", i)
		}
		if n := len(board.LegalMoves()); n < 2 {
			t.Fatalf("seed %d legal plays %d, want at least 2", i, n)
		}
		ranked := bg.RankedStaticMoves(board)
		if len(ranked) < 2 {
			t.Fatalf("seed %d ranked plays %d, want at least 2", i, len(ranked))
		}
		gap := ranked[1].Loss
		want := ""
		switch {
		case gap >= 0.04:
			want = "core"
		case gap >= 0.005 && gap < 0.04:
			want = "advanced"
		}
		if seed.Tier != want {
			t.Fatalf("seed %d tier %q, gap %v wants %q", i, seed.Tier, gap, want)
		}
	}
}

func TestQuizSeedTierRejectsOneSidedBearOff(t *testing.T) {
	var b bg.Board
	b.Points[6] = 5
	b.Points[5] = 5
	b.Points[4] = 5
	b.Points[12] = -5
	b.Points[19] = -5
	b.Points[24] = -5
	b.Turn = bg.White
	b.SetDice(6, 5)
	if bg.HasContact(&b) {
		t.Fatal("fixture is contact, want a one-sided bear-off")
	}
	if !b.CanBearOff(bg.White) || b.CanBearOff(bg.Black) {
		t.Fatal("fixture should be White bearing off, Black not")
	}
	if keepQuizPosition(b) {
		t.Fatal("one-sided bear-off kept")
	}
	if got := quizSeedTier(b, true, true); got != "" {
		t.Fatalf("tier %q, want reject", got)
	}
}
