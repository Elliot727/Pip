package bg

import "testing"

func TestMatchMoveOpening31(t *testing.T) {
	b := NewStartingBoard()
	b.Turn = White
	b.SetDice(3, 1)
	got, err := b.MatchMove([]Play{{8, 5}, {6, 5}})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Plays) != 2 {
		t.Fatalf("plays %+v", got.Plays)
	}
	c := b.Clone()
	if err := c.ApplyMove(got); err != nil {
		t.Fatal(err)
	}
}

func TestMatchMoveCompound65(t *testing.T) {
	b := NewStartingBoard()
	b.Turn = White
	b.SetDice(6, 5)
	got, err := b.MatchMove([]Play{{24, 13}})
	if err != nil {
		t.Fatal(err)
	}
	var from24, to13 bool
	for _, p := range got.Plays {
		if p.From == 24 {
			from24 = true
		}
		if p.To == 13 {
			to13 = true
		}
	}
	if !from24 || !to13 {
		t.Fatalf("expected 24/13 chain, got %+v", got.Plays)
	}
}

func TestMatchMovePass(t *testing.T) {
	var b Board
	b.Turn = White
	b.BarWhite = 2
	b.Points[24] = -2
	b.Points[23] = -2
	b.Points[22] = -2
	b.Points[21] = -2
	b.Points[20] = -2
	b.Points[19] = -2
	b.SetDice(1, 2)
	got, err := b.MatchMove(nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Plays) != 0 {
		t.Fatalf("pass got %+v", got.Plays)
	}
}

func TestMatchMoveRejectsIllegal(t *testing.T) {
	b := NewStartingBoard()
	b.Turn = White
	b.SetDice(3, 1)
	if _, err := b.MatchMove([]Play{{8, 2}, {6, 1}}); err == nil {
		t.Fatal("expected illegal")
	}
}

func TestMatchMoveBlackPlayerCentric(t *testing.T) {
	b := NewStartingBoard()
	b.Turn = Black
	b.SetDice(4, 2)
	// Player-centric 8/4 6/4 → pip 17/21 19/21.
	got, err := b.MatchMove([]Play{{17, 21}, {19, 21}})
	if err != nil {
		t.Fatal(err)
	}
	c := b.Clone()
	if err := c.ApplyMove(got); err != nil {
		t.Fatal(err)
	}
}
