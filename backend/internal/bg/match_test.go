package bg

import (
	"reflect"
	"testing"
)

func TestPlaySpectatorMatch(t *testing.T) {
	seed := int64(1)
	got := PlaySpectatorMatch(Bot{Diff: DiffRandom}, Bot{Diff: DiffRandom}, SpectatorOpts{Seed: &seed})
	if got.WhiteName != DiffRandom.Label() || got.BlackName != DiffRandom.Label() {
		t.Fatalf("names %q %q", got.WhiteName, got.BlackName)
	}
	if got.Winner != White.String() && got.Winner != Black.String() {
		t.Fatalf("winner %q", got.Winner)
	}
	if got.Seed != seed || got.MatchLength != 0 || got.Crawford {
		t.Fatalf("meta seed %d len %d crawford %v", got.Seed, got.MatchLength, got.Crawford)
	}
	if len(got.Frames) == 0 {
		t.Fatal("no frames")
	}
	for i, f := range got.Frames {
		if f.Side != White.String() && f.Side != Black.String() {
			t.Fatalf("frame %d side %q", i, f.Side)
		}
		if f.CubeValue < 1 || f.CubeValue > CubeMax || f.CubeValue&(f.CubeValue-1) != 0 {
			t.Fatalf("frame %d cube %d", i, f.CubeValue)
		}
		if f.CubeOwner != CubeCentre.String() && f.CubeOwner != White.String() && f.CubeOwner != Black.String() {
			t.Fatalf("frame %d owner %q", i, f.CubeOwner)
		}
		if f.Event == "drop" || f.Event == "double" {
			continue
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

func TestAdvanceMatchCrawfordLatchesPost(t *testing.T) {
	// White reaches 6. Next game is Crawford.
	c, p := advanceMatchCrawford(7, 6, 0, false, false)
	if !c || p {
		t.Fatalf("6–0: crawford=%v post=%v, want Crawford", c, p)
	}
	// Crawford game is a 1-pointer. Match continues 6–1: cube lives again.
	c, p = advanceMatchCrawford(7, 6, 1, true, false)
	if c || !p {
		t.Fatalf("6–1 after Crawford: crawford=%v post=%v, want post-Crawford", c, p)
	}
	c, p = advanceMatchCrawford(7, 6, 5, false, true)
	if c || !p {
		t.Fatalf("6–5: crawford=%v post=%v, want stay post-Crawford", c, p)
	}
	c, p = advanceMatchCrawford(7, 6, 6, false, true)
	if c || !p {
		t.Fatalf("6–6: crawford=%v post=%v, want stay post-Crawford", c, p)
	}
	if !CrawfordNow(7, 6, 1, false) {
		t.Fatal("CrawfordNow(7,6,1,false) is still true; that was the retrigger")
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

func TestSpectateMoney(t *testing.T) {
	seed := int64(42)
	opts := SpectatorOpts{Seed: &seed}
	a := PlaySpectatorMatch(Bot{Diff: DiffRandom}, Bot{Diff: DiffRandom}, opts)
	b := PlaySpectatorMatch(Bot{Diff: DiffRandom}, Bot{Diff: DiffRandom}, opts)
	if a.MatchLength != 0 || a.Crawford || a.Seed != seed {
		t.Fatalf("money meta %+v", a)
	}
	if !reflect.DeepEqual(a.Frames, b.Frames) || a.Winner != b.Winner {
		t.Fatalf("same seed differed\n%+v\n%+v", a, b)
	}
	if len(a.Frames) == 0 {
		t.Fatal("no frames")
	}
	if a.Frames[0].CubeValue != 1 || a.Frames[0].CubeOwner != CubeCentre.String() {
		t.Fatalf("opening cube %+v", a.Frames[0])
	}
}

func TestSpectateMatch(t *testing.T) {
	seed := int64(42)
	seven := PlaySpectatorMatch(Bot{Diff: DiffRandom}, Bot{Diff: DiffRandom}, SpectatorOpts{Seed: &seed, MatchLength: 7})
	if seven.MatchLength != 7 || seven.Crawford {
		t.Fatalf("7-pt meta len %d crawford %v", seven.MatchLength, seven.Crawford)
	}
	if seven.Winner != White.String() && seven.Winner != Black.String() {
		t.Fatalf("winner %q", seven.Winner)
	}
	if len(seven.Frames) == 0 {
		t.Fatal("no frames")
	}
	one := PlaySpectatorMatch(Bot{Diff: DiffRandom}, Bot{Diff: DiffRandom}, SpectatorOpts{Seed: &seed, MatchLength: 1})
	if !one.Crawford || one.MatchLength != 1 {
		t.Fatalf("1-pt meta len %d crawford %v", one.MatchLength, one.Crawford)
	}
	for i, f := range one.Frames {
		if f.CubeValue != 1 || f.CubeOwner != CubeCentre.String() || f.Event == "double" || f.Event == "drop" {
			t.Fatalf("crawford frame %d cube %d owner %q event %q", i, f.CubeValue, f.CubeOwner, f.Event)
		}
	}
	again := PlaySpectatorMatch(Bot{Diff: DiffRandom}, Bot{Diff: DiffRandom}, SpectatorOpts{Seed: &seed, MatchLength: 7})
	if !reflect.DeepEqual(seven.Frames, again.Frames) {
		t.Fatal("7-pt same seed differed")
	}
}
