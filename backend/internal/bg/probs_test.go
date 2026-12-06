package bg

import (
	"math"
	"testing"
)

func TestStartingProbsLookLikeMoney(t *testing.T) {
	b := NewStartingBoard()
	p := EstimateProbs(&b)
	if math.Abs(p.Win-0.5) > 0.03 {
		t.Fatalf("start W=%f want ~0.5", p.Win)
	}
	if math.Abs(p.Equity()) > 0.06 {
		t.Fatalf("start cubeless %f want ~0", p.Equity())
	}
	if p.Gammon < 0.08 || p.Gammon > 0.18 {
		t.Fatalf("start G=%f want ~0.13", p.Gammon)
	}
	if math.Abs(p.Gammon-p.LoseGammon) > 0.03 {
		t.Fatalf("start G=%f g=%f should be close", p.Gammon, p.LoseGammon)
	}
	if p.Bg < 0.004 || p.Bg > 0.04 {
		t.Fatalf("start BG=%f want ~0.01", p.Bg)
	}
	assertProbsValid(t, p)
}

func TestTerminalSingleGammonBackgammon(t *testing.T) {
	single := Board{OffWhite: 15, OffBlack: 3}
	p := EstimateProbs(&single)
	if p.Win != 1 || p.Gammon != 0 || p.Bg != 0 || math.Abs(p.Equity()-1) > 1e-9 {
		t.Fatalf("single win %+v eq=%f", p, p.Equity())
	}

	gammon := Board{OffWhite: 15, OffBlack: 0}
	gammon.Points[12] = -2
	p = EstimateProbs(&gammon)
	if p.Win != 1 || p.Gammon != 1 || p.Bg != 0 || math.Abs(p.Equity()-2) > 1e-9 {
		t.Fatalf("gammon %+v eq=%f", p, p.Equity())
	}

	bgam := Board{OffWhite: 15, OffBlack: 0, BarBlack: 1}
	bgam.Points[2] = -1
	p = EstimateProbs(&bgam)
	if p.Win != 1 || p.Gammon != 1 || p.Bg != 1 || math.Abs(p.Equity()-3) > 1e-9 {
		t.Fatalf("backgammon %+v eq=%f", p, p.Equity())
	}

	loss := Board{OffWhite: 0, OffBlack: 15}
	p = EstimateProbs(&loss)
	if p.Win != 0 || p.LoseGammon != 1 || math.Abs(p.Equity()+2) > 1e-9 {
		t.Fatalf("lose gammon %+v eq=%f", p, p.Equity())
	}
}

func TestRaceLeadRaisesWinAndGammon(t *testing.T) {
	var b Board
	b.OffWhite = 8
	b.Points[1] = 3
	b.Points[2] = 2
	b.Points[3] = 2
	b.Points[12] = -5
	b.Points[11] = -5
	b.Points[10] = -5
	p := EstimateProbs(&b)
	assertProbsValid(t, p)
	if hasContact(&b) {
		t.Fatal("expected a pure race")
	}
	if p.Win < 0.7 {
		t.Fatalf("race lead W=%f", p.Win)
	}
	if p.Gammon < 0.15 {
		t.Fatalf("race lead G=%f", p.Gammon)
	}
}

func TestCloseoutOnBarIsGammonish(t *testing.T) {
	b := NewStartingBoard()
	// Close White's board, Black on the bar, Black's 15 still on.
	for p := 1; p <= 6; p++ {
		b.Points[p] = 0
	}
	b.Points[1] = 2
	b.Points[2] = 2
	b.Points[3] = 3
	b.Points[4] = 3
	b.Points[5] = 3
	b.Points[6] = 2
	b.Points[8] = 0
	b.Points[13] = 0
	b.Points[24] = 0
	b.BarBlack = 2
	b.Points[1] = 2 // white occupies ace; black is on bar not on 1
	// Black elsewhere: 5+5+3 = 13 plus 2 on bar = 15. Clear the 1-point blacks.
	b.Points[12] = -5
	b.Points[17] = -5
	b.Points[19] = -3
	p := EstimateProbs(&b)
	assertProbsValid(t, p)
	if p.Gammon < 0.25 {
		t.Fatalf("closeout G=%f want substantial", p.Gammon)
	}
	if p.Win < 0.6 {
		t.Fatalf("closeout W=%f", p.Win)
	}
}

func TestOpening31Vs21Win(t *testing.T) {
	roll := func(d1, d2 int8) Probs {
		b := NewStartingBoard()
		b.Turn = White
		b.SetDice(d1, d2)
		p := EstimateProbs(&b)
		assertProbsValid(t, p)
		return p
	}
	p31 := roll(3, 1)
	p21 := roll(2, 1)
	if p31.Win == p21.Win {
		t.Fatalf("opening 31 and 21 share W=%f", p31.Win)
	}
	if p31.Win <= p21.Win {
		t.Fatalf("opening 31 W=%f should beat 21 W=%f", p31.Win, p21.Win)
	}

	black := NewStartingBoard()
	black.Turn = Black
	black.SetDice(3, 1)
	pBlack31 := EstimateProbs(&black)
	assertProbsValid(t, pBlack31)
	if pBlack31.Win >= p31.Win {
		t.Fatalf("Black 31 should lower White W: white31=%f black31=%f", p31.Win, pBlack31.Win)
	}
}

func TestOpponentOffKillsGammon(t *testing.T) {
	b := NewStartingBoard()
	b.OffBlack = 1
	b.Points[12] = -4
	p := EstimateProbs(&b)
	if p.Gammon != 0 {
		t.Fatalf("G=%f with a checker already off", p.Gammon)
	}
}

func assertProbsValid(t *testing.T, p Probs) {
	t.Helper()
	if p.Win < 0 || p.Win > 1 {
		t.Fatalf("W out of range %+v", p)
	}
	if p.Gammon > p.Win+1e-12 || p.Bg > p.Gammon+1e-12 {
		t.Fatalf("G/BG inconsistent %+v", p)
	}
	if p.LoseGammon > p.Lose()+1e-12 || p.LoseBg > p.LoseGammon+1e-12 {
		t.Fatalf("g/bg inconsistent %+v", p)
	}
}
