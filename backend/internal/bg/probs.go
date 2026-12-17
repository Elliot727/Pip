package bg

import "math"

// Probs is cubeless outcome probabilities from White's point of view.
//
//	Win        P(White wins, including gammons and backgammons)
//	Gammon     P(White wins a gammon or backgammon)
//	Bg         P(White wins a backgammon)
//	LoseGammon P(Black wins a gammon or backgammon)
//	LoseBg     P(Black wins a backgammon)
//
// Lose is 1−Win. Money equity is (2W−1)+(G−g)+(BG−bg).
type Probs struct {
	Win        float64
	Gammon     float64
	Bg         float64
	LoseGammon float64
	LoseBg     float64
}

func (p Probs) Lose() float64 { return 1 - p.Win }

// Equity is cubeless money-game equity for White, about −3…+3.
func (p Probs) Equity() float64 {
	return (2*p.Win - 1) + (p.Gammon - p.LoseGammon) + (p.Bg - p.LoseBg)
}

// Cubeless is EstimateProbs(b).Equity().
func Cubeless(b *Board) float64 {
	return EstimateProbs(b).Equity()
}

// EstimateProbs returns cubeless W/G/BG, White's point of view.
// Terminal positions use the official gammon / backgammon definition.
// Live positions mix a race model with the static evaluator plus containment.
// If a side is on roll with dice, the best static play for that roll is
// applied first. With no dice yet, that play is averaged over the 21 rolls.
// Black on roll still returns White-POV probs; the chosen play is Black's.
func EstimateProbs(b *Board) Probs {
	if p, ok := terminalProbs(b); ok {
		return p
	}
	if b.Turn == White || b.Turn == Black {
		if len(b.Remaining) > 0 {
			return bestStaticPlayProbs(b)
		}
		if b.Dice[0] < 1 || b.Dice[1] < 1 {
			return averageRollProbs(b)
		}
	}
	return positionProbs(b)
}

// positionProbs is the checker-only estimate: dice and side-to-move ignored.
func positionProbs(b *Board) Probs {
	if p, ok := terminalProbs(b); ok {
		return p
	}
	var p Probs
	if !hasContact(b) {
		p = raceProbs(b)
	} else {
		p = contactProbs(b)
	}
	return p.normalize()
}

func bestStaticPlayProbs(b *Board) Probs {
	legal := b.LegalMoves()
	if len(legal) == 0 {
		return positionProbs(b)
	}
	var best Probs
	var bestMover float64
	first := true
	seen := make(map[string]struct{}, len(legal))
	for _, m := range legal {
		nb := afterMove(*b, m)
		key := positionKey(&nb)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		pr := positionProbs(&nb)
		mv := moverEquity(pr.Equity(), b.Turn)
		if first || mv > bestMover {
			best = pr
			bestMover = mv
			first = false
		}
	}
	return best
}

func averageRollProbs(b *Board) Probs {
	var acc Probs
	for _, r := range allRolls {
		probe := *b
		probe.SetDice(r.d1, r.d2)
		p := bestStaticPlayProbs(&probe)
		acc.Win += r.w * p.Win
		acc.Gammon += r.w * p.Gammon
		acc.Bg += r.w * p.Bg
		acc.LoseGammon += r.w * p.LoseGammon
		acc.LoseBg += r.w * p.LoseBg
	}
	return acc.normalize()
}

func terminalProbs(b *Board) (Probs, bool) {
	if b.OffWhite >= 15 {
		p := Probs{Win: 1}
		if b.OffBlack == 0 {
			p.Gammon = 1
			if backgammoned(b, Black) {
				p.Bg = 1
			}
		}
		return p, true
	}
	if b.OffBlack >= 15 {
		p := Probs{Win: 0, LoseGammon: 0, LoseBg: 0}
		if b.OffWhite == 0 {
			p.LoseGammon = 1
			if backgammoned(b, White) {
				p.LoseBg = 1
			}
		}
		return p, true
	}
	return Probs{}, false
}

// backgammoned reports whether c still has a checker in the opponent's home
// or on the bar — the condition for being backgammoned if they have 0 off.
func backgammoned(b *Board, c Color) bool {
	if b.Bar(c) > 0 {
		return true
	}
	if c == Black {
		for p := 1; p <= 6; p++ {
			if b.CheckersOn(p, Black) > 0 {
				return true
			}
		}
		return false
	}
	for p := 19; p <= 24; p++ {
		if b.CheckersOn(p, White) > 0 {
			return true
		}
	}
	return false
}

// HasContact is true when checkers can still hit: a man on the bar, or
// White still sits behind a Black checker.
func HasContact(b *Board) bool { return hasContact(b) }

func hasContact(b *Board) bool {
	if b.BarWhite > 0 || b.BarBlack > 0 {
		return true
	}
	for p := 1; p <= 24; p++ {
		if b.Points[p] <= 0 {
			continue
		}
		for q := 1; q < p; q++ {
			if b.Points[q] < 0 {
				return true
			}
		}
	}
	return false
}

func contactProbs(b *Board) Probs {
	w := (Equity(b) + 1) / 2
	gRate := gammonGivenWin(b, White)
	lRate := gammonGivenWin(b, Black)
	bgRate := backgammonGivenGammon(b, White)
	lbgRate := backgammonGivenGammon(b, Black)
	return Probs{
		Win:        w,
		Gammon:     w * gRate,
		Bg:         w * gRate * bgRate,
		LoseGammon: (1 - w) * lRate,
		LoseBg:     (1 - w) * lRate * lbgRate,
	}
}

// gammonGivenWin is P(gammon | winner wins). Calibrated so the opening is
// about 13% gammon each way (XG cubeless ~0.13).
func gammonGivenWin(b *Board, winner Color) float64 {
	loser := winner.Opp()
	if b.Off(loser) > 0 {
		return 0
	}
	trapped := float64(b.Bar(loser)) + innerCheckers(b, loser)
	closed := float64(homePointsMade(b, winner))
	ownBack := float64(b.Bar(winner)) + innerCheckers(b, winner)
	prime := float64(longestMadeRun(b, winner))
	rate := 0.16 + 0.055*trapped + 0.03*(closed-1) + 0.09*float64(b.Bar(loser))
	rate += 0.035 * math.Max(0, prime-3)
	rate += 0.035 * float64(b.Off(winner))
	rate -= 0.02 * ownBack
	if rate < 0 {
		return 0
	}
	if rate > 0.92 {
		return 0.92
	}
	return rate
}

func backgammonGivenGammon(b *Board, winner Color) float64 {
	loser := winner.Opp()
	if !backgammoned(b, loser) {
		return 0
	}
	inner := innerCheckers(b, loser)
	bar := float64(b.Bar(loser))
	rate := 0.05 + 0.07*bar + 0.03*inner
	if homePointsMade(b, winner) >= 5 {
		rate += 0.08
	}
	if rate > 0.85 {
		return 0.85
	}
	return rate
}

func innerCheckers(b *Board, c Color) float64 {
	n := 0
	if c == Black {
		for p := 1; p <= 6; p++ {
			n += int(b.CheckersOn(p, Black))
		}
	} else {
		for p := 19; p <= 24; p++ {
			n += int(b.CheckersOn(p, White))
		}
	}
	return float64(n)
}

func homePointsMade(b *Board, c Color) int {
	n := 0
	if c == White {
		for p := 1; p <= 6; p++ {
			if b.CheckersOn(p, White) >= 2 {
				n++
			}
		}
		return n
	}
	for p := 19; p <= 24; p++ {
		if b.CheckersOn(p, Black) >= 2 {
			n++
		}
	}
	return n
}

func longestMadeRun(b *Board, c Color) int {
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
	return best
}

func raceProbs(b *Board) Probs {
	if bothAllHome(b) {
		return bearoffRaceProbs(b)
	}
	return epcRaceProbs(b)
}

func epcRaceProbs(b *Board) Probs {
	wE := effectivePips(b, White)
	bE := effectivePips(b, Black)
	w := raceWinProb(wE, bE)
	g := 0.0
	if b.OffBlack == 0 {
		g = raceWinProb(wE, firstOffEPC(b, Black))
		if g > w {
			g = w
		}
	}
	lg := 0.0
	if b.OffWhite == 0 {
		lg = raceWinProb(bE, firstOffEPC(b, White))
		lose := 1 - w
		if lg > lose {
			lg = lose
		}
	}
	bgRate := backgammonGivenGammon(b, White)
	lbgRate := backgammonGivenGammon(b, Black)
	return Probs{
		Win:        w,
		Gammon:     g,
		Bg:         g * bgRate,
		LoseGammon: lg,
		LoseBg:     lg * lbgRate,
	}
}

func effectivePips(b *Board, c Color) float64 {
	on := 15 - int(b.Off(c))
	if on <= 0 {
		return 0
	}
	return float64(b.PipCount(c)) + 0.6*float64(on)
}

// firstOffEPC is a rough effective pip count until c bears off one checker.
func firstOffEPC(b *Board, c Color) float64 {
	if b.Off(c) > 0 {
		return 0
	}
	homePips := 0.0
	if c == White {
		homePips += float64(b.BarWhite) * 19
		for p := 7; p <= 24; p++ {
			n := float64(b.CheckersOn(p, White))
			if n == 0 {
				continue
			}
			homePips += n * float64(p-6)
		}
		if homePips == 0 {
			for p := 6; p >= 1; p-- {
				if b.CheckersOn(p, White) > 0 {
					return float64(p) + 2
				}
			}
			return 0
		}
		return homePips + 6
	}
	homePips += float64(b.BarBlack) * 19
	for p := 1; p <= 18; p++ {
		n := float64(b.CheckersOn(p, Black))
		if n == 0 {
			continue
		}
		homePips += n * float64(19-p)
	}
	if homePips == 0 {
		for p := 19; p <= 24; p++ {
			if b.CheckersOn(p, Black) > 0 {
				return float64(25-p) + 2
			}
		}
		return 0
	}
	return homePips + 6
}

func raceWinProb(myE, oppE float64) float64 {
	if myE <= 0 {
		return 1
	}
	if oppE <= 0 {
		return 0
	}
	const pipsPerRoll = 8.1667
	myR := myE / pipsPerRoll
	oppR := oppE / pipsPerRoll
	sd := math.Sqrt(myR+oppR) * 0.9
	if sd < 0.35 {
		sd = 0.35
	}
	return clamp01(normCDF((oppR - myR) / sd))
}

func normCDF(z float64) float64 {
	return 0.5 * (1 + math.Erf(z/math.Sqrt2))
}

func clamp01(x float64) float64 {
	if x < 0 {
		return 0
	}
	if x > 1 {
		return 1
	}
	return x
}

func (p Probs) normalize() Probs {
	p.Win = clamp01(p.Win)
	lose := 1 - p.Win
	if p.Gammon < 0 {
		p.Gammon = 0
	}
	if p.Gammon > p.Win {
		p.Gammon = p.Win
	}
	if p.Bg < 0 {
		p.Bg = 0
	}
	if p.Bg > p.Gammon {
		p.Bg = p.Gammon
	}
	if p.LoseGammon < 0 {
		p.LoseGammon = 0
	}
	if p.LoseGammon > lose {
		p.LoseGammon = lose
	}
	if p.LoseBg < 0 {
		p.LoseBg = 0
	}
	if p.LoseBg > p.LoseGammon {
		p.LoseBg = p.LoseGammon
	}
	return p
}
