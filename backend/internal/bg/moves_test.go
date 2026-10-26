package bg

import (
	"testing"
	"time"
)

func TestStartingCheckerCount(t *testing.T) {
	b := NewStartingBoard()
	if b.Count(White) != 15 || b.Count(Black) != 15 {
		t.Fatalf("counts W=%d B=%d", b.Count(White), b.Count(Black))
	}
}

func TestOpeningMoves(t *testing.T) {
	b := NewStartingBoard()
	b.Turn = White
	b.SetDice(3, 1)
	moves := b.LegalMoves()
	if len(moves) < 5 {
		t.Fatalf("expected several opening 31 moves, got %d: %+v", len(moves), moves)
	}
	// Apply one legal move and preserve checker count
	m := moves[0]
	if err := b.ApplyMove(m); err != nil {
		t.Fatal(err)
	}
	if b.Count(White) != 15 || b.Count(Black) != 15 {
		t.Fatalf("after move counts W=%d B=%d", b.Count(White), b.Count(Black))
	}
}

func TestHitAndBar(t *testing.T) {
	var b Board
	b.Points[6] = 1 // white blot
	b.Points[1] = -1
	b.Turn = Black
	b.SetDice(5, 1)
	// black can hit on 6 with 5 from 1
	moves := b.LegalMoves()
	found := false
	for _, m := range moves {
		for _, p := range m.Plays {
			if p.From == 1 && p.To == 6 {
				found = true
			}
		}
	}
	if !found {
		t.Fatalf("expected hit 1→6 in moves: %+v", moves)
	}
}

func TestLegalMovesDoesNotMutateBoard(t *testing.T) {
	b := NewStartingBoard()
	b.Turn = White
	b.SetDice(6, 6)
	before := b.Points
	barW, barB, offW, offB := b.BarWhite, b.BarBlack, b.OffWhite, b.OffBlack
	_ = b.LegalMoves()
	if b.Points != before || b.BarWhite != barW || b.BarBlack != barB || b.OffWhite != offW || b.OffBlack != offB {
		t.Fatal("LegalMoves mutated checkers")
	}
}

func TestUndoPlayRestoresHit(t *testing.T) {
	var b Board
	b.Points[6] = 1
	b.Points[1] = -1
	b.Turn = Black
	pl := Play{From: 1, To: 6}
	hit := b.applyPlay(pl)
	if !hit || b.Points[6] != -1 || b.BarWhite != 1 || b.Points[1] != 0 {
		t.Fatalf("apply hit: %+v barW=%d", b.Points, b.BarWhite)
	}
	b.undoPlay(pl, hit)
	if b.Points[6] != 1 || b.Points[1] != -1 || b.BarWhite != 0 {
		t.Fatalf("undo hit: %+v barW=%d", b.Points, b.BarWhite)
	}
}

func TestOpening66HasManyMoves(t *testing.T) {
	b := NewStartingBoard()
	b.Turn = White
	b.SetDice(6, 6)
	moves := b.LegalMoves()
	if len(moves) < 20 {
		t.Fatalf("opening 66: %d moves", len(moves))
	}
	for _, m := range moves {
		if len(m.Plays) != 4 {
			t.Fatalf("opening 66 should use 4 dice, got %d in %+v", len(m.Plays), m.Plays)
		}
	}
}

func TestBotPicksMove(t *testing.T) {
	b := NewStartingBoard()
	b.Turn = Black
	b.SetDice(6, 5)
	m := HardBot{}.Choose(b)
	if len(m.Plays) == 0 {
		// might be empty only if illegal position
		t.Fatalf("bot returned empty on opening 65")
	}
	nb := b.Clone()
	nb.ApplyMoveForced(m)
	if nb.Count(Black) != 15 {
		t.Fatalf("bot move broke count")
	}
}

func TestPly2FullDoublesIsInteractive(t *testing.T) {
	b := NewStartingBoard()
	b.Turn = Black
	b.SetDice(6, 6)
	t0 := time.Now()
	m := Bot{Diff: DiffPly2Full}.Choose(b)
	el := time.Since(t0)
	if len(m.Plays) == 0 {
		t.Fatal("empty doubles move")
	}
	if el > 1500*time.Millisecond {
		t.Fatalf("ply2-full opening 66 took %s (want <1.5s)", el.Round(time.Millisecond))
	}
}
