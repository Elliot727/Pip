package rating

import (
	"errors"
	"math"
	"testing"
)

func TestUpdateQuizRating(t *testing.T) {
	const difficulty = DefaultQuizRating
	top, topChange, err := UpdateQuizRating(DefaultQuizRating, difficulty, 0, 2)
	if err != nil {
		t.Fatal(err)
	}
	small, smallChange, err := UpdateQuizRating(DefaultQuizRating, difficulty, 0.02, 2)
	if err != nil {
		t.Fatal(err)
	}
	blunder, blunderChange, err := UpdateQuizRating(DefaultQuizRating, difficulty, 0.2, 2)
	if err != nil {
		t.Fatal(err)
	}
	high, highChange, err := UpdateQuizRating(1900, difficulty, 0.02, 2)
	if err != nil {
		t.Fatal(err)
	}
	low, lowChange, err := UpdateQuizRating(1100, difficulty, 0.02, 2)
	if err != nil {
		t.Fatal(err)
	}
	floorNext, floorChange, err := UpdateQuizRating(QuizRatingFloor, difficulty, 0.2, 2)
	if err != nil {
		t.Fatal(err)
	}
	floorTop, floorTopChange, err := UpdateQuizRating(QuizRatingFloor, difficulty, 0, 2)
	if err != nil {
		t.Fatal(err)
	}
	forced, forcedChange, err := UpdateQuizRating(DefaultQuizRating, difficulty, 0, 1)
	if err != nil {
		t.Fatal(err)
	}
	none, noneChange, err := UpdateQuizRating(DefaultQuizRating, 1580, 0, 0)
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name string
		ok   bool
	}{
		{"top move", topChange > 0 && top > DefaultQuizRating},
		{"small error gains no more than the top move", smallChange < topChange && small < top},
		{"blunder gains no more than a small error", blunderChange < smallChange && blunder < small},
		{"high rating gains no more than a low rating", highChange < lowChange},
		{"top move never lowers the rating", topChange >= 0 && floorTopChange >= 0 && floorTop >= QuizRatingFloor},
		{"worse move never gains more", smallChange <= topChange && blunderChange <= smallChange},
		{"floor holds a blunder", floorNext == QuizRatingFloor && floorChange == 0},
		{"forced move does not change the rating", forced == DefaultQuizRating && forcedChange == 0 && none == DefaultQuizRating && noneChange == 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.ok {
				return
			}
			t.Fatalf("top %v (%v) small %v (%v) blunder %v (%v) high %v (%v) low %v (%v) floor %v (%v) floorTop %v (%v) forced %v (%v)",
				top, topChange, small, smallChange, blunder, blunderChange, high, highChange, low, lowChange, floorNext, floorChange, floorTop, floorTopChange, forced, forcedChange)
		})
	}

	t.Run("monotonicity", func(t *testing.T) {
		losses := []float64{0, 0.005, 0.01, 0.015, 0.02, 0.04, 0.079, 0.08, 0.2, 1}
		prev := math.Inf(1)
		for _, loss := range losses {
			_, change, err := UpdateQuizRating(DefaultQuizRating, difficulty, loss, 2)
			if err != nil {
				t.Fatal(err)
			}
			if change > prev+1e-12 {
				t.Fatalf("loss %v change %v exceeds previous %v", loss, change, prev)
			}
			prev = change
		}
	})

	t.Run("invalid input", func(t *testing.T) {
		bad := []struct {
			name                     string
			player, difficulty, loss float64
			choices                  int
		}{
			{"negative loss", 1500, 1500, -0.01, 2},
			{"nan loss", 1500, 1500, math.NaN(), 2},
			{"inf rating", math.Inf(1), 1500, 0, 2},
			{"negative choices", 1500, 1500, 0, -1},
		}
		for _, tc := range bad {
			t.Run(tc.name, func(t *testing.T) {
				_, _, err := UpdateQuizRating(tc.player, tc.difficulty, tc.loss, tc.choices)
				var input InputError
				if !errors.As(err, &input) {
					t.Fatalf("err %v, want InputError", err)
				}
			})
		}
	})
}

func TestPositionDifficulty(t *testing.T) {
	cases := []struct {
		gap  float64
		want float64
	}{
		{gap: 0, want: 1580},
		{gap: 0.04, want: DefaultQuizRating},
		{gap: 0.08, want: 1420},
		{gap: 1, want: 1000},
		{gap: -1, want: 1580},
	}
	for _, tc := range cases {
		got := PositionDifficulty(tc.gap)
		if got != tc.want {
			t.Fatalf("gap %v difficulty %v, want %v", tc.gap, got, tc.want)
		}
	}
	if PositionDifficulty(0.2) > PositionDifficulty(0.01) {
		t.Fatal("a wider gap is harder")
	}
}
