package bg

import (
	"math"
	"testing"
)

func TestAnalyzeMoveRanksAndScoresBest(t *testing.T) {
	b := NewStartingBoard()
	b.Turn = White
	b.SetDice(6, 1)
	legal := b.LegalMoves()
	if len(legal) < 2 {
		t.Fatalf("need a decision, got %d moves", len(legal))
	}
	first, err := AnalyzeMove(b, legal[0], 5)
	if err != nil {
		t.Fatal(err)
	}
	best, err := AnalyzeMove(b, first.Candidates[0].Move, 5)
	if err != nil {
		t.Fatal(err)
	}
	if best.EquityLoss > 1e-12 {
		t.Fatalf("best move loss = %f", best.EquityLoss)
	}
	if best.Rank != 1 {
		t.Fatalf("best rank = %d", best.Rank)
	}
	for i := 1; i < len(best.Candidates); i++ {
		if best.Candidates[i].Loss < best.Candidates[i-1].Loss {
			t.Fatal("candidates not ranked")
		}
	}
}

func TestAnalyzeMoveDedupsSamePosition(t *testing.T) {
	b := NewStartingBoard()
	b.Turn = White
	b.SetDice(6, 3)
	got, err := AnalyzeMove(b, Move{Plays: []Play{{24, 18}, {13, 10}}}, 5)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, c := range got.Candidates {
		nb := afterMove(b, c.Move)
		key := positionKey(&nb)
		if seen[key] {
			t.Fatalf("duplicate candidate position for %v", c.Move.Plays)
		}
		seen[key] = true
	}
}

func TestGradeLabelBands(t *testing.T) {
	cases := []struct {
		loss float64
		want string
	}{
		{0, "top"},
		{0.009, "top"},
		{0.015, "good"},
		{0.03, "doubtful"},
		{0.06, "error"},
		{0.12, "blunder"},
	}
	for _, tc := range cases {
		if got := GradeLabel(tc.loss); got != tc.want {
			t.Errorf("GradeLabel(%v)=%q want %q", tc.loss, got, tc.want)
		}
	}
}

func TestAnalyzeMoveIncludesWGB(t *testing.T) {
	b := NewStartingBoard()
	b.Turn = White
	b.SetDice(3, 1)
	got, err := AnalyzeMove(b, Move{Plays: []Play{{8, 5}, {6, 5}}}, 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Candidates) == 0 {
		t.Fatal("no candidates")
	}
	for _, c := range got.Candidates {
		assertProbsValid(t, c.Probs)
		eq := c.Probs.Equity()
		if math.Abs(eq-c.Equity) > 1e-9 {
			t.Fatalf("equity %f != probs.Equity %f", c.Equity, eq)
		}
	}
	if got.PlayedProbs.Win < 0.4 || got.PlayedProbs.Win > 0.7 {
		t.Fatalf("played W=%f", got.PlayedProbs.Win)
	}
}

func TestAnalyzeMoveRejectsIllegal(t *testing.T) {
	b := NewStartingBoard()
	b.Turn = White
	b.SetDice(3, 1)
	if _, err := AnalyzeMove(b, Move{Plays: []Play{{From: 24, To: 1}}}, 5); err == nil {
		t.Fatal("expected error")
	}
}
