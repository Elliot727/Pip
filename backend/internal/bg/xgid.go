package bg

import (
	"fmt"
	"strconv"
	"strings"
)

// XGID uses the eXtreme Gammon / GNU Backgammon layout:
//
//	XGID=<26 pos>:<cubeExp>:<cubeOwner>:<turn>:<dice>:<scoreBottom>:<scoreTop>:<rules>:<matchLen>:<maxCube>
//
// Position (26 chars):
//
//	[0]     Black bar (top). Lowercase a–p = 1–16, or '-'.
//	[1..24] Points 1..24. Uppercase A–P = White (bottom), lowercase a–p = Black.
//	[25]    White bar (bottom). Uppercase A–P = 1–16, or '-'.
//
// Turn: 1 = White to play (bottom), -1 = Black to play (top).
// Dice: "00" none, "31" = 3 and 1, "66" doubles.
// Cube exponent is log2 of the value (0 = 1, 1 = 2, …, 6 = 64).
// Cube position: 0 centred, 1 bottom (White), -1 top (Black).
// Score is bottom then top. Match length 0 is money.
// Rules, when the match length is 0: 0 none, 1 Jacoby, 2 beavers, 3 both.
// Those bits round-trip and money scoring honors them. Live games start as 1
// (Jacoby on, beavers off).
// When the match length is > 0 the same field is the Crawford flag: 1 means this game.
// Max cube is written as 10 and ignored on read.

// EncodeXGID builds an XGID. Cube, score, Crawford, and match length come from the board.
func EncodeXGID(b *Board) string {
	pos := make([]byte, 26)
	for i := 0; i < 26; i++ {
		pos[i] = '-'
	}
	// Index p is point p. White (bottom) is uppercase; Black (top) is lowercase.
	for p := 1; p <= 24; p++ {
		v := b.Points[p]
		if v > 0 {
			pos[p] = byte('A' + v - 1)
		} else if v < 0 {
			pos[p] = byte('a' + (-v) - 1)
		}
	}
	if b.BarBlack > 0 {
		pos[0] = byte('a' + b.BarBlack - 1)
	}
	if b.BarWhite > 0 {
		pos[25] = byte('A' + b.BarWhite - 1)
	}

	turn := 1
	if b.Turn == Black {
		turn = -1
	}
	dice := "00"
	if b.Dice[0] >= 1 && b.Dice[1] >= 1 {
		dice = fmt.Sprintf("%d%d", b.Dice[0], b.Dice[1])
	}
	exp, owner := b.cubeXGID()
	rules := b.Rules
	if b.MatchLength > 0 {
		rules = 0
		if b.Crawford {
			rules = 1
		}
	}
	// max cube 10. Pip does not vary it; readers may send 8 and we still re-encode 10.
	return fmt.Sprintf("XGID=%s:%d:%d:%d:%s:%d:%d:%d:%d:10",
		string(pos), exp, owner, turn, dice, b.ScoreWhite, b.ScoreBlack, rules, b.MatchLength)
}

// ParseXGID loads a position into a Board. Off checkers are inferred (15 − on board − bar).
func ParseXGID(s string) (Board, error) {
	return DecodeXGID(s)
}

// DecodeXGID parses an XGID. Field 4 is the side to move (1 White, -1 Black),
// separate from field 3, the cube owner.
func DecodeXGID(s string) (Board, error) {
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
	for i := 0; i < 26; i++ {
		n, color, err := decodePointChar(pos[i])
		if err != nil {
			return Board{}, err
		}
		if n == 0 {
			continue
		}
		switch i {
		case 0:
			if color != Black {
				return Board{}, fmt.Errorf("XGID black bar must be lowercase")
			}
			b.BarBlack = int8(n)
		case 25:
			if color != White {
				return Board{}, fmt.Errorf("XGID white bar must be uppercase")
			}
			b.BarWhite = int8(n)
		default:
			if color == White {
				b.Points[i] = int8(n)
			} else {
				b.Points[i] = -int8(n)
			}
		}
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

	// Field 2 is log2(cube). 0 = 1 … 6 = 64. Anything past 64 is not a money cube here.
	exp, err := strconv.Atoi(parts[1])
	if err != nil || exp < 0 || exp > 6 {
		return Board{}, fmt.Errorf("bad cube field %q", parts[1])
	}
	b.CubeValue = int8(1) << exp

	// Field 3: 0 centred, 1 bottom (White), -1 top (Black).
	owner, err := strconv.Atoi(parts[2])
	if err != nil || (owner != 0 && owner != 1 && owner != -1) {
		return Board{}, fmt.Errorf("bad cube owner %q", parts[2])
	}
	if exp == 0 && owner != 0 {
		return Board{}, fmt.Errorf("cube of 1 is centred")
	}
	switch owner {
	case 1:
		b.CubeOwner = CubeWhite
	case -1:
		b.CubeOwner = CubeBlack
	default:
		b.CubeOwner = CubeCentre
	}

	// turn: 1 = White (bottom), -1 = Black (top). Anything else is not an XGID turn.
	turn, err := strconv.Atoi(parts[3])
	if err != nil || (turn != 1 && turn != -1) {
		return Board{}, fmt.Errorf("bad turn field %q", parts[3])
	}
	if turn == 1 {
		b.Turn = White
	} else {
		b.Turn = Black
	}

	dice := parts[4]
	switch {
	case dice == "00":
		// no roll yet
	case len(dice) == 2 && dice[0] >= '1' && dice[0] <= '6' && dice[1] >= '1' && dice[1] <= '6':
		b.SetDice(int8(dice[0]-'0'), int8(dice[1]-'0'))
	default:
		return Board{}, fmt.Errorf("invalid XGID dice %q", dice)
	}

	if err := parseXGIDMatch(&b, parts); err != nil {
		return Board{}, err
	}
	return b, nil
}

// parseXGIDMatch reads score, rules/Crawford, and match length.
// Fields after the dice are optional so a short money id still parses.
func parseXGIDMatch(b *Board, parts []string) error {
	var err error
	if len(parts) > 5 {
		if b.ScoreWhite, err = parseXGIDNonNeg(parts[5], "score"); err != nil {
			return err
		}
	}
	if len(parts) > 6 {
		if b.ScoreBlack, err = parseXGIDNonNeg(parts[6], "score"); err != nil {
			return err
		}
	}
	rules := 0
	if len(parts) > 7 {
		if rules, err = parseXGIDNonNeg(parts[7], "rules"); err != nil {
			return err
		}
	}
	if len(parts) > 8 {
		if b.MatchLength, err = parseXGIDNonNeg(parts[8], "match length"); err != nil {
			return err
		}
		if err := ValidMatchLength(b.MatchLength); err != nil {
			return err
		}
	}
	// parts[9] is the max cube. It is not stored.
	if b.MatchLength > 0 {
		if rules != 0 && rules != 1 {
			return fmt.Errorf("bad crawford field %d", rules)
		}
		// 1 is the Crawford flag, and only when a player is one point from winning.
		// A money game never reaches this branch: match length 0 uses the rules bits.
		if rules == 1 && b.ScoreWhite != b.MatchLength-1 && b.ScoreBlack != b.MatchLength-1 {
			return fmt.Errorf("crawford flag set but neither player is 1-away")
		}
		b.Crawford = rules == 1
		b.Rules = 0
		return nil
	}
	if rules > 3 {
		return fmt.Errorf("bad rules field %d", rules)
	}
	b.Rules = rules
	b.Crawford = false
	return nil
}

func parseXGIDNonNeg(field, name string) (int, error) {
	if field == "" {
		return 0, nil
	}
	n, err := strconv.Atoi(field)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("bad %s field %q", name, field)
	}
	return n, nil
}

// decodePointChar maps one XGID cell. Uppercase is White, lowercase is Black.
// A–P / a–p are counts 1–16 (GNU Backgammon's range); '-' is empty.
func decodePointChar(c byte) (n int, color Color, err error) {
	switch {
	case c == '-':
		return 0, None, nil
	case c >= 'A' && c <= 'P':
		return int(c - 'A' + 1), White, nil
	case c >= 'a' && c <= 'p':
		return int(c - 'a' + 1), Black, nil
	default:
		return 0, None, fmt.Errorf("invalid XGID point char %q", c)
	}
}
