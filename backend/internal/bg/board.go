package bg

import (
	"fmt"
	"strings"
)

// White moves 24→1 (home 1–6). Black moves 1→24 (home 19–24).
// Human is White by default; a session may sit as Black.

type Color int8

const (
	None  Color = 0
	White Color = 1
	Black Color = 2
)

func (c Color) Opp() Color {
	if c == White {
		return Black
	}
	if c == Black {
		return White
	}
	return None
}

func (c Color) String() string {
	switch c {
	case White:
		return "white"
	case Black:
		return "black"
	default:
		return "none"
	}
}

// Board is a position: checkers, the doubling cube, and the XGID match fields.
// Points[1]..Points[24]: positive = White count, negative = Black count.
// CubeValue is 1, 2, 4, ..., 64 (0 means 1). CubeOwner is centre, white, or black.
// MatchLength 0 is a money game. ScoreWhite is the bottom player (White).
// Crawford is the XGID flag for this game: no doubling. Rules is the money-game
// rules field (0 none, 1 Jacoby, 2 beavers, 3 both) and is ignored when MatchLength > 0.
type Board struct {
	Points      [25]int8 // 1–24
	BarWhite    int8
	BarBlack    int8
	OffWhite    int8
	OffBlack    int8
	Turn        Color
	CubeValue   int8
	CubeOwner   CubeOwner
	MatchLength int
	ScoreWhite  int
	ScoreBlack  int
	Crawford    bool
	Rules       int
	// Dice are the two rolled faces (both set even on doubles).
	// Remaining is the unused values for the current turn (length 0–4).
	Dice      [2]int8
	Remaining []int8
}

// NewStartingBoard returns the standard opening position. Turn/dice unset.
func NewStartingBoard() Board {
	var b Board
	// White: 2 on 24, 5 on 13, 3 on 8, 5 on 6
	b.Points[24] = 2
	b.Points[13] = 5
	b.Points[8] = 3
	b.Points[6] = 5
	// Black: 2 on 1, 5 on 12, 3 on 17, 5 on 19
	b.Points[1] = -2
	b.Points[12] = -5
	b.Points[17] = -3
	b.Points[19] = -5
	b.CubeValue = 1
	b.CubeOwner = CubeCentre
	b.Rules = RuleJacoby
	return b
}

func (b *Board) Count(c Color) int {
	n := 0
	for p := 1; p <= 24; p++ {
		v := b.Points[p]
		if c == White && v > 0 {
			n += int(v)
		}
		if c == Black && v < 0 {
			n += int(-v)
		}
	}
	if c == White {
		n += int(b.BarWhite + b.OffWhite)
	} else {
		n += int(b.BarBlack + b.OffBlack)
	}
	return n
}

func (b *Board) CheckersOn(p int, c Color) int8 {
	if p < 1 || p > 24 {
		return 0
	}
	v := b.Points[p]
	if c == White && v > 0 {
		return v
	}
	if c == Black && v < 0 {
		return -v
	}
	return 0
}

func (b *Board) Bar(c Color) int8 {
	if c == White {
		return b.BarWhite
	}
	return b.BarBlack
}

func (b *Board) Off(c Color) int8 {
	if c == White {
		return b.OffWhite
	}
	return b.OffBlack
}

func (b *Board) SetBar(c Color, n int8) {
	if c == White {
		b.BarWhite = n
	} else {
		b.BarBlack = n
	}
}

func (b *Board) SetOff(c Color, n int8) {
	if c == White {
		b.OffWhite = n
	} else {
		b.OffBlack = n
	}
}

func (b *Board) Winner() Color {
	if b.OffWhite >= 15 {
		return White
	}
	if b.OffBlack >= 15 {
		return Black
	}
	return None
}

// PipCount is the race metric for c.
func (b *Board) PipCount(c Color) int {
	pips := 0
	if c == White {
		pips += int(b.BarWhite) * 25
		for p := 1; p <= 24; p++ {
			if b.Points[p] > 0 {
				pips += int(b.Points[p]) * p
			}
		}
	} else {
		pips += int(b.BarBlack) * 25
		for p := 1; p <= 24; p++ {
			if b.Points[p] < 0 {
				pips += int(-b.Points[p]) * (25 - p)
			}
		}
	}
	return pips
}

// Clone deep-copies Remaining.
func (b Board) Clone() Board {
	r := make([]int8, len(b.Remaining))
	copy(r, b.Remaining)
	b.Remaining = r
	return b
}

func (b Board) String() string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "Turn=%s Dice=%v Rem=%v Cube=%d@%s BarW=%d BarB=%d OffW=%d OffB=%d\n",
		b.Turn, b.Dice, b.Remaining, b.normalizedCube(), b.CubeOwner, b.BarWhite, b.BarBlack, b.OffWhite, b.OffBlack)
	for p := 24; p >= 1; p-- {
		fmt.Fprintf(&sb, "%2d:%3d  ", p, b.Points[p])
		if p%6 == 1 {
			sb.WriteByte('\n')
		}
	}
	return sb.String()
}
