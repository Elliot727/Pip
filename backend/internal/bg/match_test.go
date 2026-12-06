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
