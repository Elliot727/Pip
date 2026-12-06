package bg

// Play is one checker hop (from→to). From 0 = bar. To 0 = bear off.
type Play struct {
	From int8 `json:"from"`
	To   int8 `json:"to"`
}

// Move is a full turn: ordered plays using the dice.
type Move struct {
	Plays []Play `json:"plays"`
}

// SetDice sets faces and Remaining (doubles → 4 uses).
func (b *Board) SetDice(d1, d2 int8) {
	b.Dice = [2]int8{d1, d2}
	if d1 == d2 {
		b.Remaining = []int8{d1, d1, d1, d1}
	} else {
		b.Remaining = []int8{d1, d2}
	}
}

// LegalMoves returns all distinct full turns that use the maximum number of dice.
func (b Board) LegalMoves() []Move {
	if b.Turn == None || len(b.Remaining) == 0 {
		return nil
	}
	n0 := len(b.Remaining)
	if n0 > 4 {
		n0 = 4
	}
	var rem [4]int8
	copy(rem[:], b.Remaining)

	working := b
	plays := make([]Play, 0, 4)
	best := make([][]Play, 0, 32)
	bestLen := 0

	save := func() {
		n := len(plays)
		if n < bestLen {
			return
		}
		if n > bestLen {
			bestLen = n
			best = best[:0]
		}
		cp := make([]Play, n)
		copy(cp, plays)
		best = append(best, cp)
	}

	var rec func(n int)
	rec = func(n int) {
		advanced := false
		for i := 0; i < n; i++ {
			die := rem[i]
			skip := false
			for j := 0; j < i; j++ {
				if rem[j] == die {
					skip = true
					break
				}
			}
			if skip {
				continue
			}
			opts := working.partialPlays(die)
			if len(opts) == 0 {
				continue
			}
			advanced = true
			rem[i], rem[n-1] = rem[n-1], rem[i]
			for _, pl := range opts {
				hit := working.applyPlay(pl)
				plays = append(plays, pl)
				if n == 1 {
					save()
				} else {
					rec(n - 1)
				}
				plays = plays[:len(plays)-1]
				working.undoPlay(pl, hit)
			}
			rem[i], rem[n-1] = rem[n-1], rem[i]
		}
		if !advanced && len(plays) > 0 {
			save()
		}
	}
	rec(n0)

	// If only one die is usable among two unequal dice, keep the higher.
	if n0 == 2 && rem[0] != rem[1] && bestLen == 1 {
		hi := rem[0]
		if rem[1] > hi {
			hi = rem[1]
		}
		filtered := best[:0]
		for _, p := range best {
			if dieUsed(p[0]) == hi {
				filtered = append(filtered, p)
			}
		}
		if len(filtered) > 0 {
			best = filtered
		}
	}

	seen := make(map[string]bool, len(best))
	out := make([]Move, 0, len(best))
	for _, p := range best {
		key := moveKey(p)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, Move{Plays: p})
	}
	if len(out) == 0 {
		return []Move{{Plays: nil}}
	}
	return out
}

func dieUsed(p Play) int8 {
	if p.From == 0 {
		// enter: white to = 25-die → die = 25-to; black to = die
		if p.To >= 19 {
			return 25 - p.To
		}
		return p.To
	}
	if p.To == 0 {
		// bear off: distance may be >= die
		if p.From <= 6 {
			return p.From // white; actual die may be higher — handled in apply
		}
		return 25 - p.From
	}
	if p.From > p.To {
		return p.From - p.To // white
	}
	return p.To - p.From
}

func moveKey(plays []Play) string {
	b := make([]byte, 0, len(plays)*6)
	for _, p := range plays {
		b = append(b, byte(p.From), '>', byte(p.To), ';')
	}
	return string(b)
}

// partialPlays lists single hops for one die value.
func (b *Board) partialPlays(die int8) []Play {
	c := b.Turn
	if b.Bar(c) > 0 {
		return b.enterPlays(die)
	}
	var plays []Play
	// Bear off if all in home
	if b.canBearOff(c) {
		plays = append(plays, b.bearOffPlays(die)...)
	}
	// Normal moves
	for p := int8(1); p <= 24; p++ {
		if b.CheckersOn(int(p), c) == 0 {
			continue
		}
		to := destPoint(c, p, die)
		if to < 1 || to > 24 {
			continue // bearing handled above
		}
		if b.canLand(c, to) {
			plays = append(plays, Play{From: p, To: to})
		}
	}
	return plays
}

func destPoint(c Color, from, die int8) int8 {
	if c == White {
		return from - die
	}
	return from + die
}

func (b *Board) enterPlays(die int8) []Play {
	c := b.Turn
	var to int8
	if c == White {
		to = 25 - die // enter on 24..19
	} else {
		to = die // enter on 1..6
	}
	if b.canLand(c, to) {
		return []Play{{From: 0, To: to}}
	}
	return nil
}

func (b *Board) canLand(c Color, to int8) bool {
	if to < 1 || to > 24 {
		return false
	}
	v := b.Points[to]
	if c == White {
		// blocked by 2+ black
		return v > -2
	}
	return v < 2
}

// canBearOff is true only when all 15 checkers are in the home board
// (White: points 1–6; Black: 19–24) and none on the bar.
// Note: home board is the last 6 points, not the entire half of the board (1–12).
func (b *Board) canBearOff(c Color) bool {
	if b.Bar(c) > 0 {
		return false
	}
	home := 0
	if c == White {
		for p := 1; p <= 6; p++ {
			if b.Points[p] > 0 {
				home += int(b.Points[p])
			}
		}
		// any white outside 1–6?
		for p := 7; p <= 24; p++ {
			if b.Points[p] > 0 {
				return false
			}
		}
		return home+int(b.OffWhite) == 15
	}
	for p := 19; p <= 24; p++ {
		if b.Points[p] < 0 {
			home += int(-b.Points[p])
		}
	}
	for p := 1; p <= 18; p++ {
		if b.Points[p] < 0 {
			return false
		}
	}
	return home+int(b.OffBlack) == 15
}

// CanBearOff reports whether all 15 of c's checkers are in the home board
// and none are on the bar.
func (b *Board) CanBearOff(c Color) bool { return b.canBearOff(c) }

func (b *Board) bearOffPlays(die int8) []Play {
	c := b.Turn
	var plays []Play
	if c == White {
		// Exact point die
		from := die
		if from >= 1 && from <= 6 && b.Points[from] > 0 {
			plays = append(plays, Play{From: from, To: 0})
			return plays // exact always preferred path; also allow only exact when present
		}
		// Higher die: bear from highest occupied if no checker on die..6 exact rule:
		// may bear off from point p if die >= p and no checkers on points > p (higher points)
		if die >= 1 && die <= 6 {
			// if any checker on point > die within home, cannot use overshoot from lower
			for p := die + 1; p <= 6; p++ {
				if b.Points[p] > 0 {
					return nil
				}
			}
			// bear from highest occupied ≤ die
			for p := die; p >= 1; p-- {
				if b.Points[p] > 0 {
					plays = append(plays, Play{From: int8(p), To: 0})
					break
				}
			}
		}
		return plays
	}
	// Black home 19–24: die 1 → point 24 (1-pip), die 6 → point 19 (6-pip).
	// Same rules as White, mirrored:
	//   1) exact point if occupied
	//   2) else if any man further from off than the die-point, cannot bear
	//      (those are points with higher pip count = lower indices than exact)
	//   3) else bear from the furthest-back occupied point with pip ≤ die
	//      (first occupied scanning exact → 24)
	exact := 25 - die
	if exact >= 19 && exact <= 24 && b.Points[exact] < 0 {
		plays = append(plays, Play{From: exact, To: 0})
		return plays
	}
	if die >= 1 && die <= 6 && exact >= 19 && exact <= 24 {
		// Men behind the die-point (further from off): must move those instead.
		for p := int8(19); p < exact; p++ {
			if b.Points[p] < 0 {
				return nil
			}
		}
		// Overshoot: bear furthest-back man among points with pip ≤ die (p ≥ exact).
		for p := exact; p <= 24; p++ {
			if b.Points[p] < 0 {
				plays = append(plays, Play{From: p, To: 0})
				break
			}
		}
	}
	return plays
}

func (b *Board) applyPlay(pl Play) bool {
	c := b.Turn
	if pl.From == 0 {
		b.SetBar(c, b.Bar(c)-1)
	} else if c == White {
		b.Points[pl.From]--
	} else {
		b.Points[pl.From]++
	}
	if pl.To == 0 {
		b.SetOff(c, b.Off(c)+1)
		return false
	}
	hit := false
	if c == White && b.Points[pl.To] == -1 {
		b.Points[pl.To] = 0
		b.BarBlack++
		hit = true
	} else if c == Black && b.Points[pl.To] == 1 {
		b.Points[pl.To] = 0
		b.BarWhite++
		hit = true
	}
	if c == White {
		b.Points[pl.To]++
	} else {
		b.Points[pl.To]--
	}
	return hit
}

func (b *Board) undoPlay(pl Play, hit bool) {
	c := b.Turn
	if pl.To == 0 {
		b.SetOff(c, b.Off(c)-1)
	} else {
		if c == White {
			b.Points[pl.To]--
		} else {
			b.Points[pl.To]++
		}
		if hit {
			if c == White {
				b.Points[pl.To] = -1
				b.BarBlack--
			} else {
				b.Points[pl.To] = 1
				b.BarWhite--
			}
		}
	}
	if pl.From == 0 {
		b.SetBar(c, b.Bar(c)+1)
	} else if c == White {
		b.Points[pl.From]++
	} else {
		b.Points[pl.From]--
	}
}

// ApplyMove applies a full turn if it matches a legal move. Updates Remaining to empty.
func (b *Board) ApplyMove(m Move) error {
	legal := b.LegalMoves()
	key := moveKey(m.Plays)
	ok := false
	for _, lm := range legal {
		if moveKey(lm.Plays) == key {
			ok = true
			break
		}
	}
	// Allow empty pass only if legal includes empty
	if !ok {
		// also accept plays in equivalent order? generation order is canonical
		return errIllegal
	}
	for _, pl := range m.Plays {
		b.applyPlay(pl)
	}
	b.Remaining = nil
	return nil
}

// ApplyMoveForced applies without re-checking (for bot internal use after generation).
func (b *Board) ApplyMoveForced(m Move) {
	for _, pl := range m.Plays {
		b.applyPlay(pl)
	}
	b.Remaining = nil
}

// AfterLegalPlays returns the board after plays when they match a LegalMoves
// result (by checkers, not play order). Empty plays are only a pass.
func AfterLegalPlays(b Board, plays []Play) (Board, error) {
	if len(plays) > 4 {
		return Board{}, ErrTooManyPlays
	}
	for _, p := range plays {
		if p.From < 0 || p.From > 24 || p.To < 0 || p.To > 24 {
			return Board{}, errIllegal
		}
	}
	got := b.Clone()
	got.ApplyMoveForced(Move{Plays: plays})
	for _, lm := range b.LegalMoves() {
		next := b.Clone()
		next.ApplyMoveForced(lm)
		if next.Points != got.Points ||
			next.BarWhite != got.BarWhite ||
			next.BarBlack != got.BarBlack ||
			next.OffWhite != got.OffWhite ||
			next.OffBlack != got.OffBlack {
			continue
		}
		next.Turn = b.Turn.Opp()
		next.Dice = [2]int8{}
		next.Remaining = nil
		return next, nil
	}
	return Board{}, errIllegal
}

var (
	errIllegal      = &moveError{"illegal move"}
	ErrTooManyPlays = &moveError{"at most 4 plays"}
)

type moveError struct{ s string }

func (e *moveError) Error() string { return e.s }
