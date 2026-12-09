package bg

import (
	"strings"
	"testing"
)

func TestParseDifficultyLadder(t *testing.T) {
	cases := []struct {
		in   string
		want Difficulty
	}{
		{"random", DiffRandom},
		{"basic", DiffBasic0},
		{"aggressive", DiffAggressive0},
		{"ply1-narrow", DiffPly1Narrow},
		{"ply1-full", DiffPly1Full},
		{"ply1-plus", DiffPly1Plus},
		{"ply2-narrow", DiffPly2Narrow},
		{"ply2-full", DiffPly2Full},
		{"ply2-standard", DiffPly2Full},
		{"ply2-wide", DiffPly2Wide},
		{"rollout", DiffRollout},
		{"ply3-narrow", DiffPly3Narrow},
		{"ply3-full", DiffPly3Full},
		{"ply4-narrow", DiffPly4Narrow},
		{"ply3-rollout", DiffPly3Rollout},
		// aliases / legacy
		{"hard", DiffPly2Full},
		{"expert", DiffPly2Wide},
		{"easy", DiffRandom},
		{"medium", DiffBasic0},
		{"1", DiffRandom},
		{"10", DiffRollout},
		{"11", DiffPly3Narrow},
		{"14", DiffPly3Rollout},
		{"", DiffPly2Full}, // empty still defaults
		{"ply9", 0},
		{"unknown", 0},
	}
	ids := map[string]bool{}
	for _, id := range DifficultyIDs() {
		ids[id] = true
	}
	if len(ids) != 14 {
		t.Fatalf("DifficultyIDs()=%d want 14", len(ids))
	}
	for _, c := range cases {
		got, err := ParseDifficulty(c.in)
		if c.in == "ply9" || c.in == "unknown" {
			if err == nil {
				t.Errorf("ParseDifficulty(%q) err=nil, want error", c.in)
				continue
			}
			for id := range ids {
				if !strings.Contains(err.Error(), id) {
					t.Errorf("ParseDifficulty(%q) error %q missing %s", c.in, err, id)
				}
			}
			continue
		}
		if err != nil {
			t.Errorf("ParseDifficulty(%q) unexpected err: %v", c.in, err)
			continue
		}
		if got != c.want {
			t.Errorf("ParseDifficulty(%q)=%v want %v", c.in, got, c.want)
		}
		if ids[c.in] && got.String() != c.in {
			t.Errorf("ParseDifficulty(%q) bot id %q", c.in, got.String())
		}
	}
}

func TestLadderChooseLegal(t *testing.T) {
	// Opening position, white to play with a common roll
	b := NewStartingBoard()
	b.Turn = White
	b.SetDice(3, 1)

	legal := b.LegalMoves()
	if len(legal) == 0 {
		t.Fatal("expected legal moves on opening 3-1")
	}
	keys := map[string]bool{}
	for _, m := range legal {
		keys[moveKey(m.Plays)] = true
	}
	// empty pass key also allowed
	keys[moveKey(nil)] = true

	for d := DiffRandom; d <= DiffMax; d++ {
		if d == DiffPly3Rollout {
			continue // same MC path as rollout; 3-ply seed is too slow for this loop
		}
		// -short keeps one deep-rung elsewhere: ply_test covers ply3/4,
		// rollout_test covers DiffRollout. The long suite still walks every rung.
		if testing.Short() && (d.Heavy() || d == DiffRollout) {
			continue
		}
		if d.Heavy() {
			SetCalibrateMode(true)
		}
		bot := Bot{Diff: d}
		m := bot.Choose(b)
		if d.Heavy() {
			SetCalibrateMode(false)
		}
		k := moveKey(m.Plays)
		if !keys[k] {
			t.Errorf("%s chose illegal move key %q plays=%v", d.Label(), k, m.Plays)
		}
	}
}

func TestDifficultyLabels(t *testing.T) {
	for d := DiffRandom; d <= DiffMax; d++ {
		if !d.Valid() {
			t.Errorf("%d should be Valid", d)
		}
		if d.String() == "" || d.Label() == "" {
			t.Errorf("empty string/label for %d", d)
		}
		got, err := ParseDifficulty(d.String())
		if err != nil || got != d {
			t.Errorf("ParseDifficulty(%q)=%v err=%v want %v", d.String(), got, err, d)
		}
	}
}
