package api

import (
	"errors"

	"github.com/Elliot727/pip-backend/internal/bg"
)

// positionReq is the JSON board shared by POST /api/v1/moves and
// POST /api/v1/position/encode. /apply and /analyze can decode into
// this same struct and call parsePosition.
type positionReq struct {
	// Points is length 25: index 0 is unused, indices 1–24 are the points
	// (positive White, negative Black). See parsePosition.
	Points      []int  `json:"points"`
	BarWhite    int    `json:"barWhite"`
	BarBlack    int    `json:"barBlack"`
	OffWhite    int    `json:"offWhite"`
	OffBlack    int    `json:"offBlack"`
	Turn        string `json:"turn"`
	Dice        [2]int `json:"dice"`
	CubeValue   int    `json:"cubeValue,omitempty"`
	CubeOwner   string `json:"cubeOwner,omitempty"`
	MatchLength int    `json:"matchLength"`
	ScoreWhite  int    `json:"scoreWhite"`
	ScoreBlack  int    `json:"scoreBlack"`
	Crawford    bool   `json:"crawford"`
	// Rules is the XGID money-game field (0 none, 1 Jacoby, 2 beavers, 3 both).
	// Omitted on a money JSON board means Jacoby on, beavers off.
	Rules *int `json:"rules"`
}

// parsePosition checks req and returns the board the caller will use.
// allowNoRoll is only for /position/encode: dice [0,0] means no roll yet
// (XGID "00"). /moves passes false, so it still requires a real roll.
//
// points must have length 25, not 24. fetchLegalMoves in
// frontend/src/lib/api.ts posts board.points unchanged. Those arrays are
// length 25 with index 0 unused and indices 1–24 holding the points:
// LocalBoard (boardLogic.ts), GameState.points from the game API's
// [25]int8 JSON, and startingBoard's Array(25). A shorter array used to
// be zero-filled and a longer one truncated, which silently moved or
// dropped checkers.
func parsePosition(req positionReq, allowNoRoll bool) (bg.Board, error) {
	if len(req.Points) != 25 {
		return bg.Board{}, errors.New("points must have length 25")
	}
	// Index 0 is unused. Copying into Board.Points would drop a value here,
	// so a non-zero count is an invalid position rather than a quiet ignore.
	if req.Points[0] != 0 {
		return bg.Board{}, errors.New("points[0] must be zero")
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
	if err := applyCube(&b, req.CubeValue, req.CubeOwner); err != nil {
		return bg.Board{}, err
	}
	if err := applyMatch(&b, req.MatchLength, req.ScoreWhite, req.ScoreBlack, req.Crawford, req.Rules); err != nil {
		return bg.Board{}, err
	}

	if req.Dice == [2]int{} {
		if !allowNoRoll {
			return bg.Board{}, errors.New("dice must be 1–6")
		}
		return b, nil
	}
	if req.Dice[0] < 1 || req.Dice[0] > 6 || req.Dice[1] < 1 || req.Dice[1] > 6 {
		return bg.Board{}, errors.New("dice must be 1–6")
	}
	b.SetDice(int8(req.Dice[0]), int8(req.Dice[1]))
	return b, nil
}

// applyCube copies a position's cube onto the board. Omitted fields leave the
// centred 1-cube that EncodeXGID already writes for an unset board.
func applyCube(b *bg.Board, value int, owner string) error {
	if value == 0 && owner == "" {
		return nil
	}
	return b.SetCube(value, owner)
}

// applyMatch copies XGID match fields onto the board. MatchLength 0 is money:
// scores still round-trip, and a Crawford flag is ignored the same way XGID
// treats the money rules bits as not-Crawford.
func applyMatch(b *bg.Board, matchLength, scoreWhite, scoreBlack int, crawford bool, rules *int) error {
	if matchLength < 0 {
		return errors.New("matchLength must be 0 or more")
	}
	if scoreWhite < 0 || scoreBlack < 0 {
		return errors.New("scores must be non-negative")
	}
	if matchLength > 0 && crawford && scoreWhite != matchLength-1 && scoreBlack != matchLength-1 {
		return errors.New("crawford flag set but neither player is 1-away")
	}
	if matchLength == 0 && rules != nil && (*rules < 0 || *rules > 3) {
		return errors.New("rules must be 0–3")
	}
	b.MatchLength = matchLength
	b.ScoreWhite = scoreWhite
	b.ScoreBlack = scoreBlack
	if matchLength > 0 {
		b.Crawford = crawford
		return nil
	}
	if rules != nil {
		b.Rules = *rules
	} else {
		b.Rules = bg.RuleJacoby
	}
	return nil
}

// positionFromBoard is the JSON shape parse returns and encode accepts.
func positionFromBoard(b bg.Board) positionReq {
	points := make([]int, 25)
	for i := 1; i <= 24; i++ {
		points[i] = int(b.Points[i])
	}
	value := int(b.CubeValue)
	if value < 1 {
		value = 1
	}
	rules := b.Rules
	return positionReq{
		Points:      points,
		BarWhite:    int(b.BarWhite),
		BarBlack:    int(b.BarBlack),
		OffWhite:    int(b.OffWhite),
		OffBlack:    int(b.OffBlack),
		Turn:        b.Turn.String(),
		Dice:        [2]int{int(b.Dice[0]), int(b.Dice[1])},
		CubeValue:   value,
		CubeOwner:   b.CubeOwner.String(),
		MatchLength: b.MatchLength,
		ScoreWhite:  b.ScoreWhite,
		ScoreBlack:  b.ScoreBlack,
		Crawford:    b.Crawford,
		Rules:       &rules,
	}
}
