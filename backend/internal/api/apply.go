package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Elliot727/pip-backend/internal/bg"
)

// applyRequest is POST /api/v1/apply: the shared position plus the plays to make.
type applyRequest struct {
	Position positionReq `json:"position"`
	Plays    []bg.Play   `json:"plays"`
}

// applyResponse is the position after the turn, with the turn flipped and dice cleared.
type applyResponse struct {
	Position positionReq `json:"position"`
	XGID     string      `json:"xgid"`
	PipWhite int         `json:"pipWhite"`
	PipBlack int         `json:"pipBlack"`
	GameOver bool        `json:"gameOver"`
	Winner   *string     `json:"winner"`
}

var (
	errIllegalMove  = errors.New("illegal move")
	errTooManyPlays = errors.New("at most 4 plays")
)

// apply plays one full turn and returns the next position. It does not create a session.
func (s *Server) apply(w http.ResponseWriter, r *http.Request) {
	var req applyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json")
		return
	}
	b, err := parsePosition(req.Position, false)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	next, err := positionAfterPlays(b, req.Plays)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, applyResponseFrom(next))
}

// positionAfterPlays accepts plays when they leave the same checkers as one
// of LegalMoves. Comparison is by the resulting position, so play order does
// not matter. Fewer plays than a legal turn is rejected, and more than four
// plays is rejected before that search. Empty plays are accepted only when
// the position has no legal move (LegalMoves is a pass).
func positionAfterPlays(b bg.Board, plays []bg.Play) (bg.Board, error) {
	if len(plays) > 4 {
		return bg.Board{}, errTooManyPlays
	}
	if !playsOnBoard(plays) {
		return bg.Board{}, errIllegalMove
	}
	got := b.Clone()
	got.ApplyMoveForced(bg.Move{Plays: plays})
	for _, lm := range b.LegalMoves() {
		next := b.Clone()
		next.ApplyMoveForced(lm)
		if !sameCheckers(got, next) {
			continue
		}
		next.Turn = b.Turn.Opp()
		next.Dice = [2]int8{}
		next.Remaining = nil
		return next, nil
	}
	return bg.Board{}, errIllegalMove
}

func applyResponseFrom(b bg.Board) applyResponse {
	resp := applyResponse{
		Position: positionFromBoard(b),
		XGID:     bg.EncodeXGID(&b),
		PipWhite: b.PipCount(bg.White),
		PipBlack: b.PipCount(bg.Black),
	}
	if w := b.Winner(); w != bg.None {
		resp.GameOver = true
		name := w.String()
		resp.Winner = &name
	}
	return resp
}

func sameCheckers(a, b bg.Board) bool {
	return a.Points == b.Points &&
		a.BarWhite == b.BarWhite &&
		a.BarBlack == b.BarBlack &&
		a.OffWhite == b.OffWhite &&
		a.OffBlack == b.OffBlack
}

func playsOnBoard(plays []bg.Play) bool {
	for _, p := range plays {
		if p.From < 0 || p.From > 24 || p.To < 0 || p.To > 24 {
			return false
		}
	}
	return true
}
