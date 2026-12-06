package bg

import (
	"fmt"
	"math/rand/v2"
	"strings"
)

// Difficulty is the bot ladder (1 = weakest … DiffMax = strongest).
type Difficulty int

const (
	DiffRandom      Difficulty = 1  // pure random
	DiffBasic0      Difficulty = 2  // 0-ply basic eval
	DiffAggressive0 Difficulty = 3  // 0-ply aggressive
	DiffPly1Narrow  Difficulty = 4  // 1-ply top few
	DiffPly1Full    Difficulty = 5  // 1-ply all moves
	DiffPly1Plus    Difficulty = 6  // 1-ply + full eval
	DiffPly2Narrow  Difficulty = 7  // 2-ply narrow
	DiffPly2Full    Difficulty = 8  // 2-ply standard (legacy id: ply2-full)
	DiffPly2Wide    Difficulty = 9  // 2-ply wide
	DiffRollout     Difficulty = 10 // 2-ply + Monte Carlo
	DiffPly3Narrow  Difficulty = 11 // 3-ply narrow
	DiffPly3Full    Difficulty = 12 // 3-ply standard
	DiffPly4Narrow  Difficulty = 13 // 4-ply narrow (static last leaf)
	DiffPly3Rollout Difficulty = 14 // 3-ply + Monte Carlo
	DiffMax         Difficulty = DiffPly3Rollout
)

// DifficultyIDs lists the canonical ladder ids, weakest to strongest.
func DifficultyIDs() []string {
	ids := make([]string, 0, int(DiffMax))
	for d := DiffRandom; d <= DiffMax; d++ {
		ids = append(ids, d.String())
	}
	return ids
}

// ParseDifficulty accepts ladder ids, aliases, and legacy names.
// An empty string is the default bot (ply2-full). Any other unknown value is an error.
func ParseDifficulty(s string) (Difficulty, error) {
	if s == "" {
		return DiffPly2Full, nil
	}
	switch s {
	case "random", "1", "r1":
		return DiffRandom, nil
	case "basic", "basic0", "0ply", "2", "r2":
		return DiffBasic0, nil
	case "aggressive", "agg", "3", "r3":
		return DiffAggressive0, nil
	case "ply1-narrow", "n1", "1ply-narrow", "4", "r4":
		return DiffPly1Narrow, nil
	case "ply1-full", "f1", "1ply", "5", "r5":
		return DiffPly1Full, nil
	case "ply1-plus", "plus1", "1ply-plus", "6", "r6":
		return DiffPly1Plus, nil
	case "ply2-narrow", "n2", "7", "r7":
		return DiffPly2Narrow, nil
	case "ply2-full", "ply2-standard", "standard", "s2", "f2", "hard", "8", "r8":
		return DiffPly2Full, nil
	case "ply2-wide", "w2", "expert", "wide", "9", "r9":
		return DiffPly2Wide, nil
	case "rollout", "roll", "mc", "10", "r10":
		return DiffRollout, nil
	case "ply3-narrow", "n3", "11", "r11":
		return DiffPly3Narrow, nil
	case "ply3-full", "ply3-standard", "s3", "f3", "12", "r12":
		return DiffPly3Full, nil
	case "ply4-narrow", "n4", "ply4", "13", "r13":
		return DiffPly4Narrow, nil
	case "ply3-rollout", "roll3", "14", "r14":
		return DiffPly3Rollout, nil
	// legacy
	case "easy":
		return DiffRandom, nil
	case "medium":
		return DiffBasic0, nil
	default:
		return 0, fmt.Errorf("unknown difficulty %q (valid: %s)", s, strings.Join(DifficultyIDs(), ", "))
	}
}

func (d Difficulty) String() string {
	switch d {
	case DiffRandom:
		return "random"
	case DiffBasic0:
		return "basic"
	case DiffAggressive0:
		return "aggressive"
	case DiffPly1Narrow:
		return "ply1-narrow"
	case DiffPly1Full:
		return "ply1-full"
	case DiffPly1Plus:
		return "ply1-plus"
	case DiffPly2Narrow:
		return "ply2-narrow"
	case DiffPly2Full:
		return "ply2-full"
	case DiffPly2Wide:
		return "ply2-wide"
	case DiffRollout:
		return "rollout"
	case DiffPly3Narrow:
		return "ply3-narrow"
	case DiffPly3Full:
		return "ply3-full"
	case DiffPly4Narrow:
		return "ply4-narrow"
	case DiffPly3Rollout:
		return "ply3-rollout"
	default:
		return "ply2-full"
	}
}

func (d Difficulty) Label() string {
	switch d {
	case DiffRandom:
		return "1. Random"
	case DiffBasic0:
		return "2. 0-Ply Basic"
	case DiffAggressive0:
		return "3. 0-Ply Aggressive"
	case DiffPly1Narrow:
		return "4. 1-Ply Narrow"
	case DiffPly1Full:
		return "5. 1-Ply Full"
	case DiffPly1Plus:
		return "6. 1-Ply + Eval"
	case DiffPly2Narrow:
		return "7. 2-Ply Narrow"
	case DiffPly2Full:
		return "8. 2-Ply Standard"
	case DiffPly2Wide:
		return "9. 2-Ply Wide"
	case DiffRollout:
		return "10. 2-Ply + Rollout"
	case DiffPly3Narrow:
		return "11. 3-Ply Narrow"
	case DiffPly3Full:
		return "12. 3-Ply Standard"
	case DiffPly4Narrow:
		return "13. 4-Ply Narrow"
	case DiffPly3Rollout:
		return "14. 3-Ply + Rollout"
	default:
		return "8. 2-Ply Standard"
	}
}

func (d Difficulty) Valid() bool {
	return d >= DiffRandom && d <= DiffMax
}

// Heavy is true for 3-ply and above (slow enough that tests should use CalibrateMode).
func (d Difficulty) Heavy() bool {
	return d >= DiffPly3Narrow
}

// Style is an eval mix on a ladder bot. It does not add bots.
type Style int

const (
	StyleStandard Style = iota
	StylePrime
	StyleRace
	StyleContact
)

// ParseStyle accepts standard (default), prime, race, and contact.
func ParseStyle(s string) (Style, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "standard", "default":
		return StyleStandard, nil
	case "prime":
		return StylePrime, nil
	case "race":
		return StyleRace, nil
	case "contact":
		return StyleContact, nil
	default:
		return 0, fmt.Errorf("unknown style %q (valid: standard, prime, race, contact)", s)
	}
}

func (s Style) String() string {
	switch s {
	case StylePrime:
		return "prime"
	case StyleRace:
		return "race"
	case StyleContact:
		return "contact"
	default:
		return "standard"
	}
}

// Bot is a ladder player. Style mixes the leaf eval; Diff is still the search.
type Bot struct {
	Diff  Difficulty
	Style Style
}

func (b Bot) leaf(base evalFn) evalFn {
	if b.Style == StyleStandard {
		return base
	}
	return func(board *Board) float64 {
		return EvaluateStyled(board, b.Style)
	}
}

func (b Bot) Name() string { return b.Diff.Label() }

func (b Bot) Choose(board Board) Move {
	return b.choose(board, nil)
}

// choose uses rng only for calibration-only deterministic Random/Rollout play.
// A nil rng preserves the normal live global-random behaviour.
func (b Bot) choose(board Board, rng *rand.Rand) Move {
	// Levels 7–9 use the genuinely deeper path:
	// root move → opponent roll/best reply → our roll/best reply → evaluation.
	// Their beams increase strictly Narrow < Standard < Wide. The stable
	// "ply2-full" id remains as a compatibility alias for Standard.
	fast := CalibrateMode()
	basic := b.leaf(EvaluateBasic)
	agg := b.leaf(EvaluateAggressive)
	full := b.leaf(evaluateFull)
	switch b.Diff {
	case DiffRandom:
		return chooseRandom(board, rng)
	case DiffBasic0:
		return choose0Ply(board, basic, 0)
	case DiffAggressive0:
		return choose0Ply(board, agg, 0)
	case DiffPly1Narrow:
		return choose1Ply(board, 6, basic)
	case DiffPly1Full:
		return choose1Ply(board, 0, basic)
	case DiffPly1Plus:
		return choose1Ply(board, 0, full)
	case DiffPly2Narrow:
		if fast {
			return choose2PlyDeep(board, 2, 2, full)
		}
		return choose2PlyDeep(board, 3, 2, full)
	case DiffPly2Full:
		if fast {
			return choose2PlyDeep(board, 3, 2, full)
		}
		return choose2PlyDeep(board, 4, 3, full)
	case DiffPly2Wide:
		if fast {
			return choose2PlyDeep(board, 4, 2, full)
		}
		return choose2PlyDeep(board, 6, 4, full)
	case DiffRollout:
		// Heavy overnight Rollout: 3× pure 2-ply seeds + deep MC (~11h full calib).
		// candCap, oppCap, topK, nRollouts, maxPlies
		if fast {
			return choose2PlyRollout(board, 12, 9, 6, 100, 45, rng)
		}
		return choose2PlyRollout(board, 16, 12, 8, 240, 50, rng)
	case DiffPly3Narrow:
		if fast {
			return choose3Ply(board, 2, 2, 1, full)
		}
		return choose3Ply(board, 3, 2, 2, full)
	case DiffPly3Full:
		if fast {
			return choose3Ply(board, 2, 2, 2, full)
		}
		return choose3Ply(board, 4, 3, 2, full)
	case DiffPly4Narrow:
		if fast {
			return choose4Ply(board, 2, 2, 1, 1, full)
		}
		return choose4Ply(board, 2, 2, 2, 2, full)
	case DiffPly3Rollout:
		// 3-ply seed + 2-ply seeds + MC. Calib skips the 3-ply seed.
		if fast {
			return choose2PlyRollout(board, 10, 8, 4, 80, 40, rng)
		}
		return choose3PlyRollout(board, 3, 2, 2, 4, 320, 50, rng)
	default:
		return choose2PlyDeep(board, 4, 3, full)
	}
}
