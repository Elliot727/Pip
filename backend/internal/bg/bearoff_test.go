package bg

import "testing"

func TestCannotBearOffWithMenOutside(t *testing.T) {
	var b Board
	b.Points[8] = 1
	b.Points[5] = 14
	b.Turn = White
	b.SetDice(5, 1)
	for _, m := range b.LegalMoves() {
		for _, p := range m.Plays {
			if p.To == 0 {
				t.Fatalf("illegal bear off %+v", m)
			}
		}
	}
}

func TestCannotBearOffFromOuterBoardPoint(t *testing.T) {
	// All "in half" 1-12 but not all in home 1-6 — must NOT bear off
	var b Board
	b.Points[12] = 2
	b.Points[8] = 3
	b.Points[6] = 5
	b.Points[5] = 5
	b.Turn = White
	b.SetDice(6, 6)
	if b.canBearOff(White) {
		t.Fatal("should not bear off with men on 8 and 12")
	}
	for _, m := range b.LegalMoves() {
		for _, p := range m.Plays {
			if p.To == 0 {
				t.Fatalf("illegal bear off %+v", m)
			}
		}
	}
}

func TestCanBearOffWhenAllHome(t *testing.T) {
	var b Board
	b.Points[6] = 5
	b.Points[5] = 5
	b.Points[4] = 5
	b.Turn = White
	b.SetDice(6, 5)
	if !b.canBearOff(White) {
		t.Fatal("expected can bear off")
	}
	found := false
	for _, m := range b.LegalMoves() {
		for _, p := range m.Plays {
			if p.To == 0 {
				found = true
			}
		}
	}
	if !found {
		t.Fatal("expected bear-off play")
	}
}

// Regression: latest game f48673daf6819de7 — bot (black) stacked on 23/24 only
// and rolled 4-6 / 6-4 / 3-3. Old code returned no moves (false pass).
// Rule: with no men behind the die-point, high dice overshoot and bear from
// the furthest-back occupied point that needs ≤ die pips.
func TestBlackBearOffOvershootFromAceDeuce(t *testing.T) {
	var b Board
	b.Points[23] = -6 // black 2-point
	b.Points[24] = -6 // black 1-point
	b.OffBlack = 3
	b.Turn = Black

	// die 6: exact=19 empty, no men on 19–22 → bear from 23 (furthest back ≤6 pips)
	b.SetDice(6, 4)
	legal := b.LegalMoves()
	if len(legal) == 0 || (len(legal) == 1 && len(legal[0].Plays) == 0) {
		t.Fatal("black 6-4 with men on 23/24 must have legal bear-offs, got pass")
	}
	// must use both dice if possible (bear twice)
	max := 0
	for _, m := range legal {
		if len(m.Plays) > max {
			max = len(m.Plays)
		}
		for _, p := range m.Plays {
			if p.To != 0 {
				t.Fatalf("expected only bear-offs, got %v", m.Plays)
			}
			if p.From != 23 && p.From != 24 {
				t.Fatalf("unexpected from %v", p)
			}
		}
	}
	if max < 2 {
		t.Fatalf("expected to use both dice, max plays=%d legal=%v", max, legal)
	}

	// doubles 3-3: exact=22 empty → each 3 can bear from 23
	b.SetDice(3, 3)
	legal = b.LegalMoves()
	real := 0
	for _, m := range legal {
		if len(m.Plays) > 0 {
			real++
		}
	}
	if real == 0 {
		t.Fatal("black 3-3 with men on 23/24 must not pass")
	}
}

func TestBlackCannotOvershootPastMenBehind(t *testing.T) {
	// Men on black 6-point (19) and 1-point (24); die 3 must not bear from 24 —
	// man on 19 is further from off than the 3-point (22).
	var b Board
	b.Points[19] = -2
	b.Points[24] = -5
	b.OffBlack = 8
	b.Turn = Black
	b.SetDice(3, 1)
	for _, m := range b.LegalMoves() {
		for _, p := range m.Plays {
			if p.To == 0 && p.From == 24 && /* used a 3? */ true {
				// bearing 24 with die 1 is fine; with die 3 while 19 occupied is not via overshoot alone
				_ = p
			}
		}
	}
	// die 3 alone: partial should not allow overshoot bear from 24
	pp := b.partialPlays(3)
	for _, p := range pp {
		if p.To == 0 && p.From == 24 {
			t.Fatalf("must not overshoot-bear from 24 while men on 19: %v", pp)
		}
	}
}
