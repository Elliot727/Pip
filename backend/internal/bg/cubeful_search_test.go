package bg

import (
	"testing"
)

func twoAwayContact(dice [2]int8) Board {
	var b Board
	// White is bearing in; Black has a blot on the ace and 0 off, so a hit
	// is a gammon try and a bear-off is the win-more play.
	b.Points[6] = 4
	b.Points[5] = 3
	b.Points[4] = 3
	b.Points[3] = 3
	b.Points[2] = 2
	b.Points[1] = -1
	b.Points[12] = -5
	b.Points[17] = -5
	b.Points[19] = -4
	b.Turn = White
	b.SetDice(dice[0], dice[1])
	b.MatchLength = 2
	b.CubeValue = 2
	b.CubeOwner = CubeWhite
	return b
}

func TestCubefulDeadCubeEqualsWinProb(t *testing.T) {
	b := twoAwayContact([2]int8{5, 4})
	p := EstimateProbs(&b)
	got := CubefulEquity(&b)
	if diff := abs(got - p.Win); diff > 1e-9 {
		t.Fatalf("2-away/2-away cube 2 equity %v, want win %v", got, p.Win)
	}
}

func TestMoneyCubeOneStaysCubeless(t *testing.T) {
	b := NewStartingBoard()
	b.Turn = White
	b.SetDice(3, 1)
	if useCubeful(&b) {
		t.Fatal("money cube 1 should stay cubeless")
	}
	money := RankedStaticMoves(b)
	b.MatchLength = 2
	b.CubeValue = 2
	b.CubeOwner = CubeWhite
	if !useCubeful(&b) {
		t.Fatal("2-away cube 2 should be cubeful")
	}
	match := RankedStaticMoves(b)
	if len(money) == 0 || len(match) == 0 {
		t.Fatal("no legal moves")
	}
}

func TestCubeful2AwayBestDiffersFromCubeless(t *testing.T) {
	b := twoAwayContact([2]int8{5, 4})
	legal := b.LegalMoves()
	if len(legal) < 2 {
		t.Fatalf("need a choice, got %d moves", len(legal))
	}

	type scored struct {
		m        Move
		cubeless float64
		cubeful  float64
		win      float64
		gammon   float64
	}
	var rows []scored
	for _, m := range legal {
		if len(m.Plays) == 0 {
			continue
		}
		nb := afterMove(b, m)
		pr := EstimateProbs(&nb)
		rows = append(rows, scored{
			m: m, cubeless: pr.Equity(), cubeful: CubefulEquity(&nb),
			win: pr.Win, gammon: pr.Gammon,
		})
	}
	if len(rows) < 2 {
		t.Fatal("need two checker plays")
	}

	bestLess, bestFul := 0, 0
	for i := 1; i < len(rows); i++ {
		if rows[i].cubeless > rows[bestLess].cubeless {
			bestLess = i
		}
		if rows[i].cubeful > rows[bestFul].cubeful {
			bestFul = i
		}
	}
	if sameResult(b, rows[bestLess].m, rows[bestFul].m) {
		for _, r := range rows {
			t.Logf("%+v less %.4f ful %.4f W %.3f G %.3f", r.m.Plays, r.cubeless, r.cubeful, r.win, r.gammon)
		}
		t.Fatalf("cubeful and cubeless agree on %+v (less %.4f ful %.4f W %.3f G %.3f); need a contact split",
			rows[bestLess].m.Plays, rows[bestLess].cubeless, rows[bestLess].cubeful,
			rows[bestLess].win, rows[bestLess].gammon)
	}

	ranked := RankedStaticMoves(b)
	if len(ranked) == 0 {
		t.Fatal("static rank empty")
	}
	if !sameResult(b, ranked[0].Move, rows[bestFul].m) {
		t.Fatalf("static rank %+v, want cubeful best %+v", ranked[0].Move.Plays, rows[bestFul].m.Plays)
	}

	// Beam 1 returns the 0-ply cubeful order without searching further.
	got := choose1Ply(b, 1, evaluateFull)
	if sameResult(b, got, rows[bestLess].m) {
		t.Fatalf("1-ply beam still picked the cubeless best %+v", got.Plays)
	}
	if !sameResult(b, got, rows[bestFul].m) {
		t.Fatalf("1-ply beam %+v, want cubeful best %+v", got.Plays, rows[bestFul].m.Plays)
	}
}
