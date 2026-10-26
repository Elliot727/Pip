package bg

import (
	"strconv"
	"testing"
)

func applyAndScore(b Board, plays []Play) (float64, Board) {
	nb := b.Clone()
	nb.ApplyMoveForced(Move{Plays: plays})
	return Evaluate(&nb), nb
}

func openingBoard(d1, d2 int8) Board {
	b := NewStartingBoard()
	b.Turn = White
	b.SetDice(d1, d2)
	return b
}

func TestStartingEquityIsNeutral(t *testing.T) {
	b := NewStartingBoard()
	eq := Equity(&b)
	if eq > 0.02 || eq < -0.02 {
		t.Fatalf("starting equity %f, want ~0", eq)
	}
}

func TestOpeningBookBeatsHowlers(t *testing.T) {
	cases := []struct {
		d1, d2 int8
		name   string
		book   []Play
		howler []Play
	}{
		{6, 3, "63 run vs dump 13/4", []Play{{24, 18}, {13, 10}}, []Play{{13, 7}, {7, 4}}},
		{6, 3, "63 run vs slot 2", []Play{{24, 18}, {13, 10}}, []Play{{8, 2}, {13, 10}}},
		{6, 5, "65 run vs dump 13/2", []Play{{24, 18}, {18, 13}}, []Play{{13, 8}, {8, 2}}},
		{6, 4, "64 run vs make 2-point", []Play{{24, 18}, {13, 9}}, []Play{{8, 2}, {6, 2}}},
		{6, 2, "62 run vs dump 13/5", []Play{{24, 18}, {13, 11}}, []Play{{13, 7}, {7, 5}}},
		{6, 1, "61 bar vs dump", []Play{{13, 7}, {8, 7}}, []Play{{8, 2}, {6, 5}}},
		{5, 4, "54 split vs dump 13/4", []Play{{24, 20}, {13, 8}}, []Play{{13, 8}, {8, 4}}},
		{5, 3, "53 make 3 vs two down", []Play{{8, 3}, {6, 3}}, []Play{{13, 8}, {13, 10}}},
		{4, 2, "42 make 4 vs two down", []Play{{8, 4}, {6, 4}}, []Play{{13, 9}, {13, 11}}},
		{3, 1, "31 make 5 vs 13/10 6/5", []Play{{8, 5}, {6, 5}}, []Play{{13, 10}, {6, 5}}},
		{3, 2, "32 split vs dump", []Play{{24, 21}, {13, 11}}, []Play{{6, 3}, {13, 11}}},
		{2, 1, "21 slot vs 13/10", []Play{{13, 11}, {6, 5}}, []Play{{13, 11}, {11, 10}}},
		{5, 1, "51 split vs 13/8 6/5", []Play{{24, 23}, {13, 8}}, []Play{{13, 8}, {6, 5}}},
		{5, 2, "52 two down vs stack 6", []Play{{13, 8}, {13, 11}}, []Play{{13, 8}, {8, 6}}},
		{4, 3, "43 split vs stack 6", []Play{{24, 21}, {13, 9}}, []Play{{13, 9}, {9, 6}}},
		{4, 1, "41 split vs 13/9 9/8", []Play{{24, 23}, {13, 9}}, []Play{{13, 9}, {9, 8}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := openingBoard(tc.d1, tc.d2)
			book, _ := applyAndScore(b, tc.book)
			howl, _ := applyAndScore(b, tc.howler)
			if book <= howl {
				t.Fatalf("book %.3f <= howler %.3f", book, howl)
			}
		})
	}
}

func TestOpeningBookRanksNearTop(t *testing.T) {
	cases := []struct {
		d1, d2 int8
		book   []Play
	}{
		{6, 3, []Play{{24, 18}, {13, 10}}},
		{6, 5, []Play{{24, 18}, {18, 13}}},
		{6, 4, []Play{{24, 18}, {13, 9}}},
		{6, 2, []Play{{24, 18}, {13, 11}}},
		{6, 1, []Play{{13, 7}, {8, 7}}},
		{5, 4, []Play{{24, 20}, {13, 8}}},
		{5, 3, []Play{{8, 3}, {6, 3}}},
		{4, 2, []Play{{8, 4}, {6, 4}}},
		{3, 1, []Play{{8, 5}, {6, 5}}},
		{3, 2, []Play{{24, 21}, {13, 11}}},
		{2, 1, []Play{{13, 11}, {6, 5}}},
		{5, 1, []Play{{24, 23}, {13, 8}}},
		{5, 2, []Play{{13, 8}, {13, 11}}},
		{4, 3, []Play{{24, 21}, {13, 9}}},
		{4, 1, []Play{{24, 23}, {13, 9}}},
	}
	for _, tc := range cases {
		t.Run(moveLabel(tc.book), func(t *testing.T) {
			b := openingBoard(tc.d1, tc.d2)
			ranked := rankedStaticMoves(b)
			if len(ranked) == 0 {
				t.Fatal("no moves")
			}
			want := afterMove(b, Move{Plays: tc.book})
			wantKey := positionKey(&want)
			rank := -1
			for i, c := range ranked {
				got := afterMove(b, c.Move)
				if positionKey(&got) == wantKey {
					rank = i + 1
					break
				}
			}
			if rank < 0 {
				t.Fatalf("book play not legal")
			}
			if rank > 3 {
				t.Fatalf("book play ranked %d (best %s eq=%.3f)", rank, moveLabel(ranked[0].Move.Plays), ranked[0].Equity)
			}
		})
	}
}

func TestGreedyOpening63Runs(t *testing.T) {
	b := openingBoard(6, 3)
	m := ChooseGreedy(b)
	got := afterMove(b, m)
	if got.CheckersOn(18, White) != 1 || got.CheckersOn(10, White) != 1 {
		t.Fatalf("0-ply chose %s, want 24/18 13/10", moveLabel(m.Plays))
	}
}

func TestAnalyzeOpening63PrefersRunning(t *testing.T) {
	b := openingBoard(6, 3)
	played := Move{Plays: []Play{{24, 18}, {13, 10}}}
	got, err := AnalyzeMove(b, played, 5)
	if err != nil {
		t.Fatal(err)
	}
	if got.EquityLoss > 0.02 {
		t.Fatalf("standard 24/18 13/10 loss=%.3f best=%s", got.EquityLoss, moveLabel(got.Candidates[0].Move.Plays))
	}
	best := afterMove(b, got.Candidates[0].Move)
	if best.CheckersOn(4, White) == 1 && best.CheckersOn(24, White) == 2 {
		t.Fatal("analysis still prefers dumping 13/4")
	}
}

func moveLabel(plays []Play) string {
	s := ""
	for i, p := range plays {
		if i > 0 {
			s += " "
		}
		s += strconv.Itoa(int(p.From)) + "/" + strconv.Itoa(int(p.To))
	}
	if s == "" {
		return "pass"
	}
	return s
}
