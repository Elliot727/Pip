package bg

import "testing"

func TestPlaySpectatorMatch(t *testing.T) {
	got := PlaySpectatorMatch(Bot{Diff: DiffRandom}, Bot{Diff: DiffRandom})
	if got.WhiteName != DiffRandom.Label() || got.BlackName != DiffRandom.Label() {
		t.Fatalf("names %q %q", got.WhiteName, got.BlackName)
	}
	if got.Winner != White.String() && got.Winner != Black.String() {
		t.Fatalf("winner %q", got.Winner)
	}
	if len(got.Frames) == 0 {
		t.Fatal("no frames")
	}
	for i, f := range got.Frames {
		if f.Side != White.String() && f.Side != Black.String() {
			t.Fatalf("frame %d side %q", i, f.Side)
		}
		if f.Dice[0] < 1 || f.Dice[0] > 6 || f.Dice[1] < 1 || f.Dice[1] > 6 {
			t.Fatalf("frame %d dice %v", i, f.Dice)
		}
	}
}

func TestPlayMatchTerminates(t *testing.T) {
	// Random vs random should finish quickly
	for i := 0; i < 5; i++ {
		w, plies := PlayMatch(Bot{Diff: DiffRandom}, Bot{Diff: DiffRandom})
		if w != White && w != Black {
			t.Fatalf("no winner after %d plies", plies)
		}
		if plies <= 0 {
			t.Fatal("expected some plies")
		}
	}
}

func TestPlayMatchSeededIsDeterministic(t *testing.T) {
	w1, p1 := PlayMatchSeeded(Bot{Diff: DiffRandom}, Bot{Diff: DiffBasic0}, 1234, 5678)
	w2, p2 := PlayMatchSeeded(Bot{Diff: DiffRandom}, Bot{Diff: DiffBasic0}, 1234, 5678)
	if w1 != w2 || p1 != p2 {
		t.Fatalf("same seeds differed: (%v,%d) vs (%v,%d)", w1, p1, w2, p2)
	}
}

func TestPlayMatchCubefulTerminates(t *testing.T) {
	for i := 0; i < 3; i++ {
		r := PlayMatchSeededOpts(Bot{Diff: DiffRandom}, Bot{Diff: DiffRandom}, uint64(1000+i), uint64(2000+i), PlayOpts{Cube: true})
		if r.Winner != White && r.Winner != Black {
			t.Fatalf("no winner after %d plies", r.Plies)
		}
		if len(r.Games) != 1 || r.Games[0] != r.Winner {
			t.Fatalf("money games %+v winner %v", r.Games, r.Winner)
		}
		if r.ScoreWhite+r.ScoreBlack < 1 {
			t.Fatalf("no points scored: %+v", r)
		}
	}
}

func TestPlayMatchOnePointCrawford(t *testing.T) {
	r := PlayMatchSeededOpts(Bot{Diff: DiffRandom}, Bot{Diff: DiffRandom}, 11, 22, PlayOpts{MatchLength: 1})
	if r.Winner != White && r.Winner != Black {
		t.Fatalf("winner %v", r.Winner)
	}
	if len(r.Games) != 1 {
		t.Fatalf("1-point match played %d games: %+v", len(r.Games), r)
	}
	if r.ScoreWhite+r.ScoreBlack < 1 {
		t.Fatalf("no match points: %+v", r)
	}
	if (r.Winner == White && r.ScoreWhite < 1) || (r.Winner == Black && r.ScoreBlack < 1) {
		t.Fatalf("winner does not lead: %+v", r)
	}
}

func TestPlayMatchSevenPointSmoke(t *testing.T) {
	r := PlayMatchSeededOpts(Bot{Diff: DiffRandom}, Bot{Diff: DiffRandom}, 7, 14, PlayOpts{MatchLength: 7})
	if r.Winner != White && r.Winner != Black {
		t.Fatalf("winner %v", r.Winner)
	}
	if len(r.Games) == 0 {
		t.Fatal("no games in 7-point match")
	}
	if r.ScoreWhite < 7 && r.ScoreBlack < 7 {
		t.Fatalf("match did not reach 7: %d–%d", r.ScoreWhite, r.ScoreBlack)
	}
	if r.Winner == White && r.ScoreWhite < r.ScoreBlack {
		t.Fatalf("white won with %d–%d", r.ScoreWhite, r.ScoreBlack)
	}
	if r.Winner == Black && r.ScoreBlack < r.ScoreWhite {
		t.Fatalf("black won with %d–%d", r.ScoreWhite, r.ScoreBlack)
	}
}

func TestPlayMatchSeededOptsIsDeterministic(t *testing.T) {
	opts := PlayOpts{Cube: true, MatchLength: 3}
	a := PlayMatchSeededOpts(Bot{Diff: DiffRandom}, Bot{Diff: DiffBasic0}, 4242, 99, opts)
	b := PlayMatchSeededOpts(Bot{Diff: DiffRandom}, Bot{Diff: DiffBasic0}, 4242, 99, opts)
	if a.Winner != b.Winner || a.Plies != b.Plies || a.ScoreWhite != b.ScoreWhite || a.ScoreBlack != b.ScoreBlack {
		t.Fatalf("same seeds differed: %+v vs %+v", a, b)
	}
	if len(a.Games) != len(b.Games) {
		t.Fatalf("games %v vs %v", a.Games, b.Games)
	}
	for i := range a.Games {
		if a.Games[i] != b.Games[i] {
			t.Fatalf("game %d %v vs %v", i, a.Games[i], b.Games[i])
		}
	}
}

func TestPlayMatchStrongerUsuallyWins(t *testing.T) {
	// Basic should beat random most of the time over a sample
	wins := 0
	const n = 40
	for i := 0; i < n; i++ {
		// Strong as white half the time
		var w Color
		if i%2 == 0 {
			w, _ = PlayMatch(Bot{Diff: DiffBasic0}, Bot{Diff: DiffRandom})
			if w == White {
				wins++
			}
		} else {
			w, _ = PlayMatch(Bot{Diff: DiffRandom}, Bot{Diff: DiffBasic0})
			if w == Black {
				wins++
			}
		}
	}
	// Expect >60% for basic over random
	if wins < n*6/10 {
		t.Fatalf("basic won only %d/%d vs random (expected majority)", wins, n)
	}
}
