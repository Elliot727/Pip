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

func (s *Store) ListQuizAttemptsLimit(playerID string, limit int) ([]db.QuizAttempt, error) {
	if s == nil || s.db == nil {
		return nil, fmt.Errorf("no database")
	}
	return s.db.ListQuizAttemptsLimit(playerID, limit)
}

func (s *Store) CountQuizAttempts(playerID string) (int, error) {
	if s == nil || s.db == nil {
		return 0, fmt.Errorf("no database")
	}
	return s.db.CountQuizAttempts(playerID)
}

// RecordQuizAnswer writes the rating update and one attempt row.
// rated is false when this player already answered the same xgid+dice.
func (s *Store) RecordQuizAnswer(a db.QuizAnswer, apply func(before float64) (float64, float64, error)) (before, after, change float64, rated bool, err error) {
	if s == nil || s.db == nil {
		return 0, 0, 0, false, fmt.Errorf("no database")
	}
	return s.db.RecordQuizAnswer(a, apply)
}

func (s *Store) RecordQuizAnswerForAccount(accountID, handle string, a db.QuizAnswer, apply func(before float64) (float64, float64, error)) (before, after, change float64, rated bool, err error) {
	if s == nil || s.db == nil {
		return 0, 0, 0, false, fmt.Errorf("no database")
	}
	playerID, err := s.db.EnsureAccountPlayer(accountID, handle)
	if err != nil {
		return 0, 0, 0, false, err
	}
	a.AccountID, a.PlayerID = accountID, playerID
	return s.db.RecordQuizAnswer(a, apply)
}

// RandomQuizPosition returns a curated position for ranked quiz mode.
// An empty tier or family draws from the whole bank, including untagged rows.
func (s *Store) RandomQuizPosition(tier, family string) (*db.QuizPosition, error) {
	if s == nil || s.db == nil {
		return nil, fmt.Errorf("no database")
	}
	return s.db.RandomQuizPosition(tier, family)
}

// QuizPositionByID returns one curated position, including an inactive row.
func (s *Store) QuizPositionByID(id int64) (*db.QuizPosition, error) {
	if s == nil || s.db == nil {
		return nil, fmt.Errorf("no database")
	}
	return s.db.QuizPositionByID(id)
}

// ActiveQuizPosition returns the active bank row for this xgid and dice.
func (s *Store) ActiveQuizPosition(xgid string, dice [2]int) (*db.QuizPosition, error) {
	if s == nil || s.db == nil {
		return nil, fmt.Errorf("no database")
	}
	return s.db.ActiveQuizPosition(xgid, dice)
}

// RandomQuizCubePosition returns a curated cube-trainer position.
func (s *Store) RandomQuizCubePosition() (*db.QuizCubePosition, error) {
	if s == nil || s.db == nil {
		return nil, fmt.Errorf("no database")
	}
	return s.db.RandomQuizCubePosition()
}

// QuizCubePositionByID returns one cube-trainer row, including an inactive row.
func (s *Store) QuizCubePositionByID(id int64) (*db.QuizCubePosition, error) {
	if s == nil || s.db == nil {
		return nil, fmt.Errorf("no database")
	}
	return s.db.QuizCubePositionByID(id)
}

// ActiveQuizCubePosition returns the active cube bank row for this xgid and prompt.
func (s *Store) ActiveQuizCubePosition(xgid, prompt string) (*db.QuizCubePosition, error) {
	if s == nil || s.db == nil {
		return nil, fmt.Errorf("no database")
	}
	return s.db.ActiveQuizCubePosition(xgid, prompt)
}

// RandomQuizHistory returns one indexed mine/bot/mixed decision, or nil.
func (s *Store) RandomQuizHistory(source, tag string) (*db.QuizHistoryDecision, error) {
	if s == nil || s.db == nil {
		return nil, fmt.Errorf("no database")
	}
	return s.db.RandomQuizHistory(source, tag)
}
