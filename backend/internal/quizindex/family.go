package quizindex

import "github.com/Elliot727/pip-backend/internal/bg"

// ClassifyFamily returns "", "race", "backgame", "holding", "prime", "blitz"
// or "opening". First match wins; unclear contact positions return "".
func ClassifyFamily(b bg.Board) string {
	if isRace(b) {
		return "race"
	}
	if isBackgame(b) {
		return "backgame"
	}
	if isHolding(b) {
		return "holding"
	}
	if isPrimeFamily(b) {
		return "prime"
	}
	if isBlitz(b) {
		return "blitz"
	}
	if isOpening(b) {
		return "opening"
	}
	return ""
}

func turnSide(b bg.Board) bg.Color {
	if b.Turn == bg.Black {
		return bg.Black
	}
	return bg.White
}

func madePoint(b bg.Board, p int, side bg.Color) bool {
	return b.CheckersOn(p, side) >= 2
}

func oppHomeRange(side bg.Color) (lo, hi int) {
	if side == bg.White {
		return 19, 24
	}
	return 1, 6
}

func homeRange(side bg.Color) (lo, hi int) {
	if side == bg.White {
		return 1, 6
	}
	return 19, 24
}

func holdingAnchors(side bg.Color) []int {
	if side == bg.White {
		return []int{21, 20, 18}
	}
	return []int{4, 5, 7}
}

func isRace(b bg.Board) bool {
	if !bg.HasContact(&b) {
		return true
	}
	// Late running game: both sides homeward, nobody on the bar, nobody in
	// the opponent's home. Pure no-contact is rare in the seedquiz harvest.
	if b.BarWhite > 0 || b.BarBlack > 0 {
		return false
	}
	if b.PipCount(bg.White) > 80 || b.PipCount(bg.Black) > 80 {
		return false
	}
	for p := 19; p <= 24; p++ {
		if b.CheckersOn(p, bg.White) > 0 {
			return false
		}
	}
	for p := 1; p <= 6; p++ {
		if b.CheckersOn(p, bg.Black) > 0 {
			return false
		}
	}
	return true
}

func isBackgame(b bg.Board) bool {
	side := turnSide(b)
	lo, hi := oppHomeRange(side)
	n := 0
	for p := lo; p <= hi; p++ {
		if madePoint(b, p, side) {
			n++
		}
	}
	if n < 2 {
		return false
	}
	return b.PipCount(side)-b.PipCount(side.Opp()) >= 40
}

func isHolding(b bg.Board) bool {
	side := turnSide(b)
	n := 0
	for _, p := range holdingAnchors(side) {
		if madePoint(b, p, side) {
			n++
		}
	}
	if n != 1 {
		return false
	}
	return b.PipCount(side) > b.PipCount(side.Opp())
}

func isPrimeFamily(b bg.Board) bool {
	return trappingPrime(b, bg.White) || trappingPrime(b, bg.Black)
}

func trappingPrime(b bg.Board, side bg.Color) bool {
	run, lo := 0, 0
	for p := 1; p <= 24; p++ {
		if madePoint(b, p, side) {
			if run == 0 {
				lo = p
			}
			run++
			if run >= 3 && primeTraps(b, side, lo, p) {
				return true
			}
			continue
		}
		run = 0
	}
	return false
}

func primeTraps(b bg.Board, side bg.Color, lo, hi int) bool {
	opp := side.Opp()
	if b.Bar(opp) > 0 {
		return true
	}
	if side == bg.White {
		for p := 1; p < lo; p++ {
			if b.CheckersOn(p, opp) > 0 {
				return true
			}
		}
		return false
	}
	for p := hi + 1; p <= 24; p++ {
		if b.CheckersOn(p, opp) > 0 {
			return true
		}
	}
	return false
}

func isBlitz(b bg.Board) bool {
	if b.BarWhite >= 2 || b.BarBlack >= 2 {
		return true
	}
	return closedHomeAttack(b, bg.White) || closedHomeAttack(b, bg.Black)
}

func closedHomeAttack(b bg.Board, side bg.Color) bool {
	lo, hi := homeRange(side)
	opp := side.Opp()
	closed := 0
	blot := false
	for p := lo; p <= hi; p++ {
		if madePoint(b, p, side) {
			closed++
			continue
		}
		if b.CheckersOn(p, opp) == 1 {
			blot = true
		}
	}
	if closed < 4 {
		return false
	}
	return blot || b.Bar(opp) > 0
}

func isOpening(b bg.Board) bool {
	if b.PipCount(bg.White) < 155 || b.PipCount(bg.Black) < 155 {
		return false
	}
	if b.OffWhite > 0 || b.OffBlack > 0 {
		return false
	}
	return startingCheckers(b, bg.White) >= 8 && startingCheckers(b, bg.Black) >= 8
}

func startingCheckers(b bg.Board, side bg.Color) int {
	pts := []int{24, 13, 8, 6}
	if side == bg.Black {
		pts = []int{1, 12, 17, 19}
	}
	n := 0
	for _, p := range pts {
		n += int(b.CheckersOn(p, side))
	}
	return n
}
