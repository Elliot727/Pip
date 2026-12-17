package main

import (
	"math/rand/v2"
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/quizindex"
	"github.com/Elliot727/pip-backend/internal/testutil"
)

func TestGenerateQuizBank(t *testing.T) {
	const seed = uint64(20261114)
	const coreWant, advancedWant, maxAttempts = 2, 2, 80
	newRNG := func() *rand.Rand {
		return rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	}
	seeds, attempts := generateQuizBank(newRNG(), coreWant, advancedWant, maxAttempts)
	if len(seeds) != coreWant+advancedWant {
		t.Fatalf("seeds %d, want %d (attempts %d)", len(seeds), coreWant+advancedWant, attempts)
	}
	again, _ := generateQuizBank(newRNG(), coreWant, advancedWant, maxAttempts)
	if len(again) != len(seeds) {
		t.Fatalf("second run %d seeds, first %d", len(again), len(seeds))
	}
	for i, seed := range seeds {
		if again[i] != seed {
			t.Fatalf("seed %d changed between runs", i)
		}
		board, err := bg.DecodeXGID(seed.XGID)
		if err != nil {
			t.Fatalf("seed %d: %v", i, err)
		}
		if board.Turn != bg.White {
			t.Fatalf("seed %d turn %s, want white", i, board.Turn)
		}
		if int(board.Dice[0]) != seed.Dice[0] || int(board.Dice[1]) != seed.Dice[1] {
			t.Fatalf("seed %d dice %v, board %v", i, seed.Dice, board.Dice)
		}
		if !keepQuizPosition(board) {
			t.Fatalf("seed %d failed contact/race filter", i)
		}
		if n := len(board.LegalMoves()); n < 2 {
			t.Fatalf("seed %d legal plays %d, want at least 2", i, n)
		}
		ranked := bg.RankedStaticMoves(board)
		if len(ranked) < 2 {
			t.Fatalf("seed %d ranked plays %d, want at least 2", i, len(ranked))
		}
		gap := ranked[1].Loss
		want := ""
		switch {
		case gap >= 0.04:
			want = "core"
		case gap >= 0.005 && gap < 0.04:
			want = "advanced"
		}
		if seed.Tier != want {
			t.Fatalf("seed %d tier %q, gap %v wants %q", i, seed.Tier, gap, want)
		}
	}
}

func TestQuizSeedTierRejectsOneSidedBearOff(t *testing.T) {
	var b bg.Board
	b.Points[6] = 5
	b.Points[5] = 5
	b.Points[4] = 5
	b.Points[12] = -5
	b.Points[19] = -5
	b.Points[24] = -5
	b.Turn = bg.White
	b.SetDice(6, 5)
	if bg.HasContact(&b) {
		t.Fatal("fixture is contact, want a one-sided bear-off")
	}
	if !b.CanBearOff(bg.White) || b.CanBearOff(bg.Black) {
		t.Fatal("fixture should be White bearing off, Black not")
	}
	if keepQuizPosition(b) {
		t.Fatal("one-sided bear-off kept")
	}
	if got := quizSeedTier(b, true, true); got != "" {
		t.Fatalf("tier %q, want reject", got)
	}
}

func TestClassifyEmptySeedquizIdempotent(t *testing.T) {
	database := testutil.OpenDB(t)

	openingXGID := seedBoardXGID(t, map[int]int8{
		24: 2, 13: 5, 8: 3, 6: 5,
		1: -2, 12: -5, 17: -3, 19: -5,
	}, 0, 0, bg.White, 3, 1)
	raceXGID := seedBoardXGID(t, map[int]int8{
		6: 5, 5: 5, 4: 5,
		19: -5, 20: -5, 21: -5,
	}, 0, 0, bg.White, 6, 5)
	taggedSeedXGID := seedBoardXGID(t, map[int]int8{
		6: 5, 5: 5, 4: 5,
		19: -5, 20: -5, 21: -5,
	}, 0, 0, bg.White, 4, 2)
	gnuEmptyXGID := seedBoardXGID(t, map[int]int8{
		24: 2, 13: 5, 8: 3, 6: 5,
		1: -2, 12: -5, 17: -3, 19: -5,
	}, 0, 0, bg.White, 6, 1)
	gnuHoldingXGID := seedBoardXGID(t, map[int]int8{
		24: 2, 13: 5, 8: 3, 6: 5,
		1: -2, 12: -5, 17: -3, 19: -5,
	}, 0, 0, bg.White, 5, 2)

	if err := database.AddCuratedQuizPosition(openingXGID, [2]int{3, 1}, "core"); err != nil {
		t.Fatal(err)
	}
	if err := database.AddCuratedQuizPosition(raceXGID, [2]int{6, 5}, "advanced"); err != nil {
		t.Fatal(err)
	}
	if err := database.AddCuratedQuizPosition(taggedSeedXGID, [2]int{4, 2}, "core"); err != nil {
		t.Fatal(err)
	}
	if err := database.SetQuizPositionFamily(taggedSeedXGID, [2]int{4, 2}, db.QuizFamilyPrime); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ImportQuizPosition(gnuEmptyXGID, [2]int{6, 1}, "core", "", "gnu"); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ImportQuizPosition(gnuHoldingXGID, [2]int{5, 2}, "advanced", db.QuizFamilyHolding, "gnu"); err != nil {
		t.Fatal(err)
	}

	tagged, err := classifyEmptySeedquiz(database)
	if err != nil {
		t.Fatal(err)
	}
	if tagged != 2 {
		t.Fatalf("tagged %d, want 2 empty seedquiz rows", tagged)
	}
	assertFamily(t, database, openingXGID, [2]int{3, 1}, "opening")
	assertFamily(t, database, raceXGID, [2]int{6, 5}, "race")
	assertFamily(t, database, taggedSeedXGID, [2]int{4, 2}, db.QuizFamilyPrime)
	assertFamily(t, database, gnuEmptyXGID, [2]int{6, 1}, "")
	assertFamily(t, database, gnuHoldingXGID, [2]int{5, 2}, db.QuizFamilyHolding)

	again, err := classifyEmptySeedquiz(database)
	if err != nil {
		t.Fatal(err)
	}
	if again != 0 {
		t.Fatalf("second classify tagged %d, want 0", again)
	}
	assertFamily(t, database, openingXGID, [2]int{3, 1}, "opening")
	assertFamily(t, database, raceXGID, [2]int{6, 5}, "race")
	assertFamily(t, database, taggedSeedXGID, [2]int{4, 2}, db.QuizFamilyPrime)
	assertFamily(t, database, gnuEmptyXGID, [2]int{6, 1}, "")
	assertFamily(t, database, gnuHoldingXGID, [2]int{5, 2}, db.QuizFamilyHolding)

	hist, err := bankFamilyHistogram(database)
	if err != nil {
		t.Fatal(err)
	}
	got := formatFamilyHistogram(hist)
	want := "family holding=1 backgame=0 prime=1 blitz=0 race=1 opening=1 untagged=1"
	if got != want {
		t.Fatalf("histogram %q, want %q", got, want)
	}

	if quizindex.ClassifyFamily(mustSeedBoard(t, taggedSeedXGID)) == db.QuizFamilyPrime {
		t.Fatal("tagged seed fixture should not already be a prime, so overwrite protection is tested")
	}
}

func TestClassifyEmptySeedquizSkipsUnclear(t *testing.T) {
	database := testutil.OpenDB(t)
	xgid := seedBoardXGID(t, map[int]int8{
		24: 2, 13: 13,
		19: -15,
	}, 0, 0, bg.White, 2, 1)
	if err := database.AddCuratedQuizPosition(xgid, [2]int{2, 1}, "core"); err != nil {
		t.Fatal(err)
	}
	tagged, err := classifyEmptySeedquiz(database)
	if err != nil {
		t.Fatal(err)
	}
	if tagged != 0 {
		t.Fatalf("tagged %d, want 0 for unclear", tagged)
	}
	assertFamily(t, database, xgid, [2]int{2, 1}, "")
}

func assertFamily(t *testing.T, database *db.DB, xgid string, dice [2]int, want string) {
	t.Helper()
	rows, err := database.ListQuizPositions(db.QuizPositionFilter{IncludeInactive: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		if row.XGID == xgid && row.Dice == dice {
			if row.Family != want {
				t.Fatalf("%s %d-%d family %q, want %q source %s", xgid, dice[0], dice[1], row.Family, want, row.Source)
			}
			return
		}
	}
	t.Fatalf("missing %s %d-%d", xgid, dice[0], dice[1])
}

func seedBoardXGID(t *testing.T, points map[int]int8, barW, barB int8, turn bg.Color, d1, d2 int) string {
	t.Helper()
	var b bg.Board
	b.CubeValue = 1
	b.CubeOwner = bg.CubeCentre
	b.Rules = bg.RuleJacoby
	for p, n := range points {
		b.Points[p] = n
	}
	b.BarWhite = barW
	b.BarBlack = barB
	b.Turn = turn
	b.SetDice(int8(d1), int8(d2))
	if n := b.Count(bg.White); n != 15 {
		t.Fatalf("white checkers %d, want 15", n)
	}
	if n := b.Count(bg.Black); n != 15 {
		t.Fatalf("black checkers %d, want 15", n)
	}
	return bg.EncodeXGID(&b)
}

func mustSeedBoard(t *testing.T, xgid string) bg.Board {
	t.Helper()
	b, err := bg.DecodeXGID(xgid)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
