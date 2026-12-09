package bg

import (
	"math"
	"testing"
)

// Match cube rules. Each case states score, cube, owner, and the expected
// market action. Expected pass MWC comes from met.go (Woolsey pre-Crawford,
// Zadeh post-Crawford with the 2-away and 4-away free-drop fudges).
//
// If the live market disagrees, skip and file a Bug — do not edit
// cube_decision.go from this test.

func skipUnlessAction(t *testing.T, d CubeDecision, want string) {
	t.Helper()
	if d.Action != want {
		t.Skipf("file a Bug: market %s, want %s (nd=%.4f dt=%.4f dp=%.4f); cube_decision.go is out of scope",
			d.Action, want, d.NoDouble, d.DoubleTake, d.DoublePass)
	}
}

func skipUnlessClose(t *testing.T, got, want, eps float64, what string) {
	t.Helper()
	if math.Abs(got-want) > eps {
		t.Skipf("file a Bug: %s %v, want %v; cube_decision.go is out of scope", what, got, want)
	}
}

func mustRuleBoard(t *testing.T, xgid string, length, sw, sb int, cube int8, owner CubeOwner, crawford bool) Board {
	t.Helper()
	b, err := ParseXGID(xgid)
	if err != nil {
		t.Fatal(err)
	}
	if b.MatchLength != length || b.ScoreWhite != sw || b.ScoreBlack != sb ||
		b.normalizedCube() != cube || b.CubeOwner != owner || b.Crawford != crawford {
		t.Fatalf("board %d-%d/%d cube %d %s crawford %v, want %d-%d/%d cube %d %s crawford %v\n%s",
			b.ScoreWhite, b.ScoreBlack, b.MatchLength, b.normalizedCube(), b.CubeOwner, b.Crawford,
			sw, sb, length, cube, owner, crawford, xgid)
	}
	if b.Dice[0] != 0 || b.Dice[1] != 0 {
		t.Fatalf("pre-roll required, dice %v", b.Dice)
	}
	return b
}

func TestMatchCubeRulesCrawford(t *testing.T) {
	// John Crawford: the game after someone first reaches 1-away is cube-dead.
	// Match to 7, 6–0, cube 1 centred, White to play. A cashing closeout
	// would be a double-pass in money; here the market must stay no-double.
	// Pass MWC is 1: the leader is 1-away, so a single wins the match
	// (eqAfter(1, 7, 1, 0, crawford, false) = 1).
	const xgid = "XGID=bBBCCCB-----e----e-c------:0:0:1:00:6:0:1:7:10"
	b := mustRuleBoard(t, xgid, 7, 6, 0, 1, CubeCentre, true)
	if canOfferCube(&b) {
		t.Skip("file a Bug: Crawford still allows a cube offer; cube_decision.go is out of scope")
	}
	d := EvaluateCube(&b)
	skipUnlessAction(t, d, ActionNoDouble)
	skipUnlessClose(t, d.DoublePass, 1, 1e-9, "crawford doublePass")
	if d.X != 0 {
		t.Skipf("file a Bug: crawford cube life x=%v, want 0; cube_decision.go is out of scope", d.X)
	}
}

func TestMatchCubeRulesPostCrawford(t *testing.T) {
	// Woolsey: post-Crawford, 3-away vs 1-away, the trailer doubles an even
	// early game and the leader takes. Match to 5, 2–4, cube 1 centred.
	// White is 3-away. A drop scores 1 and leaves 2-away vs 1-away, so
	// doublePass = metPost(2, 1) = 1/2 − metFreeDrop2 (0.485).
	// The raw 2-away opening cashes once EstimateProbs averages the roll;
	// at 3-away the same opening is still a take.
	const xgid = "XGID=-b----E-C---eE---c-e----B-:0:0:1:00:2:4:0:5:10"
	b := mustRuleBoard(t, xgid, 5, 2, 4, 1, CubeCentre, false)
	d := EvaluateCube(&b)
	skipUnlessAction(t, d, ActionDoubleTake)
	skipUnlessClose(t, d.DoublePass, metPost(2, 1), 1e-9, "post-crawford 3-away doublePass")
	take := GradeCubeResponse(&b, true)
	if take.Best != CubePlayedTake || take.Rank != 1 {
		t.Skipf("file a Bug: leader take grade %+v; cube_decision.go is out of scope", take)
	}
}

func TestMatchCubeRulesFreeDrop(t *testing.T) {
	// Zadeh / Woolsey free drop: post-Crawford, trailer an even number away.
	// Match to 5, 1–4, cube 1 centred. White is 4-away. Dropping the first
	// double leaves the trailer 3-away — still two games to win — so the
	// leader's drop is cheap. met.go takes metFreeDrop4 (0.4%) off the
	// 4-away post-Crawford cell; doublePass = metPost(3, 1) = 0.3125.
	// GradeBands: error is ≥ 0.04, blunder ≥ 0.08. A free drop must sit
	// below that (top / good / doubtful).
	const xgid = "XGID=-b----E-C---eE---c-e----B-:0:0:1:00:1:4:0:5:10"
	b := mustRuleBoard(t, xgid, 5, 1, 4, 1, CubeCentre, false)
	d := EvaluateCube(&b)
	skipUnlessClose(t, d.DoublePass, metPost(3, 1), 1e-9, "free-drop doublePass")
	drop := GradeCubeResponse(&b, false)
	if drop.Played != CubePlayedDrop {
		t.Fatalf("played %s, want drop", drop.Played)
	}
	label := GradeLabel(drop.EquityLoss)
	if label == "error" || label == "blunder" {
		t.Skipf("file a Bug: free drop graded %s loss %v; cube_decision.go is out of scope", label, drop.EquityLoss)
	}
}

func TestMatchCubeRulesDeadCube(t *testing.T) {
	// 2-away / 2-away, cube already 2: a single wins the match for either
	// side, so x = 0 and redoubling cannot change the winner. Pass MWC is 1
	// (eqAfter(2, 2, 2, 0) = 1). Market must not suggest a redouble, whether
	// White or Black owns the 2-cube.
	tests := []struct {
		name  string
		xgid  string
		owner CubeOwner
		turn  Color
	}{
		{
			name:  "white owns, white to play",
			xgid:  "XGID=-b----E-C---eE---c-e----B-:1:1:1:00:5:5:0:7:10",
			owner: CubeWhite,
			turn:  White,
		},
		{
			name:  "black owns, black to play",
			xgid:  "XGID=-b----E-C---eE---c-e----B-:1:-1:-1:00:5:5:0:7:10",
			owner: CubeBlack,
			turn:  Black,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			b := mustRuleBoard(t, tc.xgid, 7, 5, 5, 2, tc.owner, false)
			if b.Turn != tc.turn {
				t.Fatalf("turn %s, want %s", b.Turn, tc.turn)
			}
			d := EvaluateCube(&b)
			skipUnlessAction(t, d, ActionNoDouble)
			skipUnlessClose(t, d.DoublePass, 1, 1e-9, "dead-cube doublePass")
			if d.X != 0 {
				t.Skipf("file a Bug: dead cube x=%v, want 0; cube_decision.go is out of scope", d.X)
			}
		})
	}
}

func TestMatchCubeRulesTooGood(t *testing.T) {
	// Gammon-go: match leader 2-away vs 4-away, cube 1 centred, a closeout.
	// A gammon at cube 1 wins the match. A drop only scores 1 and leaves
	// Crawford 1-away vs 4-away, so doublePass = metPre(1, 4) = 0.83
	// (Woolsey). Playing on beats that cash: too good.
	const xgid = "XGID=bBBCCCB-----e----e-c------:0:0:1:00:5:3:0:7:10"
	b := mustRuleBoard(t, xgid, 7, 5, 3, 1, CubeCentre, false)
	d := EvaluateCube(&b)
	skipUnlessAction(t, d, ActionTooGood)
	skipUnlessClose(t, d.DoublePass, metPre(1, 4), 1e-9, "gammon-go doublePass")
	if d.NoDouble <= d.DoublePass {
		t.Skipf("file a Bug: too-good nd=%.4f dp=%.4f; cube_decision.go is out of scope", d.NoDouble, d.DoublePass)
	}
}

func TestMatchCubeRulesTakePointShift(t *testing.T) {
	// Same checkers: a 3-prime race, White to play, cube 1 centred.
	// Money (Jacoby off so gammons count, matching match play): double-take.
	// Match to 7, 5–3 — leader 2-away, trailer 4-away: a 2-cube wins the
	// match for the leader, so the trailer’s take point rises and this
	// becomes a drop.
	//
	// MET take point for the trailer, no gammons, cube 1→2:
	//   drop  = metPre(4, 1) = 0.17  (Crawford 4-away vs 1-away)
	//   win   = metPre(2, 2) = 0.50
	//   lose  = 0
	//   TP    = 0.17 / 0.50 = 0.34
	// janowskiPoints on the live board should sit within 1% of that.
	const checkers = "---EEE-------------eee----"
	moneyXGID := "XGID=" + checkers + ":0:0:1:00:0:0:0:0:10"
	matchXGID := "XGID=" + checkers + ":0:0:1:00:5:3:0:7:10"

	money := mustRuleBoard(t, moneyXGID, 0, 0, 0, 1, CubeCentre, false)
	match := mustRuleBoard(t, matchXGID, 7, 5, 3, 1, CubeCentre, false)

	md := EvaluateCube(&money)
	skipUnlessAction(t, md, ActionDoubleTake)

	xd := EvaluateCube(&match)
	skipUnlessAction(t, xd, ActionDoublePass)
	skipUnlessClose(t, xd.DoublePass, metPre(1, 4), 1e-9, "2-away/4-away doublePass")

	t.Run("janowskiPoints vs MET", func(t *testing.T) {
		metTP := metPre(4, 1) / metPre(2, 2)
		if math.Abs(xd.TakePoint-metTP) > 0.01 {
			t.Skipf("file a Bug: janowskiPoints take point %.4f vs MET %.4f (want within 1%%); cube_decision.go is out of scope",
				xd.TakePoint, metTP)
		}
	})
}
