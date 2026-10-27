package api

import (
	"errors"

	"github.com/Elliot727/pip-backend/internal/bg"
)

// positionReq is the JSON board for POST /api/v1/moves.
// /position/encode, /apply, and /analyze can decode into this same struct
// and call parsePosition; those routes are not wired here.
type positionReq struct {
	// Points is length 25: index 0 is unused, indices 1–24 are the points
	// (positive White, negative Black). See parsePosition.
	Points   []int  `json:"points"`
	BarWhite int    `json:"barWhite"`
	BarBlack int    `json:"barBlack"`
	OffWhite int    `json:"offWhite"`
	OffBlack int    `json:"offBlack"`
	Turn     string `json:"turn"`
	Dice     [2]int `json:"dice"`
}

// parsePosition checks req and returns the board /moves will evaluate.
//
// points must have length 25, not 24. fetchLegalMoves in
// frontend/src/lib/api.ts posts board.points unchanged. Those arrays are
// length 25 with index 0 unused and indices 1–24 holding the points:
// LocalBoard (boardLogic.ts), GameState.points from the game API's
// [25]int8 JSON, and startingBoard's Array(25). A shorter array used to
// be zero-filled and a longer one truncated, which silently moved or
// dropped checkers.
func parsePosition(req positionReq) (bg.Board, error) {
	if len(req.Points) != 25 {
		return bg.Board{}, errors.New("points must have length 25")
	}
	// Bar and off are counts, so a negative is invalid. A negative point
	// is not: that sign means Black checkers.
	if req.BarWhite < 0 || req.BarBlack < 0 || req.OffWhite < 0 || req.OffBlack < 0 {
		return bg.Board{}, errors.New("bar and off counts must be non-negative")
	}

	white := req.BarWhite + req.OffWhite
	black := req.BarBlack + req.OffBlack
	for i := 1; i <= 24; i++ {
		v := req.Points[i]
		switch {
		case v > 15:
			return bg.Board{}, errors.New("white has more than 15 checkers")
		case v < -15:
			return bg.Board{}, errors.New("black has more than 15 checkers")
		case v > 0:
			white += v
		case v < 0:
			black += -v
		}
	}
	if white > 15 {
		return bg.Board{}, errors.New("white has more than 15 checkers")
	}
	if black > 15 {
		return bg.Board{}, errors.New("black has more than 15 checkers")
	}

	var b bg.Board
	for i := 1; i <= 24; i++ {
		b.Points[i] = int8(req.Points[i])
	}
	b.BarWhite = int8(req.BarWhite)
	b.BarBlack = int8(req.BarBlack)
	b.OffWhite = int8(req.OffWhite)
	b.OffBlack = int8(req.OffBlack)

	switch req.Turn {
	case "white":
		b.Turn = bg.White
	case "black":
		b.Turn = bg.Black
	default:
		return bg.Board{}, errors.New("turn must be white or black")
	}

	if req.Dice[0] < 1 || req.Dice[0] > 6 || req.Dice[1] < 1 || req.Dice[1] > 6 {
		return bg.Board{}, errors.New("dice must be 1–6")
	}
	b.SetDice(int8(req.Dice[0]), int8(req.Dice[1]))
	return b, nil
}
