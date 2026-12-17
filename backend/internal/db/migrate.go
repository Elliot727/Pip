package db

import (
	"errors"
	"fmt"
)

// CurrentVersion is the schema this binary writes to PRAGMA user_version.
//
// How to add a migration
//
//  1. Append a migration{version: CurrentVersion + 1, name: "short-slug", apply: ...}
//     to migrations. Do not edit earlier steps or their SQL.
//  2. Set CurrentVersion to that new number.
//  3. The apply function should do its work in one transaction. The runner
//     records user_version after apply returns. The baseline (v1) is the
//     exception: it wraps today's idempotent helpers, some of which Begin()
//     already, so it is not wrapped in an extra transaction.
//  4. Add a fixture in migrate_test.go that opens a DB at the previous
//     version and asserts row counts and one value per touched table.
const CurrentVersion = 2

// ErrDatabaseTooNew is returned when PRAGMA user_version is above CurrentVersion.
var ErrDatabaseTooNew = errors.New("database was written by a newer Pip; update the binary or restore a backup")

type migration struct {
	version int
	name    string
	apply   func(*DB) error
}

// migrations is the ordered schema chain. Version 1 is the baseline of every
// helper that already ran on existing installs. Later schema tickets append
// numbered steps after that.
var migrations = []migration{
	{1, "baseline", (*DB).applyBaseline},
	{2, "persist-matches", (*DB).migratePersistMatches},
}

func (d *DB) migrate() error {
	version, err := d.userVersion()
	if err != nil {
		return err
	}
	if version > CurrentVersion {
		return fmt.Errorf("%w: user_version=%d current=%d", ErrDatabaseTooNew, version, CurrentVersion)
	}
	for _, step := range migrations {
		if step.version <= version {
			continue
		}
		d.migrationSteps++
		if err := step.apply(d); err != nil {
			return fmt.Errorf("migration %d (%s): %w", step.version, step.name, err)
		}
		if err := d.setUserVersion(step.version); err != nil {
			return fmt.Errorf("migration %d (%s): set user_version: %w", step.version, step.name, err)
		}
	}
	return nil
}

// applyBaseline runs every existing idempotent helper in today's order so a
// database at user_version 0 (every current install) upgrades in one step.
func (d *DB) applyBaseline() error {
	_, err := d.sql.Exec(`
CREATE TABLE IF NOT EXISTS game (
  id          TEXT PRIMARY KEY,
  created_at  INTEGER NOT NULL,
  ended_at    INTEGER,
  status      TEXT NOT NULL,
  bot_name    TEXT NOT NULL,
  bot_level   INTEGER NOT NULL,
  first_side  INTEGER NOT NULL,
  winner      INTEGER NOT NULL DEFAULT 0,
  open_w      INTEGER NOT NULL,
  open_b      INTEGER NOT NULL,
  ply_count   INTEGER NOT NULL DEFAULT 0,
  equity      REAL NOT NULL DEFAULT 0,
  format      INTEGER NOT NULL DEFAULT 1,
  moves       BLOB NOT NULL,
  result      TEXT NOT NULL DEFAULT '',
  source      TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_game_created ON game(created_at DESC);
`)
	if err != nil {
		return err
	}
	if err := d.ensureGameResultColumn(); err != nil {
		return err
	}
	if err := d.ensureGameSourceColumn(); err != nil {
		return err
	}
	if err := d.migrateRatings(); err != nil {
		return err
	}
	return d.migrateQuiz()
}

func (d *DB) userVersion() (int, error) {
	var v int
	err := d.sql.QueryRow(`PRAGMA user_version`).Scan(&v)
	return v, err
}

func (d *DB) setUserVersion(v int) error {
	if v < 0 {
		return fmt.Errorf("user_version %d", v)
	}
	_, err := d.sql.Exec(fmt.Sprintf(`PRAGMA user_version = %d`, v))
	return err
}

// UserVersion is PRAGMA user_version for tests and backup tools.
func (d *DB) UserVersion() (int, error) {
	return d.userVersion()
}

// MigrationSteps is how many numbered migrations ran during Open.
func (d *DB) MigrationSteps() int {
	return d.migrationSteps
}
