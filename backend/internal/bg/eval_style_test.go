package bg

import (
	"testing"
)

func checkers(t *testing.T, white, black map[int]int, d1, d2 int8) Board {
	t.Helper()
	var b Board
	b.CubeValue = 1
	b.Turn = White
	nW, nB := 0, 0
	for p, n := range white {
		b.Points[p] = int8(n)
		nW += n
	}
	for p, n := range black {
		if b.Points[p] != 0 {
			t.Fatalf("point %d occupied by both", p)
		}
		b.Points[p] = -int8(n)
		nB += n
	}
	if nW > 15 || nB > 15 {
		t.Fatalf("checkers W=%d B=%d", nW, nB)
	}
	b.OffWhite = int8(15 - nW)
	b.OffBlack = int8(15 - nB)
	b.SetDice(d1, d2)
	return b
}

func TestParseStyle(t *testing.T) {
	cases := []struct {
		in   string
		want Style
		bad  bool
	}{
		{"", StyleStandard, false},
		{"standard", StyleStandard, false},
		{"prime", StylePrime, false},
		{"race", StyleRace, false},
		{"contact", StyleContact, false},
		{"Prime", StylePrime, false},
		{"hitting", 0, true},
	}
	for _, c := range cases {
		got, err := ParseStyle(c.in)
		if c.bad {
			if err == nil {
				t.Errorf("ParseStyle(%q) err=nil", c.in)
			}
			continue
		}
		if err != nil || got != c.want {
			t.Errorf("ParseStyle(%q)=%v %v want %v", c.in, got, err, c.want)
		}
	}
}

func TestStyleChangesChooseHoldingVsRace(t *testing.T) {
	// Holding: 5-prime on 8–4 with two spares on 8, Black trapped on 1–2.
	holding := checkers(t, map[int]int{
		24: 2, 13: 1, 8: 4, 7: 2, 6: 2, 5: 2, 4: 2,
	}, map[int]int{
		1: 2, 2: 2, 12: 3, 17: 3, 19: 5,
	}, 5, 1)
	primeMove := Bot{Diff: DiffBasic0, Style: StylePrime}.Choose(holding)
	raceOnHold := Bot{Diff: DiffBasic0, Style: StyleRace}.Choose(holding)
	if moveKey(primeMove.Plays) == moveKey(raceOnHold.Plays) {
		t.Fatalf("holding: prime and race both chose %s", moveLabel(primeMove.Plays))
	}

	// Race: 6-2 can bear two (6/off 2/off) or hit the ace blot (3/1*).
	racePos := checkers(t, map[int]int{
		6: 3, 5: 3, 4: 3, 3: 3, 2: 3,
	}, map[int]int{
		1: 1, 19: 3, 20: 3, 21: 3, 22: 3, 23: 2,
	}, 6, 2)
	raceMove := Bot{Diff: DiffBasic0, Style: StyleRace}.Choose(racePos)
	contactMove := Bot{Diff: DiffBasic0, Style: StyleContact}.Choose(racePos)
	if moveKey(raceMove.Plays) == moveKey(contactMove.Plays) {
		t.Fatalf("race: race and contact both chose %s", moveLabel(raceMove.Plays))
	}
	afterDump := afterMove(racePos, raceMove)
	if afterDump.OffWhite < 2 {
		t.Fatalf("race did not bear two: %s", moveLabel(raceMove.Plays))
	}
	afterHit := afterMove(racePos, contactMove)
	if afterHit.BarBlack < 1 {
		t.Fatalf("contact did not hit: %s", moveLabel(contactMove.Plays))
	}
}
