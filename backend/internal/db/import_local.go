package db

import (
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// ErrLocalImportTaken means another account already claimed this database's
// pre-account local rows. The same account may retry.
var ErrLocalImportTaken = errors.New("local history already linked to another account")

// localImportLockKey serialises ClaimPreaccountLocal on one database.
const localImportLockKey = 231

// LocalImport is the singleton claim of pre-account local history.
type LocalImport struct {
	AccountID       string
	ClaimedAt       int64
	Games           int
	Matches         int
	RatingHistory   int
	QuizAttempts    int
	AlreadyImported bool
}

// migrateImportLocal is schema v5: nullable account_id on local play tables
// and a singleton local_import claim. Existing unsigned rows stay unowned.
// The live human Glicko row is not given an account: imported local results
// never count toward online rating or league points.
func (d *DB) migrateImportLocal() error {
	for _, table := range []string{"game", "match", "rating_history", "quiz_attempt", "quiz_history"} {
		if err := d.ensureAccountIDColumn(table); err != nil {
			return err
		}
	}
	return d.execStatements(
		`CREATE INDEX IF NOT EXISTS idx_game_account ON game(account_id)`,
		`CREATE INDEX IF NOT EXISTS idx_match_account ON "match"(account_id)`,
		`CREATE INDEX IF NOT EXISTS idx_rating_history_account ON rating_history(account_id)`,
		`CREATE INDEX IF NOT EXISTS idx_quiz_attempt_account ON quiz_attempt(account_id)`,
		`CREATE INDEX IF NOT EXISTS idx_quiz_history_account ON quiz_history(account_id)`,
		`CREATE TABLE IF NOT EXISTS local_import (
  id              INTEGER PRIMARY KEY CHECK (id = 1),
  account_id      TEXT NOT NULL REFERENCES account(id) ON DELETE CASCADE,
  claimed_at      BIGINT NOT NULL,
  games           INTEGER NOT NULL,
  matches         INTEGER NOT NULL,
  rating_history  INTEGER NOT NULL,
  quiz_attempts   INTEGER NOT NULL
)`,
	)
}

func (d *DB) ensureAccountIDColumn(table string) error {
	found, err := d.columnExists(table, "account_id")
	if err != nil || found {
		return err
	}
	_, err = d.exec(`ALTER TABLE ` + QuoteTable(table) + ` ADD COLUMN account_id TEXT REFERENCES account(id)`)
	return err
}

// ClaimPreaccountLocal attaches every unowned local game, match, rating
// history row, and quiz attempt to accountID. It does not copy or change
// rating (including human Glicko and quiz_rating). Safe to retry: the same
// account gets the original counts back; another account is rejected; new
// unsigned rows written after the claim stay unowned.
func (d *DB) ClaimPreaccountLocal(accountID string, now time.Time) (*LocalImport, error) {
	if accountID == "" {
		return nil, fmt.Errorf("account id is required")
	}
	if now.IsZero() {
		now = time.Now()
	}
	tx, err := d.begin()
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`SELECT pg_advisory_xact_lock(?)`, localImportLockKey); err != nil {
		return nil, err
	}

	existing, err := scanLocalImport(tx)
	if err == nil {
		if existing.AccountID != accountID {
			return nil, ErrLocalImportTaken
		}
		existing.AlreadyImported = true
		if err := tx.Commit(); err != nil {
			return nil, err
		}
		return existing, nil
	}
	if err != sql.ErrNoRows {
		return nil, err
	}

	games, err := stampAccount(tx, `UPDATE game SET account_id=? WHERE account_id IS NULL`, accountID)
	if err != nil {
		return nil, err
	}
	matches, err := stampAccount(tx, `UPDATE "match" SET account_id=? WHERE account_id IS NULL`, accountID)
	if err != nil {
		return nil, err
	}
	history, err := stampAccount(tx, `UPDATE rating_history SET account_id=? WHERE account_id IS NULL`, accountID)
	if err != nil {
		return nil, err
	}
	attempts, err := stampAccount(tx, `UPDATE quiz_attempt SET account_id=? WHERE account_id IS NULL`, accountID)
	if err != nil {
		return nil, err
	}
	if _, err := stampAccount(tx, `UPDATE quiz_history SET account_id=? WHERE account_id IS NULL`, accountID); err != nil {
		return nil, err
	}

	claimed := now.Unix()
	if _, err := tx.Exec(`
INSERT INTO local_import (id, account_id, claimed_at, games, matches, rating_history, quiz_attempts)
VALUES (1, ?, ?, ?, ?, ?, ?)`,
		accountID, claimed, games, matches, history, attempts); err != nil {
		if isUniqueViolation(err) {
			return nil, ErrLocalImportTaken
		}
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &LocalImport{
		AccountID:     accountID,
		ClaimedAt:     claimed,
		Games:         games,
		Matches:       matches,
		RatingHistory: history,
		QuizAttempts:  attempts,
	}, nil
}

func stampAccount(tx *Tx, query, accountID string) (int, error) {
	res, err := tx.Exec(query, accountID)
	if err != nil {
		return 0, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}
	return int(n), nil
}

func scanLocalImport(tx *Tx) (*LocalImport, error) {
	var row LocalImport
	err := tx.QueryRow(`
SELECT account_id, claimed_at, games, matches, rating_history, quiz_attempts
FROM local_import WHERE id=1`).Scan(
		&row.AccountID, &row.ClaimedAt, &row.Games, &row.Matches, &row.RatingHistory, &row.QuizAttempts,
	)
	if err != nil {
		return nil, err
	}
	return &row, nil
}
