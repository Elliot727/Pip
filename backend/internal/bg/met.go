package bg

import "fmt"

// Match equity for 1-away through 15-away is Kit Woolsey's published table
// (Woolsey-Heinrich, How to Play Tournament Backgammon, 1993). The homemade
// generator — 50/50 wins, a fixed gammon rate, Zadeh post-Crawford, two
// free-drop fudges — has no cube leverage. Sweeping those knobs still
// leaves a 6–7% gap versus Woolsey, so the published 15×15 is the table
// and the generator only fills 16-away through 25-away from those cells.
//
// Post-Crawford (opponent is 1-away, cube live) stays Norman Zadeh's
// recursion: the trailer doubles to 2, a single scores 2 and a gammon
// scores 4. The leader's free drop is then taken out: 1.5% at 2-away
// and 0.4% at 4-away. That already sits on Woolsey's published
// post-Crawford conversion (about 30% at 3-away and 4-away).
//
// Kit Woolsey, "The Match Equity Table":
// https://bkgm.com/articles/Woolsey/TheMatchEquityTable/

const (
	// MaxMatchLength is the MET table size (25-away). Longer matches are rejected
	// so metPre never clips.
	MaxMatchLength = 25
	metN           = MaxMatchLength
	woolseyN       = 15
	metGammon      = 0.25
	metFreeDrop2   = 0.015
	metFreeDrop4   = 0.004
)

// woolseyHeinrich is Black's match-winning chance in percent when Black
// is (row+1)-away and White is (col+1)-away. The 1-away row and column
// are the Crawford game. Diagonal is 50 by construction.
var woolseyHeinrich = [woolseyN][woolseyN]uint8{
	{50, 70, 75, 83, 85, 90, 91, 94, 95, 97, 97, 98, 98, 99, 99},
	{30, 50, 60, 68, 75, 81, 85, 88, 91, 93, 94, 95, 96, 97, 98},
	{25, 40, 50, 59, 66, 71, 76, 80, 84, 87, 90, 92, 94, 95, 96},
	{17, 32, 41, 50, 58, 64, 70, 75, 79, 83, 86, 88, 90, 92, 93},
	{15, 25, 34, 42, 50, 57, 63, 68, 73, 77, 81, 84, 87, 89, 90},
	{10, 19, 29, 36, 43, 50, 56, 62, 67, 72, 76, 79, 82, 85, 87},
	{9, 15, 24, 30, 37, 44, 50, 56, 61, 66, 70, 74, 78, 81, 84},
	{6, 12, 20, 25, 32, 38, 44, 50, 55, 60, 65, 69, 73, 77, 80},
	{5, 9, 16, 21, 27, 33, 39, 45, 50, 55, 60, 64, 68, 72, 76},
	{3, 7, 13, 17, 23, 28, 34, 40, 45, 50, 55, 60, 64, 68, 71},
	{3, 6, 10, 14, 19, 24, 30, 35, 40, 45, 50, 55, 59, 63, 67},
	{2, 5, 8, 12, 16, 21, 26, 31, 36, 40, 45, 50, 54, 58, 62},
	{2, 4, 6, 10, 13, 18, 22, 27, 32, 36, 41, 46, 50, 54, 58},
	{1, 3, 5, 8, 11, 15, 19, 23, 28, 32, 37, 42, 46, 50, 54},
	{1, 2, 4, 7, 10, 13, 16, 20, 24, 29, 33, 38, 42, 46, 50},
}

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

	for i := 0; i < woolseyN; i++ {
		for j := 0; j < woolseyN; j++ {
			metTable[i][j] = float64(woolseyHeinrich[i][j]) / 100
		}
	}

	// Index 0 is 1-away. Beyond Woolsey the Crawford row is still Zadeh:
	// a win (single or gammon) moves into the post-Crawford table.
	for i := woolseyN; i < metN; i++ {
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
			if i < woolseyN && j < woolseyN {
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
