// Package quizindex extracts history quiz decisions from a gamelog.
package quizindex

import (
	"strings"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/gamelog"
)

// Decision is one blunder-bank position saved for source=mine|bot|mixed.
type Decision struct {
	Side      uint8
	XGID      string
	Dice      [2]int
	LossMilli uint16
	Tags      []string
}

func atBlunderBank(m uint16) bool {
	switch bg.GradeFromMilli(m) {
	case "doubtful", "error", "blunder":
		return true
	default:
		return false
	}
}

func playsFromLog(e gamelog.Event) []bg.Play {
	if len(e.Plays) == 0 {
		return nil
	}
	plays := make([]bg.Play, len(e.Plays))
	for i, p := range e.Plays {
		plays[i] = bg.Play{From: int8(p.From), To: int8(p.To)}
	}
	return plays
}

// FromLog replays a gamelog from the opening and keeps decisions at or above
// the blunder-bank cutoff when the side to move has more than one legal play.
// The first illegal logged turn drops the whole game, the same as the old
// scan: an XGID load is saved without its starting position.
func FromLog(log *gamelog.Log) []Decision {
	if log == nil {
		return nil
	}
	b := bg.NewStartingBoard()
	var out []Decision
	for _, e := range log.Events {
		if e.Kind != gamelog.KindTurn && e.Kind != gamelog.KindPass {
			continue
		}
		b.Turn = gamelog.ColorFromSide(e.Side)
		if e.D1 >= 1 && e.D1 <= 6 && e.D2 >= 1 && e.D2 <= 6 {
			b.SetDice(int8(e.D1), int8(e.D2))
		}
		next, err := bg.AfterLegalPlays(b, playsFromLog(e))
		if err != nil {
			return nil
		}
		if e.Kind == gamelog.KindTurn && e.Decision && atBlunderBank(e.LossMilli) && len(b.LegalMoves()) > 1 {
			snap := b.Clone()
			out = append(out, Decision{
				Side:      e.Side,
				XGID:      bg.EncodeXGID(&snap),
				Dice:      [2]int{int(e.D1), int(e.D2)},
				LossMilli: e.LossMilli,
				Tags:      MoveTags(b, [2]int{int(e.D1), int(e.D2)}, tagPlays(e)),
			})
		}
		b = next
	}
	return out
}

func tagPlays(e gamelog.Event) []bg.Play {
	if len(e.Candidates) > 0 && len(e.Candidates[0].Plays) > 0 {
		plays := make([]bg.Play, len(e.Candidates[0].Plays))
		for i, p := range e.Candidates[0].Plays {
			plays[i] = bg.Play{From: int8(p.From), To: int8(p.To)}
		}
		return plays
	}
	return playsFromLog(e)
}

// MoveTags are the coach labels for this play: hit, prime, race, bear off,
// anchor, and the rest. They match the labels the history coach uses.
func MoveTags(before bg.Board, dice [2]int, plays []bg.Play) []string {
	side := before.Turn
	opp := side.Opp()
	tags := map[string]struct{}{}
	add := func(tag string) { tags[tag] = struct{}{} }
	if dice[0] == dice[1] {
		add("DOUBLES")
	}
	if racePosition(before) {
		add("RACE")
	}
	if readyToBear(before, side) {
		add("BEAR OFF")
	}
	primeBefore := longestPrime(before, side)
	deep := deepestPoint(before, side)
	after := before.Clone()
	for _, p := range plays {
		if p.From == 0 {
			add("ENTER FROM BAR")
		}
		if p.To == 0 {
			add("BEAR OFF")
		}
		if p.To != 0 && after.CheckersOn(int(p.To), opp) == 1 {
			add("HIT")
		}
		if int(p.From) == deep && before.CheckersOn(deep, side) >= 2 && p.To != 0 {
			add("SPLIT")
		}
		if (side == bg.White && p.From >= 19 && p.To <= 18) || (side == bg.Black && p.From <= 6 && p.To >= 7) {
			add("ESCAPE")
		}
		after.ApplyMoveForced(bg.Move{Plays: []bg.Play{p}})
	}
	for p := 1; p <= 24; p++ {
		madeBefore := before.CheckersOn(p, side) >= 2
		madeAfter := after.CheckersOn(p, side) >= 2
		if !madeBefore && madeAfter {
			add("MAKE A POINT")
			if oppHome(p, side) {
				add("ANCHOR")
			}
		}
		if madeBefore && !madeAfter {
			add("BREAK A POINT")
		}
	}
	beforeBlots := blotCount(before, side)
	afterBlots := blotCount(after, side)
	if _, hit := tags["HIT"]; afterBlots < beforeBlots && !hit {
		add("SAFETY")
	}
	for _, p := range plays {
		if p.To != 0 && after.CheckersOn(int(p.To), side) == 1 && !homePoint(int(p.To), side) {
			add("BUILD")
			break
		}
	}
	if primeAfter := longestPrime(after, side); primeAfter >= 3 && primeAfter > primeBefore {
		add("PRIME")
	}
	if leavesShot(after, side) && (!leavesShot(before, side) || afterBlots > beforeBlots) {
		add("LEAVE A SHOT")
	}
	out := make([]string, 0, len(tags))
	for tag := range tags {
		out = append(out, tag)
	}
	return out
}

// JoinTags stores tags lowercase, newline-separated, for SQL tag filters.
func JoinTags(tags []string) string {
	if len(tags) == 0 {
		return ""
	}
	parts := make([]string, len(tags))
	for i, t := range tags {
		parts[i] = strings.ToLower(strings.TrimSpace(t))
	}
	return strings.Join(parts, "\n")
}

func homePoint(p int, side bg.Color) bool {
	if side == bg.White {
		return p >= 1 && p <= 6
	}
	return p >= 19 && p <= 24
}

func oppHome(p int, side bg.Color) bool {
	return homePoint(p, side.Opp())
}

func blotCount(b bg.Board, side bg.Color) int {
	n := 0
	for p := 1; p <= 24; p++ {
		if b.CheckersOn(p, side) == 1 {
			n++
		}
	}
	return n
}

func longestPrime(b bg.Board, side bg.Color) int {
	best, run := 0, 0
	for p := 1; p <= 24; p++ {
		if b.CheckersOn(p, side) >= 2 {
			run++
			if run > best {
				best = run
			}
			continue
		}
		run = 0
	}
	return best
}

func deepestPoint(b bg.Board, side bg.Color) int {
	if side == bg.White {
		best := 0
		for p := 1; p <= 24; p++ {
			if b.CheckersOn(p, side) > 0 && p > best {
				best = p
			}
		}
		return best
	}
	best := 25
	for p := 1; p <= 24; p++ {
		if b.CheckersOn(p, side) > 0 && p < best {
			best = p
		}
	}
	return best
}

func racePosition(b bg.Board) bool {
	if b.BarWhite != 0 || b.BarBlack != 0 {
		return false
	}
	highestWhite, lowestBlack := 0, 25
	for p := 1; p <= 24; p++ {
		if b.Points[p] > 0 && p > highestWhite {
			highestWhite = p
		}
		if b.Points[p] < 0 && p < lowestBlack {
			lowestBlack = p
		}
	}
	return highestWhite < lowestBlack
}

func readyToBear(b bg.Board, side bg.Color) bool {
	if b.Bar(side) > 0 || b.Off(side) >= 15 {
		return false
	}
	for p := 1; p <= 24; p++ {
		if b.CheckersOn(p, side) > 0 && !homePoint(p, side) {
			return false
		}
	}
	return true
}

func leavesShot(b bg.Board, side bg.Color) bool {
	opp := side.Opp()
	for blot := 1; blot <= 24; blot++ {
		if b.CheckersOn(blot, side) != 1 {
			continue
		}
		if b.Bar(opp) > 0 {
			entry := blot
			if opp == bg.White {
				entry = 25 - blot
			}
			if entry >= 1 && entry <= 6 {
				return true
			}
		}
		for from := 1; from <= 24; from++ {
			if b.CheckersOn(from, opp) == 0 {
				continue
			}
			distance := blot - from
			if opp == bg.White {
				distance = from - blot
			}
			if distance >= 1 && distance <= 6 {
				return true
			}
		}
	}
	return false
}
