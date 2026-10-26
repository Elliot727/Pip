package bg

import (
	"fmt"
	"strconv"
	"strings"
)

// XGID uses eXtreme Gammon style IDs:
//
//	XGID=<26 pos>:<cube>:<cubeOwner>:<turn>:<dice>:<scO>:<scX>:<crawford>:<matchLen>:<maxCube>
//
// Position (26 chars): points 1..24 (index 0..23), then X-bar (24), O-bar (25).
//   Uppercase A–O = X checkers (our Black), lowercase a–o = O (our White).
// Turn: 1 = O to play (White), -1 = X to play (Black).
// Dice: "00" none, "31" = 3 and 1, "66" doubles.

// EncodeXGID builds an XGID for the current board (money game defaults).
func EncodeXGID(b *Board) string {
	pos := make([]byte, 26)
	for i := 0; i < 26; i++ {
		pos[i] = '-'
	}
	for p := 1; p <= 24; p++ {
		v := b.Points[p]
		if v > 0 {
			pos[p-1] = byte('a' + v - 1) // O / White
		} else if v < 0 {
			pos[p-1] = byte('A' + (-v) - 1) // X / Black
		}
	}
	if b.BarBlack > 0 {
		pos[24] = byte('A' + b.BarBlack - 1)
	}
	if b.BarWhite > 0 {
		pos[25] = byte('a' + b.BarWhite - 1)
	}

	turn := 1
	if b.Turn == Black {
		turn = -1
	}
	dice := "00"
	if b.Dice[0] >= 1 && b.Dice[1] >= 1 {
		dice = fmt.Sprintf("%d%d", b.Dice[0], b.Dice[1])
	}

	// cube centered, money (matchLen 0), maxcube 10
	return fmt.Sprintf("XGID=%s:0:0:%d:%s:0:0:0:0:10", string(pos), turn, dice)
}

// ParseXGID loads a position into a Board. Off checkers are inferred (15 − on board − bar).
func ParseXGID(s string) (Board, error) {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "XGID=")
	s = strings.TrimPrefix(s, "xgid=")
	parts := strings.Split(s, ":")
	if len(parts) < 5 {
		return Board{}, fmt.Errorf("invalid XGID: need position and fields")
	}
	pos := parts[0]
	if len(pos) != 26 {
		return Board{}, fmt.Errorf("invalid XGID position length %d (want 26)", len(pos))
	}

	var b Board
	for i := 0; i < 24; i++ {
		n, color := decodePointChar(pos[i])
		if n == 0 {
			continue
		}
		p := i + 1
		if color == White {
			b.Points[p] = int8(n)
		} else {
			b.Points[p] = -int8(n)
		}
	}
	if n, color := decodePointChar(pos[24]); n > 0 {
		if color != Black {
			return Board{}, fmt.Errorf("X-bar char must be uppercase")
		}
		b.BarBlack = int8(n)
	}
	if n, color := decodePointChar(pos[25]); n > 0 {
		if color != White {
			return Board{}, fmt.Errorf("O-bar char must be lowercase")
		}
		b.BarWhite = int8(n)
	}

	// Off = 15 − on − bar
	onW, onB := 0, 0
	for p := 1; p <= 24; p++ {
		if b.Points[p] > 0 {
			onW += int(b.Points[p])
		} else if b.Points[p] < 0 {
			onB += int(-b.Points[p])
		}
	}
	onW += int(b.BarWhite)
	onB += int(b.BarBlack)
	if onW > 15 || onB > 15 {
		return Board{}, fmt.Errorf("too many checkers W=%d B=%d", onW, onB)
	}
	b.OffWhite = int8(15 - onW)
	b.OffBlack = int8(15 - onB)

	// turn
	turn, err := strconv.Atoi(parts[3])
	if err != nil {
		return Board{}, fmt.Errorf("bad turn field")
	}
	if turn >= 0 {
		b.Turn = White
	} else {
		b.Turn = Black
	}

	// dice
	dice := parts[4]
	if len(dice) >= 2 && dice != "00" {
		d1 := int8(dice[0] - '0')
		d2 := int8(dice[1] - '0')
		if d1 >= 1 && d1 <= 6 && d2 >= 1 && d2 <= 6 {
			b.SetDice(d1, d2)
		}
	}

	return b, nil
}

func decodePointChar(c byte) (n int, color Color) {
	if c == '-' {
		return 0, None
	}
	if c >= 'A' && c <= 'O' {
		return int(c - 'A' + 1), Black
	}
	if c >= 'a' && c <= 'o' {
		return int(c - 'a' + 1), White
	}
	return 0, None
}
