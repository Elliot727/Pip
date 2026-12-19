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

// ErrHandleCooldown is a handle change inside the 14-day window.
var ErrHandleCooldown = errors.New("handle can be changed once every 14 days")

// AccountStatusActive is the default account.status.
const AccountStatusActive = "active"

// Account is a player identity. PasswordHash is never JSON-encoded by the API.
type Account struct {
	ID              string
	Handle          string
	Email           string
	PasswordHash    string
	Status          string
	CreatedAt       int64
	Country         string
	AvatarID        string
	HandleChangedAt int64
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

// migrateProfiles is schema v4: public profile columns on account.
func (d *DB) migrateProfiles() error {
	tx, err := d.begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`ALTER TABLE account ADD COLUMN IF NOT EXISTS country TEXT`); err != nil {
		return err
	}
	if _, err := tx.Exec(`ALTER TABLE account ADD COLUMN IF NOT EXISTS avatar_id TEXT NOT NULL DEFAULT 'pip'`); err != nil {
		return err
	}
	if _, err := tx.Exec(`ALTER TABLE account ADD COLUMN IF NOT EXISTS handle_changed_at BIGINT`); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE account SET handle_changed_at = created_at WHERE handle_changed_at IS NULL`); err != nil {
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
	if err := ValidateHandle(handle); err != nil {
		return nil, err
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
INSERT INTO account (id, handle, email, password_hash, status, created_at, avatar_id, handle_changed_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, id, handle, emailArg, passwordHash, AccountStatusActive, created, DefaultAvatarID, created)
	if isUniqueViolation(err) {
		return nil, ErrHandleTaken
	}
	if err != nil {
		return nil, err
	}
	return &Account{
		ID:              id,
		Handle:          handle,
		Email:           email,
		PasswordHash:    passwordHash,
		Status:          AccountStatusActive,
		CreatedAt:       created,
		AvatarID:        DefaultAvatarID,
		HandleChangedAt: created,
	}, nil
}

// GetAccountByHandle looks up a handle case-insensitively.
func (d *DB) GetAccountByHandle(handle string) (*Account, error) {
	handle = strings.TrimSpace(handle)
	if handle == "" {
		return nil, ErrAccountNotFound
	}
	return d.scanAccount(accountSelect+` WHERE LOWER(handle) = LOWER(?)`, handle)
}

// GetAccount returns one account by id.
func (d *DB) GetAccount(id string) (*Account, error) {
	if id == "" {
		return nil, ErrAccountNotFound
	}
	return d.scanAccount(accountSelect+` WHERE id=?`, id)
}

// EnsureAccountPlayer creates the private rating identity used for an
// account's quiz and online results. Bot ladder rows remain global.
func (d *DB) EnsureAccountPlayer(accountID, handle string) (string, error) {
	if accountID == "" {
		return "", fmt.Errorf("account id is required")
	}
	id := "account:" + accountID
	if err := d.insertPlayerIfMissing(id, "human", handle, 0, 1500, 350, defaultVol, time.Now().Unix()); err != nil {
		return "", err
	}
	return id, nil
}

const accountSelect = `SELECT id, handle, email, password_hash, status, created_at, country, avatar_id, handle_changed_at FROM account`

func (d *DB) scanAccount(query string, args ...any) (*Account, error) {
	var a Account
	var email, country, avatar sql.NullString
	var changed sql.NullInt64
	err := d.queryRow(query, args...).Scan(&a.ID, &a.Handle, &email, &a.PasswordHash, &a.Status, &a.CreatedAt, &country, &avatar, &changed)
	if err == sql.ErrNoRows {
		return nil, ErrAccountNotFound
	}
	if err != nil {
		return nil, err
	}
	if email.Valid {
		a.Email = email.String
	}
	if country.Valid {
		a.Country = country.String
	}
	if avatar.Valid && avatar.String != "" {
		a.AvatarID = avatar.String
	} else {
		a.AvatarID = DefaultAvatarID
	}
	if changed.Valid {
		a.HandleChangedAt = changed.Int64
	}
	return &a, nil
}

// ProfileUpdate is the optional PATCH body for /api/profiles/me.
type ProfileUpdate struct {
	Handle   *string
	Country  *string
	AvatarID *string
}

// UpdateProfile applies handle, country, and avatar changes.
func (d *DB) UpdateProfile(id string, in ProfileUpdate, now time.Time) (*Account, error) {
	acct, err := d.GetAccount(id)
	if err != nil {
		return nil, err
	}
	handle := acct.Handle
	changedAt := acct.HandleChangedAt
	if in.Handle != nil {
		next := strings.TrimSpace(*in.Handle)
		if err := ValidateHandle(next); err != nil {
			return nil, err
		}
		if !strings.EqualFold(next, acct.Handle) {
			last := acct.HandleChangedAt
			if last == 0 {
				last = acct.CreatedAt
			}
			if now.Unix() < last+int64(HandleCooldown/time.Second) {
				return nil, ErrHandleCooldown
			}
			changedAt = now.Unix()
		}
		handle = next
	}
	country := acct.Country
	if in.Country != nil {
		c, err := NormalizeCountry(*in.Country)
		if err != nil {
			return nil, err
		}
		country = c
	}
	avatar := acct.AvatarID
	if in.AvatarID != nil {
		a, err := NormalizeAvatarID(*in.AvatarID)
		if err != nil {
			return nil, err
		}
		avatar = a
	}
	var countryArg any
	if country != "" {
		countryArg = country
	}
	_, err = d.exec(`
UPDATE account SET handle=?, country=?, avatar_id=?, handle_changed_at=? WHERE id=?`,
		handle, countryArg, avatar, changedAt, id)
	if isUniqueViolation(err) {
		return nil, ErrHandleTaken
	}
	if err != nil {
		return nil, err
	}
	return d.GetAccount(id)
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
