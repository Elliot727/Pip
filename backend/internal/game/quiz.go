package game

import (
	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/rating"
)

// QuizRating is the player's saved quiz rating. A missing row is the default.
func (s *Store) QuizRating(playerID string) (float64, error) {
	if s == nil || s.db == nil {
		return rating.DefaultQuizRating, nil
	}
	return s.db.QuizRating(playerID)
}

// RecordQuizAttempt writes the attempt and the resulting quiz rating.
func (s *Store) RecordQuizAttempt(a db.QuizAttempt) error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.RecordQuizAttempt(a)
}
