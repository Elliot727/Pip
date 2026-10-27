package bg

import (
	"math/rand"
	"testing"
)

func TestRandomGamesPreserveCount(t *testing.T) {
	if testing.Short() {
		t.Skip("heavy stress test")
	}
	for g := 0; g < 40; g++ {
		b := NewStartingBoard()
		b.Turn = White
		if rand.Intn(2) == 0 {
			b.Turn = Black
		}
		for turn := 0; turn < 150; turn++ {
			if w := b.Winner(); w != None {
				break
			}
			b.SetDice(int8(rand.Intn(6)+1), int8(rand.Intn(6)+1))
			moves := b.LegalMoves()
			if len(moves) == 0 {
				t.Fatal("empty legal moves")
			}
			m := moves[rand.Intn(len(moves))]
			b.ApplyMoveForced(m)
			if b.Count(White) != 15 || b.Count(Black) != 15 {
				t.Fatalf("count W=%d B=%d move=%+v", b.Count(White), b.Count(Black), m)
			}
			b.Turn = b.Turn.Opp()
		}
	}
}

func TestHardBotFewTurns(t *testing.T) {
	if testing.Short() {
		t.Skip("heavy stress test")
	}
	b := NewStartingBoard()
	b.Turn = Black
	bot := HardBot{}
	for i := 0; i < 15; i++ {
		if b.Winner() != None {
			break
		}
		b.SetDice(int8(rand.Intn(6)+1), int8(rand.Intn(6)+1))
		m := bot.Choose(b)
		b.ApplyMoveForced(m)
		if b.Count(Black) != 15 || b.Count(White) != 15 {
			t.Fatal("count")
		}
		b.Turn = White
		b.SetDice(int8(rand.Intn(6)+1), int8(rand.Intn(6)+1))
		ms := b.LegalMoves()
		b.ApplyMoveForced(ms[rand.Intn(len(ms))])
		b.Turn = Black
	}
}
