package bg

import "fmt"

// Match equity is computed, not copied from a published table.
//
// One fixed gammon rate: given that a player wins the game, the chance it
// is a gammon. Backgammons are folded into that rate. Each side is treated
// as winning the game with probability 1/2.
//
// Post-Crawford (opponent is 1-away, cube live): the trailer doubles to 2,
// so a single scores 2 and a gammon scores 4. That is Norman Zadeh's
// recursion. The leader's free drop is then taken out: 1.5% at 2-away and
// 0.4% at 4-away.
//
// The 1-away row is the Crawford game (cube dead, stake 1). A win by a
// single or a gammon moves into the post-Crawford table. Every other score
// uses the same 1/2 and gammon rate, one point at a time, and stops when
// it reaches that Crawford row.

const (
	// MaxMatchLength is the MET table size (25-away). Longer matches are rejected
	// so metPre never clips.
	MaxMatchLength = 25
	metN           = MaxMatchLength
	metGammon      = 0.25
	metFreeDrop2   = 0.015
	metFreeDrop4   = 0.004
)

var (
	metTable        [metN][metN]float64
	metPostCrawford [metN]float64
)

func init() { buildMatchEquity() }

// ValidMatchLength reports whether n is money (0) or a match the MET can score (1–25).
func ValidMatchLength(n int) error {
	if n < 0 || n > MaxMatchLength {
		return fmt.Errorf("matchLength must be 0 or 1–25")
	}
	return nil
}

func buildMatchEquity() {
	for i := 0; i < metN; i++ {
		gam, single := 1.0, 1.0
		if i-4 >= 0 {
			gam = metPostCrawford[i-4]
		}
		if i-2 >= 0 {
			single = metPostCrawford[i-2]
		}
		metPostCrawford[i] = metGammon*0.5*gam + (1-metGammon)*0.5*single
		switch i {
		case 1:
			metPostCrawford[i] -= metFreeDrop2
		case 3:
			metPostCrawford[i] -= metFreeDrop4
		}
	}

	// Index 0 is 1-away. metTable[i][0] is the player who needs i+1
	// during the Crawford game.
	for i := 0; i < metN; i++ {
		gam, single := 1.0, 1.0
		if i-2 >= 0 {
			gam = metPostCrawford[i-2]
		}
		if i-1 >= 0 {
			single = metPostCrawford[i-1]
		}
		metTable[i][0] = metGammon*0.5*gam + (1-metGammon)*0.5*single
		metTable[0][i] = 1 - metTable[i][0]
	}

	for sum := 2; sum <= 2*(metN-1); sum++ {
		for i := 1; i < metN; i++ {
			j := sum - i
			if j < 1 || j >= metN {
				continue
			}
			win := (1-metGammon)*0.5*metCell(i-1, j) + metGammon*0.5*metCell(i-2, j)
			lose := (1-metGammon)*0.5*metCell(i, j-1) + metGammon*0.5*metCell(i, j-2)
			metTable[i][j] = win + lose
		}
	}
}

// metCell reads a 0-based away index. A negative index means that side
// has already won the match.
func metCell(i, j int) float64 {
	if i < 0 {
		return 1
	}
	if j < 0 {
		return 0
	}
	return metTable[i][j]
}

func metPre(pAway, oAway int) float64 {
	if pAway <= 0 {
		return 1
	}
	if oAway <= 0 {
		return 0
	}
	if pAway > metN {
		pAway = metN
	}
	if oAway > metN {
		oAway = metN
	}
	return metTable[pAway-1][oAway-1]
}

// metPost is the match-winning chance when the coming game is post-Crawford.
// One side is 1-away. Any other score uses the ordinary table.
func metPost(pAway, oAway int) float64 {
	switch {
	case pAway <= 1 && oAway <= 1:
		return 0.5
	case pAway <= 1:
		return 1 - postAway(oAway)
	case oAway <= 1:
		return postAway(pAway)
	default:
		return metPre(pAway, oAway)
	}
}

func postAway(away int) float64 {
	if away <= 1 {
		return metPostCrawford[0]
	}
	i := away - 1
	if i >= len(metPostCrawford) {
		i = len(metPostCrawford) - 1
	}
	return metPostCrawford[i]
}
