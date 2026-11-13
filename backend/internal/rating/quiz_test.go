package rating

import "testing"

func TestUpdateQuizRating(t *testing.T) {
	const player = DefaultQuizRating
	const difficulty = DefaultQuizRating
	top, topChange := UpdateQuizRating(player, difficulty, 0)
	small, smallChange := UpdateQuizRating(player, difficulty, 0.02)
	blunder, blunderChange := UpdateQuizRating(player, difficulty, 0.2)
	high, highChange := UpdateQuizRating(1900, difficulty, 0.02)
	low, lowChange := UpdateQuizRating(1100, difficulty, 0.02)
	highTop, highTopChange := UpdateQuizRating(2200, 1000, 0)

	cases := []struct {
		name string
		ok   bool
	}{
		{"top move does not lower the rating", topChange >= 0 && top >= player},
		{"top move at a high rating does not lower it", highTopChange >= 0 && highTop >= 2200},
		{"small error gains no more than the top move", smallChange <= topChange && small <= top},
		{"blunder gains no more than a small error", blunderChange <= smallChange && blunder <= small},
		{"high rating gains no more than a low rating", highChange < lowChange && high-1900 < low-1100},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if !tc.ok {
				t.Fatalf("top %v (%v) small %v (%v) blunder %v (%v) high %v (%v) low %v (%v) highTop %v (%v)",
					top, topChange, small, smallChange, blunder, blunderChange, high, highChange, low, lowChange, highTop, highTopChange)
			}
		})
	}

	t.Run("monotonicity", func(t *testing.T) {
		losses := []float64{0, 0.005, 0.01, 0.015, 0.02, 0.04, 0.079, 0.08, 0.2, 1}
		prev := 1e9
		for _, loss := range losses {
			_, change := UpdateQuizRating(player, difficulty, loss)
			if change > prev+1e-12 {
				t.Fatalf("loss %v change %v exceeds previous %v", loss, change, prev)
			}
			prev = change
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
	if PositionDifficulty(0.1) != PositionDifficulty(0.1) {
		t.Fatal("difficulty is not deterministic")
	}
	if PositionDifficulty(0.2) > PositionDifficulty(0.01) {
		t.Fatal("a wider gap is harder")
	}
}
