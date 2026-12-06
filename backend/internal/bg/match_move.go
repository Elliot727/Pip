package bg

// MatchMove returns the legal full turn that matches GNU-style hops.
// A hop may skip intermediate points (24/13 for 6-5). An empty hop list
// is a pass (Cannot Move).
func (b Board) MatchMove(hops []Play) (Move, error) {
	legal := b.LegalMoves()
	if len(hops) == 0 {
		for _, m := range legal {
			if len(m.Plays) == 0 {
				return m, nil
			}
		}
		return Move{}, errIllegal
	}
	for _, m := range legal {
		if moveCoversHops(m, hops) {
			return m, nil
		}
	}
	return Move{}, errIllegal
}

func moveCoversHops(m Move, hops []Play) bool {
	unused := append([]Play(nil), m.Plays...)
	for _, h := range hops {
		next, ok := consumePath(unused, h.From, h.To)
		if !ok {
			return false
		}
		unused = next
	}
	return len(unused) == 0
}

func consumePath(plays []Play, from, to int8) ([]Play, bool) {
	for i, p := range plays {
		if p.From != from {
			continue
		}
		rest := append(append([]Play{}, plays[:i]...), plays[i+1:]...)
		if p.To == to {
			return rest, true
		}
		if next, ok := consumePath(rest, p.To, to); ok {
			return next, true
		}
	}
	return nil, false
}
