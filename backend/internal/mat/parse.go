// Package mat parses Jellyfish / GNU Backgammon .mat match text.
//
// Player 1 (left column) is White, the human in Pip. Moves are written from
// each player's own 24→1 numbering and converted to Pip points.
//
// Cube actions (Doubles / Takes / Drops / beavers) are parsed so replay can
// skip them. Checker search is still cubeless; imported games keep cube 1.
// A drop ends the game for the player who offered the double.
package mat

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/Elliot727/pip-backend/internal/bg"
)

const (
	ActEmpty = iota
	ActPlay
	ActPass
	ActDouble
	ActTake
	ActDrop
	ActWin
)

type File struct {
	MatchLength int
	Games       []Game
}

type Game struct {
	Number     int
	WhiteName  string
	BlackName  string
	WhiteScore int
	BlackScore int
	Plies      []Ply
}

type Ply struct {
	Number int
	Side   bg.Color
	Kind   int
	D1, D2 int8
	Hops   []bg.Play
	Raw    string
	Points int
	Cube   int
}

var (
	reGame      = regexp.MustCompile(`(?i)^\s*Game\s+(\d+)`)
	reMatch     = regexp.MustCompile(`(?i)^\s*(\d+)\s+points?\s+match`)
	reMove      = regexp.MustCompile(`^\s*(\d+)\)(.*)$`)
	reScores    = regexp.MustCompile(`^(.+?)\s*:\s*(-?\d+)\s{2,}(.+?)\s*:\s*(-?\d+)\s*$`)
	reDice      = regexp.MustCompile(`^([1-6])([1-6]):\s*(.*)$`)
	reWins      = regexp.MustCompile(`(?i)wins\s+(?:a\s+(?:single|gammon|backgammon)\s+(?:game\s+)?)?(\d+)\s+points?`)
	reDoubles   = regexp.MustCompile(`(?i)^doubles(?:\s*=>\s*(\d+))?\s*$`)
	reTake      = regexp.MustCompile(`(?i)^takes?\s*$`)
	reDrop      = regexp.MustCompile(`(?i)^(drops?|rejects?)\s*$`)
	reBeaver    = regexp.MustCompile(`(?i)^beavers?\s*$`)
	rePass      = regexp.MustCompile(`(?i)^cannot\s+move\s*$`)
	reSideSplit = regexp.MustCompile(`\s{2,}`)
)

// Parse reads a .mat match file. It does not replay moves.
func Parse(text string) (*File, error) {
	if strings.IndexByte(text, 0) >= 0 {
		return nil, fmt.Errorf("binary match file is not supported")
	}
	out := &File{}
	var cur *Game
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	for i, line := range lines {
		loc := i + 1
		trim := strings.TrimSpace(line)
		if trim == "" || strings.HasPrefix(trim, "#") {
			continue
		}
		if m := reMatch.FindStringSubmatch(trim); m != nil {
			n, _ := strconv.Atoi(m[1])
			out.MatchLength = n
			continue
		}
		if reGame.MatchString(trim) {
			n, _ := strconv.Atoi(reGame.FindStringSubmatch(trim)[1])
			out.Games = append(out.Games, Game{Number: n, WhiteName: "White", BlackName: "Black"})
			cur = &out.Games[len(out.Games)-1]
			continue
		}
		if m := reScores.FindStringSubmatch(trim); m != nil {
			if cur == nil {
				out.Games = append(out.Games, Game{Number: len(out.Games) + 1})
				cur = &out.Games[len(out.Games)-1]
			}
			cur.WhiteName = strings.TrimSpace(m[1])
			cur.WhiteScore, _ = strconv.Atoi(m[2])
			cur.BlackName = strings.TrimSpace(m[3])
			cur.BlackScore, _ = strconv.Atoi(m[4])
			continue
		}
		if m := reMove.FindStringSubmatch(line); m != nil {
			if cur == nil {
				return nil, fmt.Errorf("line %d: move before Game", loc)
			}
			num, _ := strconv.Atoi(m[1])
			left, right := splitSides(m[2])
			if err := appendActions(cur, num, left, right); err != nil {
				return nil, fmt.Errorf("game %d move %d: %w", cur.Number, num, err)
			}
			continue
		}
		if cur != nil && len(cur.Plies) > 0 {
			act, err := parseAction(trim)
			if err != nil {
				return nil, fmt.Errorf("game %d line %d: %w", cur.Number, loc, err)
			}
			if act.Kind == ActTake || act.Kind == ActDrop {
				prev := cur.Plies[len(cur.Plies)-1]
				side := bg.White
				if prev.Side == bg.White {
					side = bg.Black
				}
				act.Number = prev.Number
				act.Side = side
				cur.Plies = append(cur.Plies, act)
				continue
			}
		}
		return nil, fmt.Errorf("line %d: unrecognized text %q", loc, trim)
	}
	if len(out.Games) == 0 {
		return nil, fmt.Errorf("no games in file")
	}
	for i := range out.Games {
		if len(out.Games[i].Plies) == 0 {
			return nil, fmt.Errorf("game %d: no moves", out.Games[i].Number)
		}
	}
	return out, nil
}

func splitSides(rest string) (left, right string) {
	raw := strings.TrimRight(rest, " \t")
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", ""
	}
	parts := reSideSplit.Split(trimmed, 2)
	if len(parts) == 1 {
		leading := len(raw) - len(strings.TrimLeft(raw, " \t"))
		if leading >= 10 {
			return "", parts[0]
		}
		return parts[0], ""
	}
	return parts[0], parts[1]
}

func appendActions(g *Game, num int, left, right string) error {
	for i, raw := range []string{left, right} {
		side := bg.White
		if i == 1 {
			side = bg.Black
		}
		act, err := parseAction(raw)
		if err != nil {
			return err
		}
		if act.Kind == ActEmpty {
			continue
		}
		act.Number = num
		act.Side = side
		if act.Kind == ActPlay {
			hops, err := parseHops(act.Raw, side)
			if err != nil {
				return err
			}
			act.Hops = hops
		}
		g.Plies = append(g.Plies, act)
	}
	return nil
}

func parseAction(s string) (Ply, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return Ply{Kind: ActEmpty}, nil
	}
	if m := reDoubles.FindStringSubmatch(s); m != nil {
		n := 2
		if m[1] != "" {
			n, _ = strconv.Atoi(m[1])
		}
		return Ply{Kind: ActDouble, Cube: n, Raw: s}, nil
	}
	if reTake.MatchString(s) || reBeaver.MatchString(s) {
		return Ply{Kind: ActTake, Raw: s}, nil
	}
	if reDrop.MatchString(s) {
		return Ply{Kind: ActDrop, Raw: s}, nil
	}
	if reWins.MatchString(s) {
		m := reWins.FindStringSubmatch(s)
		n, _ := strconv.Atoi(m[1])
		return Ply{Kind: ActWin, Points: n, Raw: s}, nil
	}
	if m := reDice.FindStringSubmatch(s); m != nil {
		d1, _ := strconv.Atoi(m[1])
		d2, _ := strconv.Atoi(m[2])
		rest := strings.TrimSpace(m[3])
		if rest == "" {
			return Ply{}, fmt.Errorf("missing play for %s%s", m[1], m[2])
		}
		if rePass.MatchString(rest) {
			return Ply{Kind: ActPass, D1: int8(d1), D2: int8(d2), Raw: rest}, nil
		}
		return Ply{Kind: ActPlay, D1: int8(d1), D2: int8(d2), Raw: rest}, nil
	}
	return Ply{}, fmt.Errorf("unrecognized action %q", s)
}

func parseHops(raw string, side bg.Color) ([]bg.Play, error) {
	fields := strings.Fields(raw)
	var hops []bg.Play
	for _, tok := range fields {
		path, n, err := parseToken(tok)
		if err != nil {
			return nil, err
		}
		converted := make([]int8, len(path))
		for i, p := range path {
			converted[i] = toPip(side, p)
		}
		for range n {
			for i := 1; i < len(converted); i++ {
				hops = append(hops, bg.Play{From: converted[i-1], To: converted[i]})
			}
		}
	}
	return hops, nil
}

func parseToken(s string) (path []int8, n int, err error) {
	n = 1
	if i := strings.LastIndex(s, "("); i >= 0 && strings.HasSuffix(s, ")") {
		n, err = strconv.Atoi(s[i+1 : len(s)-1])
		if err != nil || n < 1 || n > 4 {
			return nil, 0, fmt.Errorf("bad multiplier in %s", s)
		}
		s = s[:i]
	}
	parts := strings.Split(s, "/")
	if len(parts) < 2 {
		return nil, 0, fmt.Errorf("bad play %s", s)
	}
	for _, p := range parts {
		p = strings.TrimSuffix(p, "*")
		v, err := pointName(p)
		if err != nil {
			return nil, 0, err
		}
		path = append(path, v)
	}
	return path, n, nil
}

func pointName(s string) (int8, error) {
	switch strings.ToLower(s) {
	case "bar", "25":
		return 0, nil
	case "off", "0":
		return 0, nil
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 1 || n > 24 {
		return 0, fmt.Errorf("bad point %s", s)
	}
	return int8(n), nil
}

func toPip(side bg.Color, playerPoint int8) int8 {
	if playerPoint == 0 {
		return 0
	}
	if side == bg.White {
		return playerPoint
	}
	return 25 - playerPoint
}
