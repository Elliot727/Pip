package bg

import (
	"errors"
	"fmt"
)

// CubeOwner is who may turn the doubling cube.
// Centre means either player may double.
type CubeOwner int8

const (
	CubeCentre CubeOwner = iota
	CubeWhite
	CubeBlack
)

// CubeMax is the highest money-cube value. Nothing turns the cube past 64.
const CubeMax int8 = 64

// XGID money rules bits (match length 0). Bit 0 is Jacoby, bit 1 is beavers.
const (
	RuleJacoby  = 1
	RuleBeavers = 2
)

// Jacoby is true for a money game whose rules bit includes Jacoby.
func (b *Board) Jacoby() bool {
	return b.MatchLength == 0 && b.Rules&RuleJacoby != 0
}

// Beavers is true for a money game whose rules bit includes beavers.
func (b *Board) Beavers() bool {
	return b.MatchLength == 0 && b.Rules&RuleBeavers != 0
}

func (o CubeOwner) String() string {
	switch o {
	case CubeWhite:
		return "white"
	case CubeBlack:
		return "black"
	default:
		return "centre"
	}
}

// ErrIllegalCube marks a double, take, or drop the rules reject.
var ErrIllegalCube = errors.New("illegal cube action")

type cubeError struct{ msg string }

func (e *cubeError) Error() string { return e.msg }

func (e *cubeError) Unwrap() error { return ErrIllegalCube }

// IllegalCube returns an error that errors.Is matches to ErrIllegalCube.
func IllegalCube(msg string) error { return &cubeError{msg: msg} }

func (b *Board) normalizedCube() int8 {
	if b.CubeValue < 1 {
		return 1
	}
	return b.CubeValue
}

func (b *Board) rolled() bool {
	return b.Dice[0] != 0 || b.Dice[1] != 0 || len(b.Remaining) != 0
}

func (b *Board) holdsCube(c Color) bool {
	switch b.CubeOwner {
	case CubeCentre:
		return c == White || c == Black
	case CubeWhite:
		return c == White
	case CubeBlack:
		return c == Black
	default:
		return false
	}
}

// cubeXGID is the XGID cube exponent (log2 of the value) and position
// (0 centred, 1 bottom/White, -1 top/Black).
func (b *Board) cubeXGID() (exp int, owner int) {
	v := b.normalizedCube()
	for v > 1 {
		v /= 2
		exp++
	}
	switch b.CubeOwner {
	case CubeWhite:
		owner = 1
	case CubeBlack:
		owner = -1
	default:
		owner = 0
	}
	return exp, owner
}

// SetCube stores a money cube. value must be 1, 2, 4, ..., 64.
// An empty owner means centre.
func (b *Board) SetCube(value int, owner string) error {
	if value < 1 || value > int(CubeMax) || value&(value-1) != 0 {
		return IllegalCube("cube value must be 1, 2, 4, ..., 64")
	}
	var o CubeOwner
	switch owner {
	case "", "centre":
		o = CubeCentre
	case "white":
		o = CubeWhite
	case "black":
		o = CubeBlack
	default:
		return IllegalCube("cube owner must be centre, white, or black")
	}
	// A cube of 1 has never been turned, so it sits in the centre.
	if value == 1 && o != CubeCentre {
		return IllegalCube("cube of 1 is centred")
	}
	b.CubeValue = int8(value)
	b.CubeOwner = o
	return nil
}

// OfferDouble reports whether by may double. pending is the player who already
// offered, or None. A live offer cannot be redoubled unless Beavers() is set.
// The cube itself does not change until TakeDouble.
func (b *Board) OfferDouble(by, pending Color) error {
	if pending != None {
		return b.offerBeaver(by, pending)
	}
	if (by != White && by != Black) || b.Turn != by {
		return IllegalCube("not your turn")
	}
	if b.rolled() {
		return IllegalCube("double only before rolling")
	}
	if !b.holdsCube(by) {
		return IllegalCube("you do not own the cube")
	}
	v := b.normalizedCube()
	if v&(v-1) != 0 {
		return IllegalCube("cube value must be 1, 2, 4, ..., 64")
	}
	if v >= CubeMax {
		return IllegalCube("cube cannot go past 64")
	}
	return nil
}

func (b *Board) offerBeaver(by, pending Color) error {
	if !b.Beavers() {
		return IllegalCube("beavers are not allowed")
	}
	if (by != White && by != Black) || by != pending.Opp() {
		return IllegalCube("not your turn")
	}
	if b.rolled() {
		return IllegalCube("double only before rolling")
	}
	v := b.normalizedCube()
	if v&(v-1) != 0 {
		return IllegalCube("cube value must be 1, 2, 4, ..., 64")
	}
	if int(v)*4 > int(CubeMax) {
		return IllegalCube("cube cannot go past 64")
	}
	return nil
}

// TakeDouble hands the cube to the player who accepted offeredBy's double, at twice the value.
func (b *Board) TakeDouble(offeredBy Color) error {
	if offeredBy != White && offeredBy != Black {
		return IllegalCube("no double is pending")
	}
	v := b.normalizedCube()
	if v&(v-1) != 0 || v >= CubeMax {
		return IllegalCube("cube cannot go past 64")
	}
	b.CubeValue = v * 2
	if offeredBy == White {
		b.CubeOwner = CubeBlack
	} else {
		b.CubeOwner = CubeWhite
	}
	return nil
}

// DropResult is the doubler winning the current (pre-double) stake.
// The cube is left unchanged.
func (b *Board) DropResult(offeredBy Color) (winner Color, points int, err error) {
	if offeredBy != White && offeredBy != Black {
		return None, 0, IllegalCube("no double is pending")
	}
	return offeredBy, b.CubeStake(), nil
}

// CubeStake is the current cube value, before any pending double is applied.
func (b *Board) CubeStake() int {
	return int(b.normalizedCube())
}

// ResignStake is cube × level for a conceded game: 1 single, 2 gammon, 3 backgammon.
// A backgammon is illegal when the loser has no checker in the opponent's home or on the bar.
func (b *Board) ResignStake(loser Color, level int) (int, error) {
	if level < 1 || level > 3 {
		return 0, fmt.Errorf("resign level must be 1, 2, or 3")
	}
	if level == 3 && !backgammoned(b, loser) {
		return 0, fmt.Errorf("cannot resign a backgammon: no checker in the opponent's home or on the bar")
	}
	return b.CubeStake() * level, nil
}

// MoneyPoints is what winner collects for a finished checker game.
// Points = cube × (1 single / 2 gammon / 3 backgammon).
// Jacoby, when set, scores an unturned cube as 1 even for a gammon or backgammon.
func (b *Board) MoneyPoints(winner Color) int {
	return b.scorePoints(winner, b.Jacoby())
}

// MatchPoints is the same stake without Jacoby. A centred cube still pays
// 2 for a gammon and 3 for a backgammon.
func (b *Board) MatchPoints(winner Color) int {
	return b.scorePoints(winner, false)
}

func (b *Board) scorePoints(winner Color, jacoby bool) int {
	if winner != White && winner != Black || b.Off(winner) < 15 {
		return 0
	}
	mult := 1
	if b.Off(winner.Opp()) == 0 {
		mult = 2
		if backgammoned(b, winner.Opp()) {
			mult = 3
		}
	}
	v := b.CubeStake()
	if jacoby && v <= 1 {
		return 1
	}
	return v * mult
}

// CrawfordNow reports whether the game at this score is the Crawford game.
// played is true once that game has already been played (post-Crawford).
// A 1-point match starts Crawford: both players are one away at 0–0.
func CrawfordNow(length, white, black int, played bool) bool {
	if length <= 0 || played || white >= length || black >= length {
		return false
	}
	return white >= length-1 || black >= length-1
}
