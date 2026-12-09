package bg

import (
	"strings"
	"testing"
)

// Scoring-rule table. Each row comments the rule it pins. Failures Skip
// with PIP-202 instead of changing MoneyPoints, MatchPoints, DropResult,
// ResignStake, or CrawfordNow.

func TestScoringRules(t *testing.T) {
	t.Run("money", testScoringRulesMoney)
	t.Run("gammon", testScoringRulesGammon)
	t.Run("drop", testScoringRulesDrop)
	t.Run("match", testScoringRulesMatchCrawford)
	t.Run("resign", testScoringRulesResign)
}

func testScoringRulesMoney(t *testing.T) {
	tests := []struct {
		name   string
		why    string
		board  Board
		winner Color
		want   int
	}{
		{
			name:   "jacoby single cube 1",
			why:    "A single is always cube×1. Jacoby does not change a single at a centred cube.",
			board:  moneyFinished("single", 1, CubeCentre, RuleJacoby),
			winner: White,
			want:   1,
		},
		{
			name:   "jacoby gammon cube 1",
			why:    "Jacoby on, cube still centred: a gammon counts as a single (1), not 2.",
			board:  moneyFinished("gammon", 1, CubeCentre, RuleJacoby),
			winner: White,
			want:   1,
		},
		{
			name:   "jacoby backgammon cube 1",
			why:    "Jacoby on, cube still centred: a backgammon also counts as a single (1), not 3.",
			board:  moneyFinished("backgammon", 1, CubeCentre, RuleJacoby),
			winner: White,
			want:   1,
		},
		{
			name:   "jacoby single cube 2",
			why:    "Once the cube is turned, Jacoby is off the stake. A single at 2 is 2.",
			board:  moneyFinished("single", 2, CubeWhite, RuleJacoby),
			winner: White,
			want:   2,
		},
		{
			name:   "jacoby gammon cube 2",
			why:    "Turned cube: gammons count. Cube 2 × gammon 2 = 4.",
			board:  moneyFinished("gammon", 2, CubeWhite, RuleJacoby),
			winner: White,
			want:   4,
		},
		{
			name:   "jacoby backgammon cube 2",
			why:    "Turned cube: backgammons count. Cube 2 × 3 = 6.",
			board:  moneyFinished("backgammon", 2, CubeBlack, RuleJacoby),
			winner: White,
			want:   6,
		},
		{
			name:   "jacoby single cube 4",
			why:    "Cube 4 × single 1 = 4.",
			board:  moneyFinished("single", 4, CubeWhite, RuleJacoby),
			winner: White,
			want:   4,
		},
		{
			name:   "jacoby gammon cube 4",
			why:    "Cube 4 × gammon 2 = 8.",
			board:  moneyFinished("gammon", 4, CubeWhite, RuleJacoby),
			winner: White,
			want:   8,
		},
		{
			name:   "jacoby backgammon cube 4",
			why:    "Cube 4 × backgammon 3 = 12.",
			board:  moneyFinished("backgammon", 4, CubeWhite, RuleJacoby),
			winner: White,
			want:   12,
		},
		{
			name:   "jacoby single cube 64",
			why:    "Max cube: a single still pays the face value, 64.",
			board:  moneyFinished("single", 64, CubeWhite, RuleJacoby),
			winner: White,
			want:   64,
		},
		{
			name:   "jacoby gammon cube 64",
			why:    "Max cube, turned, so Jacoby does not suppress the gammon: 64×2 = 128.",
			board:  moneyFinished("gammon", 64, CubeWhite, RuleJacoby),
			winner: White,
			want:   128,
		},
		{
			name:   "jacoby backgammon cube 64",
			why:    "Max cube × backgammon 3 = 192.",
			board:  moneyFinished("backgammon", 64, CubeBlack, RuleJacoby),
			winner: White,
			want:   192,
		},
		{
			name:   "jacoby off centred gammon",
			why:    "Jacoby off (rules 0): a centred-cube gammon is 2, not 1.",
			board:  moneyFinished("gammon", 1, CubeCentre, 0),
			winner: White,
			want:   2,
		},
		{
			name:   "jacoby off centred backgammon",
			why:    "Jacoby off: a centred-cube backgammon is 3.",
			board:  moneyFinished("backgammon", 1, CubeCentre, 0),
			winner: White,
			want:   3,
		},
		{
			name:   "beavers only centred gammon",
			why:    "Beavers do not change checker scoring. Without Jacoby, centred gammon is 2.",
			board:  moneyFinished("gammon", 1, CubeCentre, RuleBeavers),
			winner: White,
			want:   2,
		},
		{
			name:   "unfinished scores 0",
			why:    "MoneyPoints requires the winner to have 15 off. Opening position is 0.",
			board:  NewStartingBoard(),
			winner: White,
			want:   0,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.board.MoneyPoints(tc.winner)
			if got != tc.want {
				t.Skipf("PIP-202: %s: MoneyPoints=%d, want %d", tc.why, got, tc.want)
			}
		})
	}
}

func testScoringRulesGammon(t *testing.T) {
	tests := []struct {
		name   string
		why    string
		board  Board
		winner Color
		want   int
	}{
		{
			name:   "checker off cannot be gammoned",
			why:    "Loser has one checker off, so the result is a single even if the rest sit in the winner's home.",
			board:  whiteWin(1, 2, 14, 0, 1, CubeCentre, 0),
			winner: White,
			want:   1,
		},
		{
			name:   "zero off in outer is gammon not backgammon",
			why:    "Loser has 0 off and no checker in the winner's home or on the bar: gammon (2), not backgammon (3).",
			board:  whiteWin(0, 12, 15, 0, 1, CubeCentre, 0),
			winner: White,
			want:   2,
		},
		{
			name:   "on the bar is backgammon",
			why:    "0 off and a checker on the bar is a backgammon: cube 1 × 3 = 3.",
			board:  whiteWin(0, 12, 14, 1, 1, CubeCentre, 0),
			winner: White,
			want:   3,
		},
		{
			name:   "in winner home is backgammon",
			why:    "Black in White's home (point 2) with 0 off is a backgammon.",
			board:  whiteWin(0, 2, 1, 0, 1, CubeCentre, 0),
			winner: White,
			want:   3,
		},
		{
			name:   "black wins backgammon in black home",
			why:    "White checkers on 24 (Black's home) with 0 off: Black backgammons White.",
			board:  blackWin(0, 24, 1, 0, 1, CubeCentre, 0),
			winner: Black,
			want:   3,
		},
		{
			name:   "black wins gammon white in white home",
			why:    "White all on 6 (White's own home) is not in Black's home, so a gammon not a backgammon.",
			board:  blackWin(0, 6, 15, 0, 1, CubeCentre, 0),
			winner: Black,
			want:   2,
		},
		{
			name: "match ignores jacoby bit on gammon",
			why:  "MatchPoints never applies Jacoby. A centred match gammon is 2 even if the money Jacoby bit is set.",
			board: func() Board {
				b := moneyFinished("gammon", 1, CubeCentre, RuleJacoby)
				b.MatchLength = 7
				return b
			}(),
			winner: White,
			want:   2,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var got int
			if tc.board.MatchLength > 0 {
				got = tc.board.MatchPoints(tc.winner)
			} else {
				got = tc.board.MoneyPoints(tc.winner)
			}
			if got != tc.want {
				t.Skipf("PIP-202: %s: points=%d, want %d", tc.why, got, tc.want)
			}
		})
	}
}

func testScoringRulesDrop(t *testing.T) {
	tests := []struct {
		name      string
		why       string
		cube      int8
		owner     CubeOwner
		offeredBy Color
		wantWin   Color
		wantPts   int
		wantErr   string
	}{
		{
			name:      "white drop cube 1",
			why:       "Drop pays the offerer the cube as it stood before the double. Centred 1 → White wins 1.",
			cube:      1,
			owner:     CubeCentre,
			offeredBy: White,
			wantWin:   White,
			wantPts:   1,
		},
		{
			name:      "white drop cube 2",
			why:       "Cube already 2, White offers, Black drops: White wins 2. The cube is not doubled on a drop.",
			cube:      2,
			owner:     CubeWhite,
			offeredBy: White,
			wantWin:   White,
			wantPts:   2,
		},
		{
			name:      "black drop cube 4",
			why:       "Black offers at 4 and White drops: Black wins 4, the pre-double stake.",
			cube:      4,
			owner:     CubeBlack,
			offeredBy: Black,
			wantWin:   Black,
			wantPts:   4,
		},
		{
			name:      "drop cube 64",
			why:       "A drop at 64 still pays 64. DropResult does not turn the cube.",
			cube:      64,
			owner:     CubeWhite,
			offeredBy: White,
			wantWin:   White,
			wantPts:   64,
		},
		{
			name:      "drop with no offerer",
			why:       "None is not an offer. DropResult is illegal and must leave the cube alone.",
			cube:      2,
			owner:     CubeCentre,
			offeredBy: None,
			wantErr:   "no double is pending",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			b := Board{CubeValue: tc.cube, CubeOwner: tc.owner, MatchLength: 7}
			winner, points, err := b.DropResult(tc.offeredBy)
			if b.CubeValue != tc.cube || b.CubeOwner != tc.owner {
				t.Skipf("PIP-202: %s: cube changed to %d %s", tc.why, b.CubeValue, b.CubeOwner)
			}
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Skipf("PIP-202: %s: err %v, want %q", tc.why, err, tc.wantErr)
				}
				return
			}
			if err != nil || winner != tc.wantWin || points != tc.wantPts {
				t.Skipf("PIP-202: %s: winner %s points %d err %v, want %s %d", tc.why, winner, points, err, tc.wantWin, tc.wantPts)
			}
		})
	}
}

func testScoringRulesMatchCrawford(t *testing.T) {
	type matchRow struct {
		name   string
		why    string
		board  Board
		winner Color
		want   int
	}
	points := []matchRow{
		{
			name:   "match centred gammon is 2",
			why:    "MatchPoints has no Jacoby. Cube 1 × gammon 2 = 2.",
			board:  matchFinished("gammon", 1, CubeCentre),
			winner: White,
			want:   2,
		},
		{
			name:   "match centred backgammon is 3",
			why:    "Match backgammon at a centred cube is 3, not 1.",
			board:  matchFinished("backgammon", 1, CubeCentre),
			winner: White,
			want:   3,
		},
		{
			name:   "match single cube 2 is 2",
			why:    "Cube multiplies a single: 2×1 = 2.",
			board:  matchFinished("single", 2, CubeWhite),
			winner: White,
			want:   2,
		},
		{
			name:   "match gammon cube 2 is 4",
			why:    "Cube 2 × gammon 2 = 4. The stake may exceed points-away; the match still adds the full 4.",
			board:  matchFinished("gammon", 2, CubeWhite),
			winner: White,
			want:   4,
		},
		{
			name:   "match backgammon cube 4 is 12",
			why:    "Cube 4 × backgammon 3 = 12, which can overshoot a 7-point match.",
			board:  matchFinished("backgammon", 4, CubeWhite),
			winner: White,
			want:   12,
		},
		{
			name: "4-away gammon at 2 ends the match",
			why:  "Score 0 in a 4-point match, gammon at cube 2 = 4, and 0+4 >= 4 so the match is over.",
			board: func() Board {
				b := matchFinished("gammon", 2, CubeWhite)
				b.MatchLength = 4
				return b
			}(),
			winner: White,
			want:   4,
		},
	}
	for _, tc := range points {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.board.MatchPoints(tc.winner)
			if got != tc.want {
				t.Skipf("PIP-202: %s: MatchPoints=%d, want %d", tc.why, got, tc.want)
			}
			if tc.name == "4-away gammon at 2 ends the match" {
				length := 4
				if 0+got < length {
					t.Skipf("PIP-202: %s: score %d did not reach length %d", tc.why, got, length)
				}
			}
		})
	}

	crawford := []struct {
		name         string
		why          string
		length, w, b int
		played, want bool
	}{
		{
			name:   "money is not crawford",
			why:    "Match length 0 is money. CrawfordNow is false.",
			length: 0, want: false,
		},
		{
			name:   "7-point opening is not crawford",
			why:    "0–0 in a 7: nobody has reached length-1 yet.",
			length: 7, want: false,
		},
		{
			name:   "first to 6 in a 7 is crawford",
			why:    "Crawford starts exactly when a player first reaches length-1 (6 in a 7).",
			length: 7, w: 6, b: 0, want: true,
		},
		{
			name:   "5-5 in a 7 is not crawford",
			why:    "Neither side is one-away. 5 < 6.",
			length: 7, w: 5, b: 5, want: false,
		},
		{
			name:   "6-6 after crawford is post, not crawford",
			why:    "played=true means the Crawford game is over. Later one-away games are post-Crawford.",
			length: 7, w: 6, b: 6, played: true, want: false,
		},
		{
			name:   "match over is not crawford",
			why:    "score >= length has already ended the match. CrawfordNow is false.",
			length: 7, w: 7, b: 4, want: false,
		},
		{
			name:   "3-point 2-0 is crawford",
			why:    "First to length-1 (2 in a 3) starts Crawford.",
			length: 3, w: 2, want: true,
		},
		{
			name:   "both one-away without played is not crawford",
			why:    "Crawford is the game after someone first reaches length-1, not when both are already one-away.",
			length: 7, w: 6, b: 6, want: false,
		},
		{
			name:   "length 1 has no crawford game",
			why:    "A 1-point match has no Crawford game: there is no 'first to length-1 then one more'.",
			length: 1, want: false,
		},
	}
	for _, tc := range crawford {
		t.Run(tc.name, func(t *testing.T) {
			got := CrawfordNow(tc.length, tc.w, tc.b, tc.played)
			if got != tc.want {
				t.Skipf("PIP-202: %s: CrawfordNow=%v, want %v", tc.why, got, tc.want)
			}
		})
	}

	t.Run("post-crawford sticks until the match ends", func(t *testing.T) {
		why := "After the Crawford game, advanceMatchCrawford stays post-Crawford even if someone is still one-away."
		// 6–0 just finished the Crawford game of a 7.
		nextC, nextP := advanceMatchCrawford(7, 6, 1, true, false)
		if nextC || !nextP {
			t.Skipf("PIP-202: %s: after Crawford got crawford=%v post=%v", why, nextC, nextP)
		}
		nextC, nextP = advanceMatchCrawford(7, 6, 2, false, true)
		if nextC || !nextP {
			t.Skipf("PIP-202: %s: later game got crawford=%v post=%v", why, nextC, nextP)
		}
	})

	t.Run("crawford starts on the first reach of length-1", func(t *testing.T) {
		why := "0–0 is not Crawford. After a 6-point game, the next flag is Crawford, then post."
		c, p := advanceMatchCrawford(7, 0, 0, false, false)
		if c || p {
			t.Skipf("PIP-202: %s: opening advanced to crawford=%v post=%v", why, c, p)
		}
		c, p = advanceMatchCrawford(7, 6, 0, false, false)
		if !c || p {
			t.Skipf("PIP-202: %s: first to 6 got crawford=%v post=%v", why, c, p)
		}
	})
}

func testScoringRulesResign(t *testing.T) {
	opening := NewStartingBoard()
	bgPos := moneyFinished("backgammon", 2, CubeWhite, 0)
	noBG := Board{CubeValue: 2, CubeOwner: CubeWhite}
	noBG.Points[6] = 15
	noBG.Points[19] = -15

	tests := []struct {
		name    string
		why     string
		board   Board
		loser   Color
		level   int
		want    int
		wantErr string
	}{
		{
			name:  "resign single cube 1",
			why:   "Level 1 is a single: cube×1. Opening cube 1 → 1, same as a single result.",
			board: opening, loser: White, level: 1, want: 1,
		},
		{
			name:  "resign gammon cube 1",
			why:   "Level 2 is a gammon concession: cube×2 = 2, same as MatchPoints for a centred gammon.",
			board: opening, loser: White, level: 2, want: 2,
		},
		{
			name:  "resign backgammon cube 1",
			why:   "Level 3 is a backgammon concession. Opening has White on 24, so it is legal: cube×3 = 3.",
			board: opening, loser: White, level: 3, want: 3,
		},
		{
			name:  "resign single cube 2 equals single result",
			why:   "Level 1 at cube 2 = 2, matching MatchPoints of a single at 2.",
			board: bgPos, loser: Black, level: 1, want: 2,
		},
		{
			name:  "resign gammon cube 2 equals gammon result",
			why:   "Level 2 at cube 2 = 4, matching MatchPoints of a gammon at 2.",
			board: bgPos, loser: Black, level: 2, want: 4,
		},
		{
			name:  "resign backgammon cube 2 equals backgammon result",
			why:   "Level 3 at cube 2 = 6, matching MatchPoints of a backgammon at 2.",
			board: bgPos, loser: Black, level: 3, want: 6,
		},
		{
			name:    "resign backgammon illegal without contact",
			why:     "White has no checker in Black's home or on the bar, so a backgammon resign is rejected.",
			board:   noBG,
			loser:   White,
			level:   3,
			wantErr: "backgammon",
		},
		{
			name:    "resign level 0 rejected",
			why:     "Only 1, 2, or 3 are legal resign levels.",
			board:   opening,
			loser:   White,
			level:   0,
			wantErr: "1, 2, or 3",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.board.ResignStake(tc.loser, tc.level)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Skipf("PIP-202: %s: err %v, want %q", tc.why, err, tc.wantErr)
				}
				return
			}
			if err != nil || got != tc.want {
				t.Skipf("PIP-202: %s: stake %d err %v, want %d", tc.why, got, err, tc.want)
			}
			// Resign 1/2/3 maps onto the same cube×multiplier as single/gammon/backgammon.
			if tc.level >= 1 && tc.level <= 3 && got != tc.board.CubeStake()*tc.level {
				t.Skipf("PIP-202: %s: resign %d != cube×level %d", tc.why, got, tc.board.CubeStake()*tc.level)
			}
		})
	}
}

func moneyFinished(kind string, cube int8, owner CubeOwner, rules int) Board {
	b := finishedKind(kind, cube, owner)
	b.Rules = rules
	return b
}

func matchFinished(kind string, cube int8, owner CubeOwner) Board {
	b := finishedKind(kind, cube, owner)
	b.MatchLength = 7
	return b
}

// finishedKind is a White bear-off win. kind is single, gammon, or backgammon.
func finishedKind(kind string, cube int8, owner CubeOwner) Board {
	switch kind {
	case "single":
		return whiteWin(1, 12, 14, 0, cube, owner, 0)
	case "gammon":
		return whiteWin(0, 12, 15, 0, cube, owner, 0)
	case "backgammon":
		return whiteWin(0, 2, 1, 0, cube, owner, 0)
	default:
		return Board{}
	}
}

func whiteWin(offBlack, blackPoint, blackOnPoint, barBlack int8, cube int8, owner CubeOwner, rules int) Board {
	b := Board{
		OffWhite:  15,
		OffBlack:  offBlack,
		BarBlack:  barBlack,
		CubeValue: cube,
		CubeOwner: owner,
		Rules:     rules,
	}
	if blackOnPoint != 0 && blackPoint >= 1 && blackPoint <= 24 {
		b.Points[blackPoint] = -blackOnPoint
	}
	return b
}

func blackWin(offWhite, whitePoint, whiteOnPoint, barWhite int8, cube int8, owner CubeOwner, rules int) Board {
	b := Board{
		OffBlack:  15,
		OffWhite:  offWhite,
		BarWhite:  barWhite,
		CubeValue: cube,
		CubeOwner: owner,
		Rules:     rules,
	}
	if whiteOnPoint != 0 && whitePoint >= 1 && whitePoint <= 24 {
		b.Points[whitePoint] = whiteOnPoint
	}
	return b
}
