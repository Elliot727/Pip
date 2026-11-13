package db

import (
	"database/sql"
	"time"
)

// defaultQuizRating matches rating.DefaultQuizRating and the column default.
const defaultQuizRating = 1500

// QuizAttempt is one graded answer and the rating it produced.
type QuizAttempt struct {
	ID           int64
	PlayerID     string
	PlayedAt     int64
	XGID         string
	Dice         string
	Move         string
	EquityLoss   float64
	RatingBefore float64
	RatingAfter  float64
}

func (d *DB) migrateQuiz() error {
	_, err := d.sql.Exec(`
CREATE TABLE IF NOT EXISTS quiz_rating (
  player_id TEXT PRIMARY KEY,
  rating    REAL NOT NULL DEFAULT 1500
);
CREATE TABLE IF NOT EXISTS quiz_attempt (
  id            INTEGER PRIMARY KEY AUTOINCREMENT,
  player_id     TEXT NOT NULL,
  played_at     INTEGER NOT NULL,
  xgid          TEXT NOT NULL,
  dice          TEXT NOT NULL,
  move          TEXT NOT NULL,
  equity_loss   REAL NOT NULL,
  rating_before REAL NOT NULL,
  rating_after  REAL NOT NULL
);
`)
	return err
}

// QuizRating returns the player's quiz rating. A player with no row is at the default.
func (d *DB) QuizRating(playerID string) (float64, error) {
	var rating float64
	err := d.sql.QueryRow(`SELECT rating FROM quiz_rating WHERE player_id=?`, playerID).Scan(&rating)
	if err == sql.ErrNoRows {
		return defaultQuizRating, nil
	}
	if err != nil {
		return 0, err
	}
	return rating, nil
}

// RecordQuizAttempt stores the attempt and the rating it produced.
func (d *DB) RecordQuizAttempt(a QuizAttempt) error {
	if a.PlayedAt == 0 {
		a.PlayedAt = time.Now().Unix()
	}
	tx, err := d.sql.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	_, err = tx.Exec(`
INSERT INTO quiz_rating (player_id, rating) VALUES (?, ?)
ON CONFLICT(player_id) DO UPDATE SET rating=excluded.rating
`, a.PlayerID, a.RatingAfter)
	if err != nil {
		return err
	}
	_, err = tx.Exec(`
INSERT INTO quiz_attempt (player_id, played_at, xgid, dice, move, equity_loss, rating_before, rating_after)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)
`, a.PlayerID, a.PlayedAt, a.XGID, a.Dice, a.Move, a.EquityLoss, a.RatingBefore, a.RatingAfter)
	if err != nil {
		return err
	}
	return tx.Commit()
}

// ListQuizAttempts returns a player's attempts, oldest first.
func (d *DB) ListQuizAttempts(playerID string) ([]QuizAttempt, error) {
	rows, err := d.sql.Query(`
SELECT id, player_id, played_at, xgid, dice, move, equity_loss, rating_before, rating_after
FROM quiz_attempt WHERE player_id=? ORDER BY id ASC`, playerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []QuizAttempt
	for rows.Next() {
		var a QuizAttempt
		if err := rows.Scan(&a.ID, &a.PlayerID, &a.PlayedAt, &a.XGID, &a.Dice, &a.Move, &a.EquityLoss, &a.RatingBefore, &a.RatingAfter); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}
