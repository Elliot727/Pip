package rating

import (
	"fmt"

	"github.com/Elliot727/pip-backend/internal/bg"
)

const HumanID = "human"

// BotID returns the stable rating id for a ladder bot.
func BotID(d bg.Difficulty) string {
	return "bot:" + d.String()
}

// BotIDs returns rating ids for every ladder bot.
func BotIDs() []string {
	out := make([]string, 0, int(bg.DiffMax))
	for d := bg.DiffRandom; d <= bg.DiffMax; d++ {
		out = append(out, BotID(d))
	}
	return out
}

// SeedRating is a prior before calibration (ladder order).
// Bots use ladder_calibrated.json when that id is present.
func SeedRating(id string) Rating {
	if id == HumanID {
		return Rating{R: 1500, RD: 350, Vol: DefaultVolatility}
	}
	if p, ok := priorForID(id); ok {
		return p
	}
	// bot:xxx fallback if the shipped file has no row for this id.
	priors := map[string]float64{
		BotID(bg.DiffRandom):      700,
		BotID(bg.DiffBasic0):      950,
		BotID(bg.DiffAggressive0): 1000,
		BotID(bg.DiffPly1Narrow):  1200,
		BotID(bg.DiffPly1Full):    1350,
		BotID(bg.DiffPly1Plus):    1500,
		BotID(bg.DiffPly2Narrow):  1650,
		BotID(bg.DiffPly2Full):    1800,
		BotID(bg.DiffPly2Wide):    1920,
		BotID(bg.DiffRollout):     2050,
		BotID(bg.DiffPly3Narrow):  2150,
		BotID(bg.DiffPly3Full):    2250,
		BotID(bg.DiffPly4Narrow):  2350,
		BotID(bg.DiffPly3Rollout): 2500,
	}
	if r, ok := priors[id]; ok {
		// Bots start with tighter RD than a brand-new human (we know the ladder).
		return Rating{R: r, RD: 80, Vol: DefaultVolatility}
	}
	return Default()
}

// NameForID returns a display name.
func NameForID(id string) string {
	if id == HumanID {
		return "You"
	}
	if d, ok := DiffFromBotID(id); ok {
		return d.Label()
	}
	return id
}

// KindForID returns "human" or "bot".
func KindForID(id string) string {
	if id == HumanID {
		return "human"
	}
	return "bot"
}

// BotLevelForID returns 0 for human, 1–DiffMax for bots.
func BotLevelForID(id string) int {
	if d, ok := DiffFromBotID(id); ok {
		return int(d)
	}
	return 0
}

// DiffFromBotID parses bot:xxx → Difficulty; ok=false if not a known bot id.
func DiffFromBotID(id string) (bg.Difficulty, bool) {
	if len(id) > 4 && id[:4] == "bot:" {
		d, err := bg.ParseDifficulty(id[4:])
		if err != nil {
			return 0, false
		}
		return d, true
	}
	return 0, false
}

// PairKey orders two player ids for pair_stats primary key.
func PairKey(a, b string) (lo, hi string) {
	if a > b {
		return b, a
	}
	return a, b
}

// DescribeGamesPerPair documents default volumes.
func DescribeGamesPerPair(base int, includeRollout bool) string {
	return fmt.Sprintf(
		"uncertainty-focused table (scale n=%d, 150=1×): close middle pairs 250–800 · rollout+ 3/4-ply included=%v",
		base, includeRollout,
	)
}

// pairGamesAt150 is the user-specified matchup table at -n 150 (1×).
// Keys are ordered (lo, hi) by Difficulty value so each unordered pair appears once.
var pairGamesAt150 = map[[2]bg.Difficulty]int{
	// Bottom anchor and Random links. Random↔Rollout appears only here once.
	{bg.DiffRandom, bg.DiffBasic0}:      150,
	{bg.DiffRandom, bg.DiffAggressive0}: 150,
	{bg.DiffRandom, bg.DiffPly1Narrow}:  100,
	{bg.DiffRandom, bg.DiffPly1Full}:    100,
	{bg.DiffRandom, bg.DiffPly1Plus}:    100,
	{bg.DiffRandom, bg.DiffPly2Narrow}:  50,
	{bg.DiffRandom, bg.DiffPly2Full}:    50,
	{bg.DiffRandom, bg.DiffPly2Wide}:    50,
	{bg.DiffRandom, bg.DiffRollout}:     50,

	// 0-ply internal and links upward.
	{bg.DiffBasic0, bg.DiffAggressive0}:     200,
	{bg.DiffBasic0, bg.DiffPly1Narrow}:      200,
	{bg.DiffBasic0, bg.DiffPly1Full}:        200,
	{bg.DiffBasic0, bg.DiffPly1Plus}:        200,
	{bg.DiffBasic0, bg.DiffPly2Narrow}:      100,
	{bg.DiffBasic0, bg.DiffPly2Full}:        100,
	{bg.DiffBasic0, bg.DiffPly2Wide}:        100,
	{bg.DiffBasic0, bg.DiffRollout}:         100,
	{bg.DiffAggressive0, bg.DiffPly1Narrow}: 200,
	{bg.DiffAggressive0, bg.DiffPly1Full}:   200,
	{bg.DiffAggressive0, bg.DiffPly1Plus}:   200,
	{bg.DiffAggressive0, bg.DiffPly2Narrow}: 100,
	{bg.DiffAggressive0, bg.DiffPly2Full}:   100,
	{bg.DiffAggressive0, bg.DiffPly2Wide}:   100,
	{bg.DiffAggressive0, bg.DiffRollout}:    100,

	// Close 1-ply cluster and its 2-ply matrix.
	{bg.DiffPly1Narrow, bg.DiffPly1Full}:   700,
	{bg.DiffPly1Narrow, bg.DiffPly1Plus}:   600,
	{bg.DiffPly1Narrow, bg.DiffPly2Narrow}: 250,
	{bg.DiffPly1Narrow, bg.DiffPly2Full}:   350,
	{bg.DiffPly1Narrow, bg.DiffPly2Wide}:   450,
	{bg.DiffPly1Narrow, bg.DiffRollout}:    150,
	{bg.DiffPly1Full, bg.DiffPly1Plus}:     700,
	{bg.DiffPly1Full, bg.DiffPly2Narrow}:   300,
	{bg.DiffPly1Full, bg.DiffPly2Full}:     350,
	{bg.DiffPly1Full, bg.DiffPly2Wide}:     450,
	{bg.DiffPly1Full, bg.DiffRollout}:      200,
	{bg.DiffPly1Plus, bg.DiffPly2Narrow}:   300,
	{bg.DiffPly1Plus, bg.DiffPly2Full}:     350,
	{bg.DiffPly1Plus, bg.DiffPly2Wide}:     450,
	{bg.DiffPly1Plus, bg.DiffRollout}:      150,

	// Close 2-ply cluster and rollout challengers.
	{bg.DiffPly2Narrow, bg.DiffPly2Full}: 800,
	{bg.DiffPly2Narrow, bg.DiffPly2Wide}: 500,
	{bg.DiffPly2Narrow, bg.DiffRollout}:  500,
	{bg.DiffPly2Full, bg.DiffPly2Wide}:   700,
	{bg.DiffPly2Full, bg.DiffRollout}:    450,
	{bg.DiffPly2Wide, bg.DiffRollout}:    300,
}

// GamesForPair returns how many calib games to play between two bots.
// Counts are the explicit ladder table at base=150; other -n values scale linearly
// (n=75 ≈ half, n=300 ≈ 2×). Minimum 1 after scaling.
func GamesForPair(a, b bg.Difficulty, base int) int {
	if a == b {
		return 0
	}
	if base <= 0 {
		base = 150
	}
	lo, hi := a, b
	if lo > hi {
		lo, hi = hi, lo
	}
	mid, ok := pairGamesAt150[[2]bg.Difficulty{lo, hi}]
	if !ok {
		mid = defaultPairGames(lo, hi)
	}
	n := int(float64(mid)*float64(base)/150.0 + 0.5)
	if n < 1 {
		n = 1
	}
	if n > 2000 {
		n = 2000
	}
	return n
}

// defaultPairGames is the n=150 volume for pairs not in the original 10-bot table
// (3-ply / 4-ply / 3-ply-rollout). Counts are even so colour-swapped games pair up.
func defaultPairGames(lo, hi bg.Difficulty) int {
	if lo > hi {
		lo, hi = hi, lo
	}
	switch {
	case lo <= bg.DiffAggressive0:
		return 40
	case lo <= bg.DiffPly1Plus:
		if hi >= bg.DiffPly4Narrow {
			return 50
		}
		return 80
	case lo <= bg.DiffPly2Wide:
		if hi >= bg.DiffPly4Narrow {
			return 80
		}
		return 120
	case lo == bg.DiffRollout:
		return 80
	case lo == bg.DiffPly3Narrow && hi == bg.DiffPly3Full:
		return 150
	default:
		return 80
	}
}
