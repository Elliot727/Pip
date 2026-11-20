package game

import (
	"fmt"

	"github.com/Elliot727/pip-backend/internal/db"
)

// QuizRating is the player's saved quiz rating.
func (s *Store) QuizRating(playerID string) (float64, error) {
	if s == nil || s.db == nil {
		return 0, fmt.Errorf("no database")
	}
	return s.db.QuizRating(playerID)
}

func (s *Store) ListQuizAttempts(playerID string) ([]db.QuizAttempt, error) {
	if s == nil || s.db == nil {
		return nil, fmt.Errorf("no database")
	}
	return s.db.ListQuizAttempts(playerID)
}

// RecordQuizAnswer writes the rating update and one attempt row.
func (s *Store) RecordQuizAnswer(a db.QuizAnswer, apply func(before float64) (float64, float64, error)) (before, after, change float64, err error) {
	if s == nil || s.db == nil {
		return 0, 0, 0, fmt.Errorf("no database")
	}
	return s.db.RecordQuizAnswer(a, apply)
}

// RandomQuizPosition returns a curated position for ranked quiz mode.
func (s *Store) RandomQuizPosition() (*db.QuizPosition, error) {
	if s == nil || s.db == nil {
		return nil, fmt.Errorf("no database")
	}
	return s.db.RandomQuizPosition()
}
