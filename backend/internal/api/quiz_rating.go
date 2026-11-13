package api

import (
	"fmt"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/rating"
)

// applyQuizRating grades one answer into the human quiz rating and logs it.
// A server with no database still returns the rating a new player would get.
func (s *Server) applyQuizRating(board bg.Board, notation string, loss, gap float64) (float64, float64, error) {
	before := rating.DefaultQuizRating
	if s.Store != nil {
		got, err := s.Store.QuizRating(rating.HumanID)
		if err != nil {
			return 0, 0, err
		}
		before = got
	}
	next, change := rating.UpdateQuizRating(before, rating.PositionDifficulty(gap), loss)
	if s.Store == nil {
		return next, change, nil
	}
	err := s.Store.RecordQuizAttempt(db.QuizAttempt{
		PlayerID:     rating.HumanID,
		XGID:         bg.EncodeXGID(&board),
		Dice:         fmt.Sprintf("%d,%d", board.Dice[0], board.Dice[1]),
		Move:         notation,
		EquityLoss:   loss,
		RatingBefore: before,
		RatingAfter:  next,
	})
	if err != nil {
		return 0, 0, err
	}
	return next, change, nil
}
