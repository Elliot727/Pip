package bg

import "math"

// JanowskiCubeLife is the cube-life index x in Rick Janowski's model
// (0 dead, 1 fully live). 0.68 is GNU Backgammon's contact default.
// Races sit lower; long primes sit higher. Crawford and a stake that
// already wins the match are dead (x=0).
// Rick Janowski, "Take Points in Money Games":
// https://www.bkgm.com/articles/Janowski/cubeformulae.pdf
const JanowskiCubeLife = 0.68

const (
	raceCubeLifeEven  = 0.60
	raceCubeLifeMin   = 0.40
	primeCubeLifeMax  = 0.80
	primeCubeLifeStep = 0.06
)

const (
	ActionNoDouble   = "no double"
	ActionDoubleTake = "double-take"
	ActionDoublePass = "double-pass"
	ActionTooGood    = "too good"
)

// CubeDecision is the market for the side about to roll.
//
// Money numbers are in units of the current stake, so a pass is exactly 1.
// Match numbers are that side's chance of winning the match.
type CubeDecision struct {
	NoDouble   float64
	DoubleTake float64
	DoublePass float64
	Action     string
	X          float64
	TakePoint  float64
	CashPoint  float64
}

// EvaluateCube prices no-double, double-take, and double-pass from the
// cubeless probs (the PIP-21 model), then Janowski. Match play swaps point
// values for our match equity table. Crawford cannot double. Money games
// use Jacoby when the rules bit is set: gammons count only once the cube
// has been turned.
func EvaluateCube(b *Board) CubeDecision {
	p := sideProbs(b)
	var d CubeDecision
	if b.MatchLength > 0 {
		d = matchMarket(b, p)
	} else {
		turned := b.normalizedCube() > 1
		d = moneyMarket(p, cubeAccessOf(b), b.Jacoby() && !turned, cubeLife(b))
	}
	if !canOfferCube(b) {
		d.Action = ActionNoDouble
	}
	return d
}

// CubefulEquity is White's cubeful equity of playing on (no cube action).
// Match play is match-winning chance (Janowski + MET). Money is in units of
// the current stake. Callers that want money-at-1 cubeless should use Cubeless.
func CubefulEquity(b *Board) float64 {
	p := EstimateProbs(b)
	access := whiteCubeAccess(b)
	x := cubeLife(b)
	if b.MatchLength > 0 {
		pAway := b.MatchLength - b.ScoreWhite
		oAway := b.MatchLength - b.ScoreBlack
		crawford, post := cubePhase(b)
		e, _ := cubefulOwn(p, pAway, oAway, int(b.normalizedCube()), access, x, crawford, post)
		return e
	}
	np, nW, nL := winLoss(p, b.Jacoby() && b.normalizedCube() == 1)
	player, center, opp := janowski(np, nW, nL, x)
	return noDoubleEquity(player, center, opp, access)
}

// whiteCubeAccess is cube ownership from White's point of view, so search
// leaves stay White-centric even when Black is to move.
func whiteCubeAccess(b *Board) cubeAccess {
	if b.normalizedCube() <= 1 || b.CubeOwner == CubeCentre {
		return cubeCentered
	}
	if b.CubeOwner == CubeWhite {
		return cubePlayerOwned
	}
	return cubeOppOwned
}

// checkerEquity is the leaf value grades and static ranking use: cubeful in
// a match or once the money cube is turned, otherwise cubeless money.
func checkerEquity(b *Board) float64 {
	if useCubeful(b) {
		return CubefulEquity(b)
	}
	return Cubeless(b)
}

func sideProbs(b *Board) Probs {
	p := EstimateProbs(b)
	if b.Turn != Black {
		return p
	}
	return Probs{
		Win:        1 - p.Win,
		Gammon:     p.LoseGammon,
		Bg:         p.LoseBg,
		LoseGammon: p.Gammon,
		LoseBg:     p.Bg,
	}
}

func exclusiveOwner(b *Board) bool {
	switch b.Turn {
	case White:
		return b.CubeOwner == CubeWhite
	case Black:
		return b.CubeOwner == CubeBlack
	default:
		return false
	}
}

// cubeAccess is who holds the cube, from the side to move.
type cubeAccess int

const (
	cubeCentered cubeAccess = iota
	cubePlayerOwned
	cubeOppOwned
)

func cubeAccessOf(b *Board) cubeAccess {
	if b.normalizedCube() <= 1 || b.CubeOwner == CubeCentre {
		return cubeCentered
	}
	if exclusiveOwner(b) {
		return cubePlayerOwned
	}
	return cubeOppOwned
}

func noDoubleEquity(player, center, opp float64, access cubeAccess) float64 {
	switch access {
	case cubePlayerOwned:
		return player
	case cubeOppOwned:
		return opp
	default:
		return center
	}
}

func canOfferCube(b *Board) bool {
	if b.Crawford || b.rolled() || b.normalizedCube() >= CubeMax {
		return false
	}
	return b.holdsCube(b.Turn)
}

// moneyMarket. jacobyVoid is set only while the stake is still 1: a pass
// or an unturned game scores no gammon. Taking turns the cube, so the take
// price always includes gammons.
func moneyMarket(p Probs, access cubeAccess, jacobyVoid bool, x float64) CubeDecision {
	np, nW, nL := winLoss(p, jacobyVoid)
	player, center, opp := janowski(np, nW, nL, x)
	tp, tW, tL := winLoss(p, false)
	_, _, takeOpp := janowski(tp, tW, tL, x)
	d := finishMarket(noDoubleEquity(player, center, opp, access), 2*takeOpp, 1)
	d.X = x
	d.TakePoint, d.CashPoint = janowskiPoints(tW, tL, x)
	return d
}

func winLoss(p Probs, singles bool) (prob, W, L float64) {
	prob = clamp01(p.Win)
	if singles {
		return prob, 1, 1
	}
	if prob <= 0 {
		L = 1 + p.LoseGammon + p.LoseBg
		if L < 1 {
			L = 1
		}
		return 0, 1, L
	}
	if prob >= 1 {
		W = 1 + p.Gammon + p.Bg
		if W < 1 {
			W = 1
		}
		return 1, W, 1
	}
	W = (prob + p.Gammon + p.Bg) / prob
	lose := 1 - prob
	L = (lose + p.LoseGammon + p.LoseBg) / lose
	if W < 1 {
		W = 1
	}
	if L < 1 {
		L = 1
	}
	return prob, W, L
}

// janowski returns equity when the player owns the cube, when it is
// centred, and when the opponent owns it. Units are the current stake.
// Formulas: E = p(W+L)−L, then
//
//	player   = p(W+L+0.5x)−L
//	opponent = player − 0.5x
//	center   = 4/(4−x) · (player − 0.25x)
func janowski(p, W, L, x float64) (player, center, opp float64) {
	if W < 1 {
		W = 1
	}
	if L < 1 {
		L = 1
	}
	if p <= 0 {
		return -L, -L, -L
	}
	if p >= 1 {
		return W, W, W
	}
	if x < 0 {
		x = 0
	}
	base := p*(W+L+0.5*x) - L
	player = clampRange(base, -L, W)
	opp = clampRange(base-0.5*x, -L, W)
	center = base - 0.25*x
	if x < 3.999 {
		center = (4 / (4 - x)) * center
	}
	center = clampRange(center, -L, W)
	return player, center, opp
}

func matchMarket(b *Board, p Probs) CubeDecision {
	pAway, oAway := playerAways(b)
	crawford, post := cubePhase(b)
	c := int(b.normalizedCube())
	xOwn := cubeLifeAt(b, c)
	xTake := cubeLifeAt(b, 2*c)
	noDouble, pass := cubefulOwn(p, pAway, oAway, c, cubeAccessOf(b), xOwn, crawford, post)
	take := cubefulOpp(p, pAway, oAway, 2*c, xTake, crawford, post)
	d := finishMarket(noDouble, take, pass)
	d.X = xOwn
	_, W, L, _, _ := matchNorm(p, pAway, oAway, c, crawford, post)
	d.TakePoint, d.CashPoint = janowskiPoints(W, L, xOwn)
	return d
}

func playerAways(b *Board) (player, opp int) {
	w := b.MatchLength - b.ScoreWhite
	k := b.MatchLength - b.ScoreBlack
	if b.Turn == Black {
		return k, w
	}
	return w, k
}

func cubePhase(b *Board) (crawford, post bool) {
	if b.MatchLength <= 0 {
		return false, false
	}
	if b.Crawford {
		return true, false
	}
	one := (b.ScoreWhite == b.MatchLength-1 || b.ScoreBlack == b.MatchLength-1) &&
		b.ScoreWhite < b.MatchLength && b.ScoreBlack < b.MatchLength
	return false, one
}

// cubeLife is x for the current stake. Crawford and a cube that already
// wins the match for either side are dead. Otherwise the index follows
// contact (0.68), pip lead in a race, and prime length.
func cubeLife(b *Board) float64 {
	return cubeLifeAt(b, int(b.normalizedCube()))
}

func cubeLifeAt(b *Board, stake int) float64 {
	if b.MatchLength > 0 {
		pAway, oAway := playerAways(b)
		if b.Crawford || (stake >= pAway && stake >= oAway) {
			return 0
		}
	}
	return positionCubeLife(b)
}

func positionCubeLife(b *Board) float64 {
	if !hasContact(b) {
		return raceCubeLife(b)
	}
	return contactCubeLife(b)
}

func raceCubeLife(b *Board) float64 {
	wp, bp := b.PipCount(White), b.PipCount(Black)
	sum := wp + bp
	if sum <= 0 {
		return 0
	}
	lead := math.Abs(float64(wp-bp)) / float64(sum)
	return raceCubeLifeEven - (raceCubeLifeEven-raceCubeLifeMin)*lead
}

func contactCubeLife(b *Board) float64 {
	prime := longestMadeRun(b, White)
	if n := longestMadeRun(b, Black); n > prime {
		prime = n
	}
	if prime <= 4 {
		return JanowskiCubeLife
	}
	x := JanowskiCubeLife + primeCubeLifeStep*float64(prime-4)
	if x > primeCubeLifeMax {
		return primeCubeLifeMax
	}
	return x
}

// janowskiPoints is equation (3) and the cash-point row from Janowski:
// TP = (L−0.5)/(W+L+0.5x), CP = (L+0.5+0.5x)/(W+L+0.5x).
func janowskiPoints(W, L, x float64) (take, cash float64) {
	if W < 1 {
		W = 1
	}
	if L < 1 {
		L = 1
	}
	if x < 0 {
		x = 0
	}
	den := W + L + 0.5*x
	if den <= 0 {
		return 0, 1
	}
	return clamp01((L - 0.5) / den), clamp01((L + 0.5 + 0.5*x) / den)
}

func cubefulOwn(p Probs, pAway, oAway, stake int, access cubeAccess, x float64, crawford, post bool) (noDouble, pass float64) {
	prob, W, L, hi, lo := matchNorm(p, pAway, oAway, stake, crawford, post)
	player, center, opp := janowski(prob, W, L, x)
	e := noDoubleEquity(player, center, opp, access)
	return toMWC(e, hi, lo), hi
}

func cubefulOpp(p Probs, pAway, oAway, stake int, x float64, crawford, post bool) float64 {
	prob, W, L, hi, lo := matchNorm(p, pAway, oAway, stake, crawford, post)
	_, _, opp := janowski(prob, W, L, x)
	return toMWC(opp, hi, lo)
}

func matchNorm(p Probs, pAway, oAway, stake int, crawford, post bool) (prob, W, L, hi, lo float64) {
	hi = eqAfter(pAway, oAway, stake, 0, crawford, post)
	lo = eqAfter(pAway, oAway, 0, stake, crawford, post)
	den := hi - lo
	norm := func(m float64) float64 {
		if math.Abs(den) < 1e-12 {
			return 0
		}
		return (2*m - hi - lo) / den
	}
	prob = clamp01(p.Win)
	if math.Abs(den) < 1e-12 {
		return prob, 1, 1, hi, lo
	}
	W = winNorm(p, pAway, oAway, stake, crawford, post, norm)
	L = lossNorm(p, pAway, oAway, stake, crawford, post, norm)
	return prob, W, L, hi, lo
}

func winNorm(p Probs, pAway, oAway, stake int, crawford, post bool, norm func(float64) float64) float64 {
	single := p.Win - p.Gammon
	gam := p.Gammon - p.Bg
	back := p.Bg
	sum := single + gam + back
	if sum <= 1e-15 {
		return 1
	}
	v := single +
		gam*norm(eqAfter(pAway, oAway, 2*stake, 0, crawford, post)) +
		back*norm(eqAfter(pAway, oAway, 3*stake, 0, crawford, post))
	if v/sum < 1 {
		return 1
	}
	return v / sum
}

func lossNorm(p Probs, pAway, oAway, stake int, crawford, post bool, norm func(float64) float64) float64 {
	lose := 1 - clamp01(p.Win)
	single := lose - p.LoseGammon
	gam := p.LoseGammon - p.LoseBg
	back := p.LoseBg
	sum := single + gam + back
	if sum <= 1e-15 {
		return 1
	}
	v := single +
		gam*(-norm(eqAfter(pAway, oAway, 0, 2*stake, crawford, post))) +
		back*(-norm(eqAfter(pAway, oAway, 0, 3*stake, crawford, post)))
	if v/sum < 1 {
		return 1
	}
	return v / sum
}

// eqAfter is the player's match-winning chance after this game awards
// pGain to the player and oGain to the opponent. Points past what someone
// needs win the match. Otherwise the next game is Crawford, post-Crawford,
// or an ordinary score.
func eqAfter(pAway, oAway, pGain, oGain int, crawford, post bool) float64 {
	if pAway <= 0 || pGain >= pAway {
		return 1
	}
	if oAway <= 0 || oGain >= oAway {
		return 0
	}
	np, no := pAway-pGain, oAway-oGain
	if np > 1 && no > 1 {
		return metPre(np, no)
	}
	if crawford || post {
		return metPost(np, no)
	}
	return metPre(np, no)
}

func toMWC(e, hi, lo float64) float64 {
	if math.Abs(hi-lo) < 1e-12 {
		return clamp01(hi)
	}
	return clamp01((e*(hi-lo) + hi + lo) / 2)
}

func finishMarket(noDouble, doubleTake, doublePass float64) CubeDecision {
	return CubeDecision{
		NoDouble:   noDouble,
		DoubleTake: doubleTake,
		DoublePass: doublePass,
		Action:     cubeAction(noDouble, doubleTake, doublePass),
	}
}

func cubeAction(nd, dt, dp float64) string {
	const eps = 1e-9
	drops := dt > dp+eps
	offer := dt
	if drops {
		offer = dp
	}
	if offer > nd+eps {
		if drops {
			return ActionDoublePass
		}
		return ActionDoubleTake
	}
	// At the cash point, doubling and playing on are equal. Cash.
	// When the take equals playing on (double match point), do not double.
	if drops && math.Abs(offer-nd) <= eps {
		return ActionDoublePass
	}
	if drops && nd > dp+eps {
		return ActionTooGood
	}
	return ActionNoDouble
}

func clampRange(x, lo, hi float64) float64 {
	if x < lo {
		return lo
	}
	if x > hi {
		return hi
	}
	return x
}
