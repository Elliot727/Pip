package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Elliot727/pip-backend/internal/bg"
)

// quizAnswerRequest is POST /api/v1/quiz/answer. Plays use the same shape as /apply.
type quizAnswerRequest struct {
	XGID  string    `json:"xgid"`
	Dice  *[2]int   `json:"dice"`
	Plays []bg.Play `json:"plays"`
}

// quizAnswerResponse is where the played turn sits in the /analyze ranking.
type quizAnswerResponse struct {
	Rank  int     `json:"rank"`
	Loss  float64 `json:"loss"`
	Grade string  `json:"grade"`
	Best  string  `json:"best"`
}

// quizAnswer grades one full turn with the cubeless static ranking. It does
// not read or write a session. quiz/next is a later slice.
func (s *Server) quizAnswer(w http.ResponseWriter, r *http.Request) {
	var req quizAnswerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json")
		return
	}
	board, err := quizBoard(req.XGID, req.Dice)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if _, err := positionAfterPlays(board, req.Plays); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	ranked, err := assembleAnalysis(r.Context(), board, &bg.Move{Plays: req.Plays}, 0)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			writeErr(w, http.StatusGatewayTimeout, "analysis timed out")
			return
		}
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if ranked.PlayedIndex == nil || len(ranked.Candidates) == 0 || ranked.BestIndex < 0 {
		writeErr(w, http.StatusBadRequest, errPlayedIllegal.Error())
		return
	}
	played := ranked.Candidates[*ranked.PlayedIndex]
	writeJSON(w, http.StatusOK, quizAnswerResponse{
		Rank:  *ranked.PlayedIndex + 1,
		Loss:  played.Loss,
		Grade: played.Grade,
		Best:  ranked.Candidates[ranked.BestIndex].Notation,
	})
}

// quizBoard loads an XGID and applies the request dice through parsePosition,
// the same checker and dice checks /analyze uses.
func quizBoard(xgid string, dice *[2]int) (bg.Board, error) {
	board, err := bg.ParseXGID(xgid)
	if err != nil {
		return bg.Board{}, err
	}
	pos := positionFromBoard(board)
	if dice != nil {
		pos.Dice = *dice
	}
	return parsePosition(pos, false)
}
