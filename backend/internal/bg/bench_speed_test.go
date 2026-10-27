package bg_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/Elliot727/pip-backend/internal/bg"
)

func TestBenchMatchSpeeds(t *testing.T) {
	if testing.Short() {
		t.Skip("heavy match-speed benchmark")
	}
	type case_ struct {
		name string
		a, b bg.Difficulty
		n    int
	}
	cases := []case_{
		{"random-basic", bg.DiffRandom, bg.DiffBasic0, 30},
		{"basic-ply1full", bg.DiffBasic0, bg.DiffPly1Full, 6},
		{"ply1plus-ply2n", bg.DiffPly1Plus, bg.DiffPly2Narrow, 3},
		{"ply2full-ply2wide", bg.DiffPly2Full, bg.DiffPly2Wide, 2},
		{"ply2full-rollout", bg.DiffPly2Full, bg.DiffRollout, 1},
		{"random-rollout", bg.DiffRandom, bg.DiffRollout, 1},
	}
	for _, c := range cases {
		start := time.Now()
		for i := 0; i < c.n; i++ {
			if i%2 == 0 {
				bg.PlayMatch(bg.Bot{Diff: c.a}, bg.Bot{Diff: c.b})
			} else {
				bg.PlayMatch(bg.Bot{Diff: c.b}, bg.Bot{Diff: c.a})
			}
		}
		el := time.Since(start)
		fmt.Printf("%-20s n=%d total=%s per=%.3fs\n", c.name, c.n, el.Round(time.Millisecond), el.Seconds()/float64(c.n))
	}
}
