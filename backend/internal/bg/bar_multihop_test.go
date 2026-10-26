package bg

import (
	"fmt"
	"testing"
)

func TestWhiteBarMultiHopLegal(t *testing.T) {
	// White on bar, rest of white homeward path clear; dice 1,2
	// Enter 24 (die1) then 22 (die2), or enter 23 then 22
	var b Board
	b.BarWhite = 1
	b.Points[13] = 2 // something elsewhere
	// put remaining white off board or on high points - need 14 other white on board/off
	b.OffWhite = 14
	b.Turn = White
	b.SetDice(1, 2)
	legal := b.LegalMoves()
	t.Logf("n legal=%d canBear=%v", len(legal), b.canBearOff(White))
	for _, m := range legal {
		t.Logf("  %v", m.Plays)
	}
	// look for same-checker chain to 22
	found := false
	for _, m := range legal {
		if len(m.Plays) == 2 && m.Plays[0].From == 0 && m.Plays[1].To == 22 && m.Plays[1].From == m.Plays[0].To {
			found = true
			fmt.Println("chain", m.Plays)
		}
	}
	if !found {
		t.Fatal("expected bar multi-hop chain for white 1-2")
	}
}

func TestBlackBarMultiHopTo3(t *testing.T) {
	var b Board
	b.BarBlack = 1
	b.OffBlack = 14
	b.Turn = Black
	b.SetDice(1, 2)
	legal := b.LegalMoves()
	for _, m := range legal {
		t.Logf("  %v", m.Plays)
	}
	found := false
	for _, m := range legal {
		if len(m.Plays) >= 2 && m.Plays[0].From == 0 {
			// ends on 3 via intermediate
			if m.Plays[len(m.Plays)-1].To == 3 {
				found = true
			}
		}
	}
	if !found {
		t.Fatal("expected black bar→…→3 with 1,2")
	}
}
