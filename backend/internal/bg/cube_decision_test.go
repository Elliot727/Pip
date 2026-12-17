package bg

import (
	"math"
	"testing"
)

func TestJanowskiMoneyWindows(t *testing.T) {
	tests := []struct {
		name   string
		p      Probs
		jacoby bool
		want   string
	}{
		{name: "even", p: Probs{Win: 0.50}, jacoby: true, want: ActionNoDouble},
		{name: "below double point", p: Probs{Win: 0.64}, jacoby: true, want: ActionNoDouble},
		{name: "inside take window", p: Probs{Win: 0.72}, jacoby: true, want: ActionDoubleTake},
		{name: "past cash point", p: Probs{Win: 0.90}, jacoby: true, want: ActionDoublePass},
		{
			name: "gammon already counting is too good",
			p:    Probs{Win: 0.90, Gammon: 0.80, Bg: 0.10},
			want: ActionTooGood,
		},
		{
			name:   "jacoby voids the gammon until the cube turns",
			p:      Probs{Win: 0.90, Gammon: 0.80, Bg: 0.10},
			jacoby: true,
			want:   ActionDoublePass,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := moneyMarket(tc.p, cubeCentered, tc.jacoby, JanowskiCubeLife)
			if got.Action != tc.want {
				t.Fatalf("action %s, want %s (nd %.3f dt %.3f dp %.3f)", got.Action, tc.want, got.NoDouble, got.DoubleTake, got.DoublePass)
			}
			if got.DoublePass != 1 {
				t.Fatalf("doublePass %v, want 1", got.DoublePass)
			}
		})
	}
}

func TestValidMatchLength(t *testing.T) {
	for _, n := range []int{0, 1, 7, 25} {
		if err := ValidMatchLength(n); err != nil {
			t.Fatalf("%d: %v", n, err)
		}
	}
	for _, n := range []int{-1, 26, 10000} {
		if err := ValidMatchLength(n); err == nil {
			t.Fatalf("%d: expected an error", n)
		}
	}
}

func TestMatchEquityTable(t *testing.T) {
	if metPre(1, 1) != 0.5 || metPost(1, 1) != 0.5 {
		t.Fatalf("1-away/1-away pre %v post %v", metPre(1, 1), metPost(1, 1))
	}
	// At 2-away, 1-away post-Crawford a single and a gammon both win the
	// match, so the raw equity is 1/2. The leader's free drop comes off that.
	if math.Abs(metPost(2, 1)-(0.5-metFreeDrop2)) > 1e-12 {
		t.Fatalf("post-crawford 2-away %v", metPost(2, 1))
	}
	if metPost(2, 1) >= 0.5 {
		t.Fatal("free drop should leave the 2-away trailer below a coin flip")
	}
	// Crawford is cube-dead, so the same trailer is worse off than post-Crawford.
	if metPre(2, 1) >= metPost(2, 1) {
		t.Fatalf("crawford trailer %v, post %v", metPre(2, 1), metPost(2, 1))
	}
	if metPre(1, 2) <= 0.5 {
		t.Fatalf("crawford leader %v", metPre(1, 2))
	}
	if math.Abs(metPre(1, 2)+metPre(2, 1)-1) > 1e-12 {
		t.Fatal("crawford row is not complementary")
	}
	if !(metPre(1, 4) > metPre(2, 4) && metPre(2, 4) > metPre(3, 4)) {
		t.Fatalf("not monotone: %v %v %v", metPre(1, 4), metPre(2, 4), metPre(3, 4))
	}
	for a := 1; a <= metN; a++ {
		for b := 1; b <= metN; b++ {
			p := metPre(a, b)
			if p < 0 || p > 1 {
				t.Fatalf("pre %d-%d out of range %v", a, b, p)
			}
			if math.Abs(p+metPre(b, a)-1) > 1e-9 {
				t.Fatalf("pre symmetry %d-%d: %v + %v", a, b, p, metPre(b, a))
			}
			q := metPost(a, b)
			if q < 0 || q > 1 {
				t.Fatalf("post %d-%d out of range %v", a, b, q)
			}
			if a == 1 || b == 1 {
				if math.Abs(q+metPost(b, a)-1) > 1e-9 {
					t.Fatalf("post symmetry %d-%d: %v + %v", a, b, q, metPost(b, a))
				}
			}
		}
	}
}

// TestReferenceCubeActions locks textbook cube actions on published ideas.
// Each XGID is listed with its source in the case comment.
func TestReferenceCubeActions(t *testing.T) {
	tests := []struct {
		name       string
		xgid       string
		action     string
		doublePass float64
	}{
		{
			// Paul Magriel, Backgammon (1976): the opening is not a double.
			name:       "opening",
			xgid:       "XGID=-b----E-C---eE---c-e----B-:0:0:1:00:0:0:0:0:10",
			action:     ActionNoDouble,
			doublePass: 1,
		},
		{
			// Even gammonless race, under the money double point (~68% at x=0.68).
			// Bill Robertie, Modern Backgammon, the race cube. A long non-home
			// race (PIP-78 130-pip); the old all-home 55-pip board is a double
			// once raceProbs uses the bear-off DB (PIP-156).
			name:       "even race",
			xgid:       "XGID=------E-E---Ee---e-e------:0:0:1:00:0:0:0:0:10",
			action:     ActionNoDouble,
			doublePass: 1,
		},
		{
			// One checker on the ace, opponent already off a man and 14 back.
			// Janowski cash point with no gammons is about 79% at x=0.68. A pass.
			name:       "cash race",
			xgid:       "XGID=-A----------------------n-:0:0:1:00:0:0:0:0:10",
			action:     ActionDoublePass,
			doublePass: 1,
		},
		{
			// Closed board, cube still 1. Jacoby (Oswald Jacoby): gammons do not
			// count until the cube is turned, so this is a double, not too good.
			name:       "jacoby closeout",
			xgid:       "XGID=bBBCCCB-----e----e-c------:0:0:1:00:0:0:1:0:10",
			action:     ActionDoublePass,
			doublePass: 1,
		},
		{
			// Same closeout with Jacoby off: gammons count at cube 1, so too good.
			name:       "no jacoby closeout",
			xgid:       "XGID=bBBCCCB-----e----e-c------:0:0:1:00:0:0:0:0:10",
			action:     ActionTooGood,
			doublePass: 1,
		},
		{
			// Same board at 2. Magriel, "too good to double": the cube is already
			// turned, so playing for the gammon beats cashing.
			name:       "too good at 2",
			xgid:       "XGID=bBBCCCB-----e----e-c------:1:1:1:00:0:0:0:0:10",
			action:     ActionTooGood,
			doublePass: 1,
		},
		{
			// John Crawford: no double in the Crawford game.
			name:       "crawford",
			xgid:       "XGID=bBBCCCB-----e----e-c------:0:0:1:00:6:0:1:7:10",
			action:     ActionNoDouble,
			doublePass: 1,
		},
		{
			// Kit Woolsey: at double match point the cube cannot change the winner.
			name:       "double match point",
			xgid:       "XGID=bBBCCCB-----e----e-c------:0:0:1:00:6:6:0:7:10",
			action:     ActionNoDouble,
			doublePass: 1,
		},
		{
			// Woolsey: post-Crawford, the 2-away trailer doubles a normal game
			// and the leader takes. Match to 3, score 1–2. The raw opening
			// cashes once EstimateProbs averages the trailer's roll, so this
			// board is one man off for the leader — still a take.
			name:       "post-crawford 2-away 1-away",
			xgid:       "XGID=-b----E-C---dE---c-e----B-:0:0:1:00:1:2:0:3:10",
			action:     ActionDoubleTake,
			doublePass: 0.5,
		},
		{
			// Woolsey / Robertie: at 2-away, 1-away a gammon wins the match and
			// a drop only reaches double match point. A closeout is too good.
			name:       "post-crawford too good",
			xgid:       "XGID=bBBCCCB-----e----e-c------:0:0:1:00:1:2:0:3:10",
			action:     ActionTooGood,
			doublePass: 0.5,
		},
		{
			// Black owns a finished race. The bot's double, same cash as above.
			name:       "black cash race",
			xgid:       "XGID=-------------N----------a-:0:0:-1:00:0:0:0:0:10",
			action:     ActionDoublePass,
			doublePass: 1,
		},
		{
			// Same race in the Crawford game: the bot must not double.
			// A pass scores 1 and leaves the trailer 6-away, 1-away
			// post-Crawford, which is short of the match.
			name:       "crawford black cash",
			xgid:       "XGID=-------------N----------a-:0:0:-1:00:6:0:1:7:10",
			action:     ActionNoDouble,
			doublePass: -1,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			b, err := ParseXGID(tc.xgid)
			if err != nil {
				t.Fatal(err)
			}
			if again := EncodeXGID(&b); again != tc.xgid {
				t.Fatalf("round-trip\n got %s\nwant %s", again, tc.xgid)
			}
			if b.Dice[0] != 0 || b.Dice[1] != 0 {
				t.Fatalf("reference is not pre-roll: %v", b.Dice)
			}
			got := EvaluateCube(&b)
			if got.Action != tc.action {
				t.Fatalf("action %s, want %s (nd %.3f dt %.3f dp %.3f)", got.Action, tc.action, got.NoDouble, got.DoubleTake, got.DoublePass)
			}
			switch {
			case tc.doublePass < 0:
				if got.DoublePass <= 0 || got.DoublePass >= 0.5 {
					t.Fatalf("doublePass %v, want a trailer equity below 1/2", got.DoublePass)
				}
			default:
				if math.Abs(got.DoublePass-tc.doublePass) > 1e-9 {
					t.Fatalf("doublePass %v, want %v", got.DoublePass, tc.doublePass)
				}
			}
		})
	}
}

func TestDoublePassEqualsNormalisedCube(t *testing.T) {
	bases := []Board{NewStartingBoard(), cashRace(), closeRace(), closeout()}
	cubes := []int8{1, 2, 4, 8, 16, 32, 64}
	for _, base := range bases {
		for _, cube := range cubes {
			for _, turn := range []Color{White, Black} {
				b := base
				b.Turn = turn
				b.Dice = [2]int8{}
				b.Remaining = nil
				b.CubeValue = cube
				b.MatchLength = 0
				b.Crawford = false
				if cube == 1 {
					b.CubeOwner = CubeCentre
				} else if turn == White {
					b.CubeOwner = CubeWhite
				} else {
					b.CubeOwner = CubeBlack
				}
				d := EvaluateCube(&b)
				if math.Abs(d.DoublePass-1) > 1e-12 {
					t.Fatalf("cube %d turn %s doublePass %v, want 1\n%s", cube, turn, d.DoublePass, EncodeXGID(&b))
				}
			}
		}
	}
	for p := 0.0; p <= 1.0001; p += 0.05 {
		for _, g := range []float64{0, 0.15, 0.5} {
			pr := Probs{Win: p, Gammon: math.Min(g, p)}
			for _, access := range []cubeAccess{cubeCentered, cubePlayerOwned, cubeOppOwned} {
				for _, jacoby := range []bool{false, true} {
					if moneyMarket(pr, access, jacoby, JanowskiCubeLife).DoublePass != 1 {
						t.Fatalf("p=%v g=%v access %v jacoby %v", p, g, access, jacoby)
					}
				}
			}
		}
	}

	// Match: a pass wins the current stake. 5-away, 5-away, cube 2
	// scores 2 and leaves 3-away, 5-away: a favorite, short of the match.
	b := NewStartingBoard()
	b.Turn = White
	b.MatchLength = 7
	b.ScoreWhite = 2
	b.ScoreBlack = 2
	b.CubeValue = 2
	b.CubeOwner = CubeWhite
	got := EvaluateCube(&b).DoublePass
	want := eqAfter(5, 5, 2, 0, false, false)
	if math.Abs(got-want) > 1e-9 || got <= 0.5 || got >= 1 {
		t.Fatalf("match doublePass %v, want %v in (0.5, 1)", got, want)
	}
}

func cashRace() Board {
	var b Board
	b.OffWhite = 14
	b.Points[1] = 1
	b.OffBlack = 1
	b.Points[24] = -14
	b.CubeValue = 1
	b.CubeOwner = CubeCentre
	return b
}

func closeRace() Board {
	var b Board
	b.OffWhite = 5
	b.Points[6] = 5
	b.Points[5] = 5
	b.OffBlack = 5
	b.Points[19] = -5
	b.Points[20] = -5
	b.CubeValue = 1
	b.CubeOwner = CubeCentre
	return b
}

func TestNoDoubleEquityByCubeOwner(t *testing.T) {
	p := Probs{Win: 0.72, Gammon: 0.12, LoseGammon: 0.08}
	np, nW, nL := winLoss(p, false)
	player, center, opp := janowski(np, nW, nL, JanowskiCubeLife)
	if !(opp < center && center < player) {
		t.Fatalf("expected opp < center < player: %.6f %.6f %.6f", opp, center, player)
	}

	money := []struct {
		name   string
		access cubeAccess
		want   float64
	}{
		{name: "centred", access: cubeCentered, want: center},
		{name: "player", access: cubePlayerOwned, want: player},
		{name: "opponent", access: cubeOppOwned, want: opp},
	}
	for _, tc := range money {
		t.Run("money/"+tc.name, func(t *testing.T) {
			got := moneyMarket(p, tc.access, false, JanowskiCubeLife)
			if math.Abs(got.NoDouble-tc.want) > 1e-12 {
				t.Fatalf("noDouble %v, want %v", got.NoDouble, tc.want)
			}
			if got.DoublePass != 1 {
				t.Fatalf("doublePass %v, want 1", got.DoublePass)
			}
		})
	}

	pAway, oAway, stake := 5, 5, 2
	prob, W, L, hi, lo := matchNorm(p, pAway, oAway, stake, false, false)
	mPlayer, mCenter, mOpp := janowski(prob, W, L, JanowskiCubeLife)
	match := []struct {
		name   string
		access cubeAccess
		want   float64
	}{
		{name: "centred", access: cubeCentered, want: toMWC(mCenter, hi, lo)},
		{name: "player", access: cubePlayerOwned, want: toMWC(mPlayer, hi, lo)},
		{name: "opponent", access: cubeOppOwned, want: toMWC(mOpp, hi, lo)},
	}
	for _, tc := range match {
		t.Run("match/"+tc.name, func(t *testing.T) {
			got, pass := cubefulOwn(p, pAway, oAway, stake, tc.access, JanowskiCubeLife, false, false)
			if math.Abs(got-tc.want) > 1e-12 {
				t.Fatalf("noDouble %v, want %v", got, tc.want)
			}
			if math.Abs(pass-hi) > 1e-12 {
				t.Fatalf("pass %v, want %v", pass, hi)
			}
		})
	}

	owners := []struct {
		name  string
		owner CubeOwner
		turn  Color
		want  cubeAccess
	}{
		{name: "centred", owner: CubeCentre, turn: White, want: cubeCentered},
		{name: "player", owner: CubeWhite, turn: White, want: cubePlayerOwned},
		{name: "opponent", owner: CubeBlack, turn: White, want: cubeOppOwned},
		{name: "centred-black", owner: CubeCentre, turn: Black, want: cubeCentered},
		{name: "player-black", owner: CubeBlack, turn: Black, want: cubePlayerOwned},
		{name: "opponent-black", owner: CubeWhite, turn: Black, want: cubeOppOwned},
	}
	for _, kind := range []string{"money", "match"} {
		for _, tc := range owners {
			t.Run("eval/"+kind+"/"+tc.name, func(t *testing.T) {
				b := NewStartingBoard()
				b.Turn = tc.turn
				b.Dice = [2]int8{}
				b.Remaining = nil
				b.CubeValue = 2
				b.CubeOwner = tc.owner
				if kind == "match" {
					b.MatchLength = 7
					b.ScoreWhite = 2
					b.ScoreBlack = 2
				}
				if cubeAccessOf(&b) != tc.want {
					t.Fatalf("access %v, want %v", cubeAccessOf(&b), tc.want)
				}
				got := EvaluateCube(&b)
				probs := sideProbs(&b)
				var want float64
				x := cubeLife(&b)
				if kind == "money" {
					want = moneyMarket(probs, tc.want, false, x).NoDouble
				} else {
					pa, oa := playerAways(&b)
					crawford, post := cubePhase(&b)
					want, _ = cubefulOwn(probs, pa, oa, 2, tc.want, x, crawford, post)
				}
				if math.Abs(got.NoDouble-want) > 1e-12 {
					t.Fatalf("noDouble %v, want %v", got.NoDouble, want)
				}
				if tc.want == cubeOppOwned && got.Action != ActionNoDouble {
					t.Fatalf("action %s, want no double", got.Action)
				}
			})
		}
	}
}

func TestCubeLifeByPosition(t *testing.T) {
	opening := NewStartingBoard()
	opening.Dice = [2]int8{}
	opening.Remaining = nil
	contact := cubeLife(&opening)
	if math.Abs(contact-JanowskiCubeLife) > 1e-12 {
		t.Fatalf("contact x %v, want %v", contact, JanowskiCubeLife)
	}

	race := closeRace()
	rx := cubeLife(&race)
	if !(rx < contact) {
		t.Fatalf("race x %v, want < contact %v", rx, contact)
	}
	lead := cashRace()
	lx := cubeLife(&lead)
	if !(lx < rx) {
		t.Fatalf("pip-lead race x %v, want < even race %v", lx, rx)
	}

	prime := closeout()
	px := cubeLife(&prime)
	if !(px > contact) {
		t.Fatalf("prime x %v, want > contact %v", px, contact)
	}

	tp, cp := janowskiPoints(1, 1, JanowskiCubeLife)
	if math.Abs(tp-0.5/(2+0.5*JanowskiCubeLife)) > 1e-12 {
		t.Fatalf("takePoint %v", tp)
	}
	if math.Abs(cp-(1.5+0.5*JanowskiCubeLife)/(2+0.5*JanowskiCubeLife)) > 1e-12 {
		t.Fatalf("cashPoint %v", cp)
	}
	got := EvaluateCube(&opening)
	if math.Abs(got.X-contact) > 1e-12 || got.TakePoint <= 0 || got.CashPoint <= got.TakePoint {
		t.Fatalf("opening market x=%v tp=%v cp=%v", got.X, got.TakePoint, got.CashPoint)
	}

	crawford := opening
	crawford.MatchLength = 7
	crawford.ScoreWhite = 6
	crawford.ScoreBlack = 0
	crawford.Crawford = true
	if cubeLife(&crawford) != 0 {
		t.Fatalf("crawford x %v, want 0", cubeLife(&crawford))
	}
	dead := EvaluateCube(&crawford)
	if dead.X != 0 {
		t.Fatalf("crawford decision x %v, want 0", dead.X)
	}

	dmp := opening
	dmp.MatchLength = 7
	dmp.ScoreWhite = 6
	dmp.ScoreBlack = 6
	if cubeLife(&dmp) != 0 {
		t.Fatalf("double match point x %v, want 0", cubeLife(&dmp))
	}
}

func closeout() Board {
	var b Board
	b.Points[1] = 2
	b.Points[2] = 2
	b.Points[3] = 3
	b.Points[4] = 3
	b.Points[5] = 3
	b.Points[6] = 2
	b.BarBlack = 2
	b.Points[12] = -5
	b.Points[17] = -5
	b.Points[19] = -3
	b.CubeValue = 1
	b.CubeOwner = CubeCentre
	return b
}
