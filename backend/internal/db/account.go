package db

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

// ErrHandleTaken is a unique-handle conflict (HTTP 409).
var ErrHandleTaken = errors.New("handle taken")

// ErrAccountNotFound is a missing account row.
var ErrAccountNotFound = errors.New("account not found")

// ErrSessionNotFound is a missing or expired session.
var ErrSessionNotFound = errors.New("session not found")

// AccountStatusActive is the default account.status.
const AccountStatusActive = "active"

// Account is a player identity. PasswordHash is never JSON-encoded by the API.
type Account struct {
	ID           string
	Handle       string
	Email        string
	PasswordHash string
	Status       string
	CreatedAt    int64
}

// Session is a server-side login. TokenHash is SHA-256 of the cookie value.
type Session struct {
	TokenHash string
	AccountID string
	CreatedAt int64
	ExpiresAt int64
	LastSeen  int64
}

// migrateAccounts is schema v3: account and session tables. Existing rows
// in other tables are untouched.
func (d *DB) migrateAccounts() error {
	tx, err := d.begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`
CREATE TABLE IF NOT EXISTS account (
  id            TEXT PRIMARY KEY,
  handle        TEXT NOT NULL,
  email         TEXT,
  password_hash TEXT NOT NULL,
  status        TEXT NOT NULL DEFAULT 'active',
  created_at    BIGINT NOT NULL
)`); err != nil {
		return err
	}
	if _, err := tx.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS idx_account_handle_lower ON account (LOWER(handle))`); err != nil {
		return err
	}
	if _, err := tx.Exec(`
CREATE TABLE IF NOT EXISTS session (
  token_hash  TEXT PRIMARY KEY,
  account_id  TEXT NOT NULL REFERENCES account(id) ON DELETE CASCADE,
  created_at  BIGINT NOT NULL,
  expires_at  BIGINT NOT NULL,
  last_seen   BIGINT NOT NULL
)`); err != nil {
		return err
	}
	if _, err := tx.Exec(`CREATE INDEX IF NOT EXISTS idx_session_account ON session(account_id)`); err != nil {
		return err
	}
	if _, err := tx.Exec(`CREATE INDEX IF NOT EXISTS idx_session_expires ON session(expires_at)`); err != nil {
		return err
	}
	return tx.Commit()
}

func newAccountID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

// CreateAccount inserts a new player. handle uniqueness is case-insensitive.
func (d *DB) CreateAccount(handle, email, passwordHash string, now time.Time) (*Account, error) {
	handle = strings.TrimSpace(handle)
	email = strings.TrimSpace(email)
	if handle == "" {
		return nil, fmt.Errorf("handle is required")
	}
	if passwordHash == "" {
		return nil, fmt.Errorf("password hash is required")
	}
	id, err := newAccountID()
	if err != nil {
		return nil, err
	}
	var emailArg any
	if email != "" {
		emailArg = email
	}
	created := now.Unix()
	_, err = d.exec(`
INSERT INTO account (id, handle, email, password_hash, status, created_at)
VALUES (?, ?, ?, ?, ?, ?)`, id, handle, emailArg, passwordHash, AccountStatusActive, created)
	if isUniqueViolation(err) {
		return nil, ErrHandleTaken
	}
	if err != nil {
		return nil, err
	}
	return &Account{
		ID:           id,
		Handle:       handle,
		Email:        email,
		PasswordHash: passwordHash,
		Status:       AccountStatusActive,
		CreatedAt:    created,
	}, nil
}

// GetAccountByHandle looks up a handle case-insensitively.
func (d *DB) GetAccountByHandle(handle string) (*Account, error) {
	handle = strings.TrimSpace(handle)
	if handle == "" {
		return nil, ErrAccountNotFound
	}
	return d.scanAccount(`SELECT id, handle, email, password_hash, status, created_at FROM account WHERE LOWER(handle) = LOWER(?)`, handle)
}

// GetAccount returns one account by id.
func (d *DB) GetAccount(id string) (*Account, error) {
	if id == "" {
		return nil, ErrAccountNotFound
	}
	return d.scanAccount(`SELECT id, handle, email, password_hash, status, created_at FROM account WHERE id=?`, id)
}

func (d *DB) scanAccount(query string, args ...any) (*Account, error) {
	var a Account
	var email sql.NullString
	err := d.queryRow(query, args...).Scan(&a.ID, &a.Handle, &email, &a.PasswordHash, &a.Status, &a.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, ErrAccountNotFound
	}
	if err != nil {
		return nil, err
	}
	if email.Valid {
		a.Email = email.String
	}
	return &a, nil
}

// CreateSession stores a hashed session token.
func (d *DB) CreateSession(s Session) error {
	if s.TokenHash == "" || s.AccountID == "" {
		return fmt.Errorf("invalid session")
	}
	_, err := d.exec(`
INSERT INTO session (token_hash, account_id, created_at, expires_at, last_seen)
VALUES (?, ?, ?, ?, ?)`, s.TokenHash, s.AccountID, s.CreatedAt, s.ExpiresAt, s.LastSeen)
	return err
}

// GetSession looks up a session by token hash.
func (d *DB) GetSession(tokenHash string) (*Session, error) {
	if tokenHash == "" {
		return nil, ErrSessionNotFound
	}
	var s Session
	err := d.queryRow(`
SELECT token_hash, account_id, created_at, expires_at, last_seen
FROM session WHERE token_hash=?`, tokenHash).Scan(
		&s.TokenHash, &s.AccountID, &s.CreatedAt, &s.ExpiresAt, &s.LastSeen,
	)
	if err == sql.ErrNoRows {
		return nil, ErrSessionNotFound
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}

// TouchSession updates last_seen.
func (d *DB) TouchSession(tokenHash string, lastSeen time.Time) error {
	_, err := d.exec(`UPDATE session SET last_seen=? WHERE token_hash=?`, lastSeen.Unix(), tokenHash)
	return err
}

// DeleteSession invalidates one session.
func (d *DB) DeleteSession(tokenHash string) error {
	if tokenHash == "" {
		return nil
	}
	_, err := d.exec(`DELETE FROM session WHERE token_hash=?`, tokenHash)
	return err
}
