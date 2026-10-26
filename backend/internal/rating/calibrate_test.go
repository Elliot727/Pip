package rating

import (
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
)

func TestCalibrationBucketsExpensiveFirst(t *testing.T) {
	cases := []struct {
		a, b bg.Difficulty
		want int
	}{
		{bg.DiffRandom, bg.DiffRollout, 0},
		{bg.DiffPly2Wide, bg.DiffPly3Narrow, 0},
		{bg.DiffPly3Narrow, bg.DiffPly3Rollout, 0},
		{bg.DiffPly2Full, bg.DiffPly2Wide, 1},
		{bg.DiffPly1Full, bg.DiffPly2Wide, 2},
		{bg.DiffPly1Narrow, bg.DiffPly1Plus, 3},
		{bg.DiffRandom, bg.DiffBasic0, 4},
	}
	for _, tc := range cases {
		if got := calibrationBucket(tc.a, tc.b); got != tc.want {
			t.Errorf("bucket(%v,%v)=%d want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestFullSchedulePairsAreEvenAndSeedsStable(t *testing.T) {
	for a := bg.DiffRandom; a <= bg.DiffMax; a++ {
		for b := a + 1; b <= bg.DiffMax; b++ {
			if n := GamesForPair(a, b, 150); n%2 != 0 {
				t.Errorf("%v vs %v has odd count %d", a, b, n)
			}
			if calibrationSeed(a, b, 7) != calibrationSeed(a, b, 7) {
				t.Fatal("calibration seed is not stable")
			}
		}
	}
}
