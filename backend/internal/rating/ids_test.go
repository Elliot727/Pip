package rating

import (
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
)

func TestGamesForPairTable(t *testing.T) {
	cases := []struct {
		a, b bg.Difficulty
		n    int
	}{
		{bg.DiffRandom, bg.DiffBasic0, 150},
		{bg.DiffRandom, bg.DiffAggressive0, 150},
		{bg.DiffRandom, bg.DiffPly1Narrow, 100},
		{bg.DiffRandom, bg.DiffRollout, 50},
		{bg.DiffBasic0, bg.DiffAggressive0, 200},
		{bg.DiffBasic0, bg.DiffPly1Narrow, 200},
		{bg.DiffBasic0, bg.DiffRollout, 100},
		{bg.DiffAggressive0, bg.DiffPly1Narrow, 200},
		{bg.DiffAggressive0, bg.DiffRollout, 100},
		{bg.DiffPly1Narrow, bg.DiffPly1Full, 700},
		{bg.DiffPly1Narrow, bg.DiffPly2Narrow, 250},
		{bg.DiffPly1Narrow, bg.DiffRollout, 150},
		{bg.DiffPly1Full, bg.DiffPly1Plus, 700},
		{bg.DiffPly1Full, bg.DiffPly2Full, 350},
		{bg.DiffPly1Full, bg.DiffRollout, 200},
		{bg.DiffPly1Plus, bg.DiffPly2Wide, 450},
		{bg.DiffPly1Plus, bg.DiffRollout, 150},
		{bg.DiffPly2Narrow, bg.DiffPly2Wide, 500},
		{bg.DiffPly2Narrow, bg.DiffPly2Full, 800},
		{bg.DiffPly2Narrow, bg.DiffRollout, 500},
		{bg.DiffPly2Wide, bg.DiffPly2Full, 700},
		{bg.DiffPly2Wide, bg.DiffRollout, 300},
		{bg.DiffPly2Full, bg.DiffRollout, 450},
		{bg.DiffRandom, bg.DiffPly3Narrow, 40},
		{bg.DiffPly1Full, bg.DiffPly3Full, 80},
		{bg.DiffPly2Wide, bg.DiffPly4Narrow, 80},
		{bg.DiffPly3Narrow, bg.DiffPly3Full, 150},
		{bg.DiffPly3Full, bg.DiffPly3Rollout, 80},
	}
	for _, tc := range cases {
		got := GamesForPair(tc.a, tc.b, 150)
		if got != tc.n {
			t.Errorf("GamesForPair(%v,%v,150)=%d want %d", tc.a, tc.b, got, tc.n)
		}
		// order-independent
		if GamesForPair(tc.b, tc.a, 150) != tc.n {
			t.Errorf("order-dependent for %v vs %v", tc.a, tc.b)
		}
	}
}

func TestPlanGamesTotal(t *testing.T) {
	if g := PlanGames(150, false); g != 10000 {
		t.Fatalf("PlanGames(150,false)=%d want 10000", g)
	}
	full := PlanGames(150, true)
	if full <= 12000 {
		t.Fatalf("PlanGames(150,true)=%d want >12000 (14-bot ladder)", full)
	}
	half := PlanGames(75, true)
	if half < full/3 || half > full*2/3 {
		t.Fatalf("PlanGames(75,true)=%d not a ~half scale of %d", half, full)
	}
}

func TestGamesPerBotAtFullScale(t *testing.T) {
	want := map[bg.Difficulty]int{
		bg.DiffRandom: 800, bg.DiffBasic0: 1350, bg.DiffAggressive0: 1350,
		bg.DiffPly1Narrow: 3000, bg.DiffPly1Full: 3200, bg.DiffPly1Plus: 3050,
		bg.DiffPly2Narrow: 2900, bg.DiffPly2Full: 3250, bg.DiffPly2Wide: 3100,
		bg.DiffRollout: 2000,
	}
	for d := bg.DiffRandom; d <= bg.DiffRollout; d++ {
		total := 0
		for o := bg.DiffRandom; o <= bg.DiffRollout; o++ {
			total += GamesForPair(d, o, 150)
		}
		if total != want[d] {
			t.Errorf("%s games=%d want %d", d.Label(), total, want[d])
		}
	}
}
