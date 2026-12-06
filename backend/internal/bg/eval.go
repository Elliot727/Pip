package bg

import "math"

// Evaluate is the cubeless checker heuristic (anchors, primes, race, blots).
// Higher = better for White. Match and turned-cube search leaves use
// CubefulEquity (Janowski + MET) instead of this score.
func Evaluate(b *Board) float64 {
	return evaluateFull(b)
}

type evalFn func(*Board) float64

// useCubeful is true in a match, or in money once the cube has been turned.
// Money at 1 stays cubeless.
func useCubeful(b *Board) bool {
	return b.MatchLength > 0 || b.normalizedCube() > 1
}

// maybeCubeful swaps a cubeless heuristic for CubefulEquity at match scores
// and turned-cube money. 0-ply Monte Carlo still passes evaluateFull through
// choose0Ply unwrapped so rollouts stay cheap.
func maybeCubeful(eval evalFn) evalFn {
	if eval == nil {
		eval = evaluateFull
	}
	return func(b *Board) float64 {
		if useCubeful(b) {
			return CubefulEquity(b)
		}
		return eval(b)
	}
}

// EvaluateBasic: pip count + mild blot avoidance (0-ply baseline).
func EvaluateBasic(b *Board) float64 {
	if w := b.Winner(); w == White {
		return 1000
	} else if w == Black {
		return -1000
	}
	score := 0.0
	wp, bp := float64(b.PipCount(White)), float64(b.PipCount(Black))
	score += (bp - wp) * 0.2
	score += float64(b.OffWhite-b.OffBlack) * 3.5
	score -= float64(b.BarWhite) * 6.0
	score += float64(b.BarBlack) * 6.0
	// mild blot penalty
	score -= countBlots(b, White) * 0.8
	score += countBlots(b, Black) * 0.8
	return score
}

// EvaluateAggressive: likes hitting and contact; softer blot penalty.
func EvaluateAggressive(b *Board) float64 {
	if w := b.Winner(); w == White {
		return 1000
	} else if w == Black {
		return -1000
	}
	score := 0.0
	wp, bp := float64(b.PipCount(White)), float64(b.PipCount(Black))
	score += (bp - wp) * 0.12
	score += float64(b.OffWhite-b.OffBlack) * 3.0
	// Prefer putting opponent on bar / having them on bar
	score += float64(b.BarBlack) * 12.0
	score -= float64(b.BarWhite) * 5.0
	// Reward attack opportunities
	score += blotRisk(b, Black) * 2.2
	score -= blotRisk(b, White) * 1.0
	// Blots are ok-ish
	score -= countBlots(b, White) * 0.15
	score += countBlots(b, Black) * 0.4
	return score
}

type evalMix struct {
	pip, off, barW, barB, contact, blot, primes, race float64
}

var defaultMix = evalMix{pip: 0.11, off: 4.5, barW: 7.5, barB: 7.5, contact: 1, blot: 1, primes: 1.15, race: 1}

func evaluateFull(b *Board) float64 {
	return evaluateMix(b, defaultMix)
}

// EvaluateStyled is the full eval with a prime, race, or contact mix.
// Standard is Evaluate / evaluateFull.
func EvaluateStyled(b *Board, style Style) float64 {
	switch style {
	case StylePrime:
		return evaluateMix(b, evalMix{pip: 0.05, off: 3.2, barW: 6.5, barB: 6.5, contact: 0.45, blot: 1, primes: 4.2, race: 0.12})
	case StyleRace:
		return evaluateMix(b, evalMix{pip: 0.38, off: 6.8, barW: 5.0, barB: 5.0, contact: 0.18, blot: 0.7, primes: 0.2, race: 4.5})
	case StyleContact:
		return evaluateMix(b, evalMix{pip: 0.06, off: 3.4, barW: 9.5, barB: 11.0, contact: 2.6, blot: 1.15, primes: 0.45, race: 0.08})
	default:
		return evaluateFull(b)
	}
}

func evaluateMix(b *Board, w evalMix) float64 {
	if win := b.Winner(); win == White {
		return 1000
	} else if win == Black {
		return -1000
	}

	score := 0.0
	wp, bp := float64(b.PipCount(White)), float64(b.PipCount(Black))
	score += (bp - wp) * w.pip
	score += float64(b.OffWhite-b.OffBlack) * w.off
	score -= float64(b.BarWhite) * w.barW
	score += float64(b.BarBlack) * w.barB
	score += (contactShape(b, White) - contactShape(b, Black)) * w.contact
	score -= blotScore(b, White) * w.blot
	score += blotScore(b, Black) * w.blot
	score += (primes(b, White) - primes(b, Black)) * w.primes
	score += raceBonus(b) * w.race
	return score
}

func countBlots(b *Board, c Color) float64 {
	n := 0.0
	for p := 1; p <= 24; p++ {
		if b.CheckersOn(p, c) == 1 {
			n++
		}
	}
	return n
}

// ownRel is the point number from c's home: 1 = ace, 6 = six, 24 = opponent ace.
func ownRel(p int, c Color) int {
	if c == White {
		return p
	}
	return 25 - p
}

func madePointValue(rel int) float64 {
	switch rel {
	case 1:
		return 0.30
	case 2:
		return 0.45
	case 3:
		return 1.35
	case 4:
		return 1.75
	case 5:
		return 2.55
	case 6:
		return 0.95
	case 7:
		return 2.00
	case 8:
		return 1.05
	case 9, 10, 11:
		return 0.60
	case 12, 13:
		return 0.50
	case 14, 15:
		return 0.45
	case 16, 17:
		return 0.70
	case 18:
		return 1.80
	case 19:
		return 0.55
	case 20:
		return 2.20
	case 21:
		return 1.55
	case 22:
		return 1.05
	case 23:
		return 0.60
	case 24:
		return 0.65
	default:
		return 0.50
	}
}

func looseCheckerValue(rel int) float64 {
	switch rel {
	case 1, 2:
		return -1.45
	case 3:
		return -1.15
	case 4:
		return -0.90
	case 5:
		return 1.35
	case 6:
		return -0.15
	case 7:
		return 0.30
	case 8:
		return 0.25
	case 9, 10, 11:
		return 0.50
	case 12, 13:
		return 0.20
	case 14, 15, 16, 17:
		return 0.35
	case 18:
		return 1.70
	case 19:
		return 0.15
	case 20:
		return 1.85
	case 21:
		return 1.25
	case 22:
		return 0.70
	case 23:
		return 0.55
	case 24:
		return 0.15
	default:
		return 0
	}
}

func contactShape(b *Board, c Color) float64 {
	s := 0.0
	back := 0
	rear := 0
	advancedLoose := 0
	for p := 1; p <= 24; p++ {
		n := int(b.CheckersOn(p, c))
		if n == 0 {
			continue
		}
		rel := ownRel(p, c)
		if n >= 2 {
			s += madePointValue(rel)
			if n == 3 {
				s += 0.22
			} else if n >= 4 {
				pen := 0.22 * float64(n-3)
				if rel == 12 || rel == 13 {
					pen *= 0.5
				}
				if rel <= 2 {
					pen += 0.30 * float64(n-3)
				}
				s -= pen
			}
		} else {
			s += looseCheckerValue(rel)
		}
		if rel >= 19 {
			back += n
		}
		if rel == 24 {
			rear += n
		}
		if n == 1 && rel >= 20 && rel <= 23 {
			advancedLoose++
		}
	}
	s -= 0.55 * float64(back)
	// Leave-one-on-24 splits: 20 is already valuable as a blot; 22/23 need
	// extra weight or the shot penalty treats them as random blots.
	if rear == 1 {
		for p := 1; p <= 24; p++ {
			if b.CheckersOn(p, c) != 1 {
				continue
			}
			switch ownRel(p, c) {
			case 20:
				s += 0.35
			case 21:
				s += 0.70
			case 22:
				s += 0.90
			case 23:
				s += 1.90
			}
		}
	} else if rear == 0 && advancedLoose >= 2 {
		s -= 0.55
	}
	return s
}

func blotScore(b *Board, c Color) float64 {
	pen := 0.0
	opp := c.Opp()
	for p := 1; p <= 24; p++ {
		if b.CheckersOn(p, c) != 1 {
			continue
		}
		shots := 0.0
		for d := int8(1); d <= 6; d++ {
			from := shotFrom(opp, int8(p), d)
			if from >= 1 && from <= 24 && b.CheckersOn(int(from), opp) > 0 {
				shots += directShotProb(d)
			}
			if b.Bar(opp) > 0 && enterPoint(opp, d) == int8(p) {
				shots += directShotProb(d)
			}
		}
		if shots > 1 {
			shots = 1
		}
		rel := ownRel(p, c)
		hitCost := 0.28 + float64(25-rel)/16.0
		if rel <= 4 {
			hitCost += 0.40
		}
		if rel >= 22 {
			hitCost *= 0.55
		}
		pen += shots * hitCost * 1.55
	}
	return pen
}

func blotRisk(b *Board, c Color) float64 {
	opp := c.Opp()
	risk := 0.0
	for p := 1; p <= 24; p++ {
		if b.CheckersOn(p, c) != 1 {
			continue
		}
		for d := int8(1); d <= 6; d++ {
			from := shotFrom(opp, int8(p), d)
			if from >= 1 && from <= 24 && b.CheckersOn(int(from), opp) > 0 {
				risk += directShotProb(d)
			}
			if b.Bar(opp) > 0 {
				enter := enterPoint(opp, d)
				if enter == int8(p) {
					risk += directShotProb(d)
				}
			}
		}
	}
	if risk > 6 {
		risk = 6
	}
	return risk
}

func enterPoint(c Color, die int8) int8 {
	if c == White {
		return 25 - die
	}
	return die
}

func shotFrom(attacker Color, blot, die int8) int8 {
	if attacker == White {
		return blot + die
	}
	return blot - die
}

func directShotProb(die int8) float64 {
	switch die {
	case 1:
		return 11.0 / 36.0
	case 2:
		return 12.0 / 36.0
	case 3:
		return 14.0 / 36.0
	case 4:
		return 15.0 / 36.0
	case 5:
		return 15.0 / 36.0
	case 6:
		return 17.0 / 36.0
	}
	return 0
}

func primes(b *Board, c Color) float64 {
	best, cur := 0, 0
	for p := 1; p <= 24; p++ {
		if b.CheckersOn(p, c) >= 2 {
			cur++
			if cur > best {
				best = cur
			}
		} else {
			cur = 0
		}
	}
	if best >= 4 {
		return float64(best) * 0.8
	}
	return float64(best) * 0.3
}

// raceBonus when contact is low (pure race).
func raceBonus(b *Board) float64 {
	// crude: if no contact (no cross hits likely), weight pips more
	contact := 0
	for p := 1; p <= 24; p++ {
		if b.CheckersOn(p, White) > 0 {
			for q := 1; q < p; q++ {
				if b.CheckersOn(q, Black) > 0 {
					contact++
				}
			}
		}
	}
	if contact > 8 {
		return 0
	}
	wp, bp := float64(b.PipCount(White)), float64(b.PipCount(Black))
	return (bp - wp) * 0.08
}

// Equity maps the cubeless heuristic to a soft win probability in (−1, 1).
// Always cubeless, including in matches, so EstimateProbs does not recurse
// through CubefulEquity.
func Equity(b *Board) float64 {
	return math.Tanh(evaluateFull(b) / 40.0)
}
