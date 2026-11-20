package db

import (
	"database/sql"
	"fmt"
	"time"
)

// QuizAttempt is one graded answer and the rating it produced.
type QuizAttempt struct {
	ID           int64   `json:"id"`
	PlayerID     string  `json:"playerId"`
	PlayedAt     int64   `json:"playedAt"`
	XGID         string  `json:"xgid"`
	Dice         string  `json:"dice"`
	Move         string  `json:"move"`
	EquityLoss   float64 `json:"equityLoss"`
	RatingBefore float64 `json:"ratingBefore"`
	RatingAfter  float64 `json:"ratingAfter"`
}

// QuizAnswer is one graded answer to record.
type QuizAnswer struct {
	PlayerID   string
	XGID       string
	Dice       string
	Move       string
	Loss       float64
	Difficulty float64
	Choices    int
}

// QuizPosition is a curated position used by ranked quiz mode.
type QuizPosition struct {
	ID     int64
	XGID   string
	Dice   [2]int
	Tier   string
	Active bool
}

func (d *DB) migrateQuiz() error {
	if err := d.ensureQuizRatingColumn(); err != nil {
		return err
	}
	_, err := d.sql.Exec(`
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
CREATE TABLE IF NOT EXISTS quiz_position (
  id         INTEGER PRIMARY KEY AUTOINCREMENT,
  xgid       TEXT NOT NULL,
  die_one    INTEGER NOT NULL CHECK (die_one BETWEEN 1 AND 6),
  die_two    INTEGER NOT NULL CHECK (die_two BETWEEN 1 AND 6),
  tier       TEXT NOT NULL DEFAULT 'core' CHECK (tier IN ('core', 'advanced')),
  active     INTEGER NOT NULL DEFAULT 1,
  created_at INTEGER NOT NULL DEFAULT (unixepoch()),
  UNIQUE (xgid, die_one, die_two)
);
CREATE INDEX IF NOT EXISTS idx_quiz_position_active ON quiz_position(active);
`)
	if err != nil {
		return err
	}
	return d.ensureQuizPositionTierColumn()
}

func (d *DB) ensureQuizPositionTierColumn() error {
	found, err := d.columnExists("quiz_position", "tier")
	if err != nil {
		return err
	}
	if found {
		return nil
	}
	_, err = d.sql.Exec(`ALTER TABLE quiz_position ADD COLUMN tier TEXT NOT NULL DEFAULT 'core'`)
	return err
}

// AddQuizPosition inserts one curated ranked-quiz position. Duplicate positions
// are ignored so a later population job can safely be rerun.
func (d *DB) AddQuizPosition(xgid string, dice [2]int) error {
	return d.AddCuratedQuizPosition(xgid, dice, "core")
}

// AddCuratedQuizPosition inserts one curated ranked-quiz position with a
// difficulty tier. Duplicate positions are ignored.
func (d *DB) AddCuratedQuizPosition(xgid string, dice [2]int, tier string) error {
	if xgid == "" || dice[0] < 1 || dice[0] > 6 || dice[1] < 1 || dice[1] > 6 {
		return fmt.Errorf("invalid quiz position")
	}
	if tier != "core" && tier != "advanced" {
		return fmt.Errorf("invalid quiz tier %q", tier)
	}
	_, err := d.sql.Exec(`
INSERT INTO quiz_position (xgid, die_one, die_two, tier) VALUES (?, ?, ?, ?)
ON CONFLICT(xgid, die_one, die_two) DO NOTHING`, xgid, dice[0], dice[1], tier)
	return err
}

// RandomQuizPosition returns one active curated position, or nil when the
// ranked quiz bank has not been populated yet.
func (d *DB) RandomQuizPosition() (*QuizPosition, error) {
	var p QuizPosition
	var active int
	err := d.sql.QueryRow(`
SELECT id, xgid, die_one, die_two, tier, active
 FROM quiz_position WHERE active=1 AND instr(xgid, ':-1:') = 0 ORDER BY RANDOM() LIMIT 1`).Scan(
		&p.ID, &p.XGID, &p.Dice[0], &p.Dice[1], &p.Tier, &active)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	p.Active = active != 0
	return &p, nil
}

// DeleteNonWhiteQuizPositions removes legacy/generated positions where Black
// was to move. Ranked quiz always presents the human as White.
func (d *DB) DeleteNonWhiteQuizPositions() error {
	_, err := d.sql.Exec(`DELETE FROM quiz_position WHERE instr(xgid, ':-1:') > 0`)
	return err
}

// ensureQuizRatingColumn adds rating.quiz_rating on databases that predate it.
// Existing rows keep their other columns and receive the default 1500.
func (d *DB) ensureQuizRatingColumn() error {
	found, err := d.columnExists("rating", "quiz_rating")
	if err != nil || found {
		return err
	}
	_, err = d.sql.Exec(`ALTER TABLE rating ADD COLUMN quiz_rating REAL NOT NULL DEFAULT 1500`)
	return err
}

func (d *DB) columnExists(table, column string) (bool, error) {
	rows, err := d.sql.Query(`PRAGMA table_info(` + table + `)`)
	if err != nil {
		return false, err
	}
	defer rows.Close()
	for rows.Next() {
		var cid, notnull, pk int
		var name, typ string
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &typ, &notnull, &dflt, &pk); err != nil {
			return false, err
		}
		if name == column {
			return true, nil
		}
	}
	return false, rows.Err()
}

// RollbackQuiz is the down migration. It drops the attempt log, a quiz_rating
// table from an earlier draft of this change, and the quiz_rating column.
// It is safe to run more than once.
func (d *DB) RollbackQuiz() error {
	if _, err := d.sql.Exec(`DROP TABLE IF EXISTS quiz_attempt`); err != nil {
		return err
	}
	if _, err := d.sql.Exec(`DROP TABLE IF EXISTS quiz_rating`); err != nil {
		return err
	}
	found, err := d.columnExists("rating", "quiz_rating")
	if err != nil || !found {
		return err
	}
	_, err = d.sql.Exec(`ALTER TABLE rating DROP COLUMN quiz_rating`)
	return err
}

// QuizRating returns the player's quiz rating.
func (d *DB) QuizRating(playerID string) (float64, error) {
	var rating float64
	err := d.sql.QueryRow(`SELECT quiz_rating FROM rating WHERE id=?`, playerID).Scan(&rating)
	if err == sql.ErrNoRows {
		return 0, fmt.Errorf("player not found: %s", playerID)
	}
	if err != nil {
		return 0, err
	}
	return rating, nil
}

// RecordQuizAnswer updates the quiz rating and inserts one attempt row in the
// same transaction. apply computes the new rating from the rating read inside
// the transaction. A failure leaves both unchanged.
func (d *DB) RecordQuizAnswer(a QuizAnswer, apply func(before float64) (float64, float64, error)) (before, after, change float64, err error) {
	if a.PlayerID == "" || a.XGID == "" || a.Dice == "" || a.Move == "" || apply == nil {
		return 0, 0, 0, fmt.Errorf("invalid quiz attempt")
	}
	tx, err := d.sql.Begin()
	if err != nil {
		return 0, 0, 0, err
	}
	defer func() { _ = tx.Rollback() }()

	err = tx.QueryRow(`SELECT quiz_rating FROM rating WHERE id=?`, a.PlayerID).Scan(&before)
	if err == sql.ErrNoRows {
		return 0, 0, 0, fmt.Errorf("player not found: %s", a.PlayerID)
	}
	if err != nil {
		return 0, 0, 0, err
	}
	after, change, err = apply(before)
	if err != nil {
		return 0, 0, 0, err
	}
	res, err := tx.Exec(`UPDATE rating SET quiz_rating=? WHERE id=?`, after, a.PlayerID)
	if err != nil {
		return 0, 0, 0, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, 0, 0, err
	}
	if n != 1 {
		return 0, 0, 0, fmt.Errorf("quiz rating was not updated")
	}
	res, err = tx.Exec(`
INSERT INTO quiz_attempt (player_id, played_at, xgid, dice, move, equity_loss, rating_before, rating_after)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)
`, a.PlayerID, time.Now().Unix(), a.XGID, a.Dice, a.Move, a.Loss, before, after)
	if err != nil {
		return 0, 0, 0, err
	}
	n, err = res.RowsAffected()
	if err != nil {
		return 0, 0, 0, err
	}
	if n != 1 {
		return 0, 0, 0, fmt.Errorf("quiz attempt was not logged")
	}
	if err = tx.Commit(); err != nil {
		return 0, 0, 0, err
	}
	return before, after, change, nil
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
