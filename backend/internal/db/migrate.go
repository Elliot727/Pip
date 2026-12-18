package db

import (
	"errors"
	"fmt"
)

// CurrentVersion is the schema this binary writes to schema_version.
//
// How to add a migration
//
//  1. Append a migration{version: CurrentVersion + 1, name: "short-slug", apply: ...}
//     to migrations. Do not edit earlier steps or their SQL.
//  2. Set CurrentVersion to that new number.
//  3. The apply function should do its work in one transaction. The runner
//     records schema_version after apply returns. The baseline (v1) is the
//     exception: it wraps today's idempotent helpers, some of which Begin()
//     already, so it is not wrapped in an extra transaction.
//  4. Add a fixture in migrate_test.go that opens a DB at the previous
//     version and asserts row counts and one value per touched table.
const CurrentVersion = 5

// ErrDatabaseTooNew is returned when schema_version is above CurrentVersion.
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
	{3, "accounts", (*DB).migrateAccounts},
	{4, "profiles", (*DB).migrateProfiles},
	{5, "import-local", (*DB).migrateImportLocal},
}

func (d *DB) migrate() error {
	if err := d.ensureSchemaVersionTable(); err != nil {
		return err
	}
	version, err := d.userVersion()
	if err != nil {
		return err
	}
	if version > CurrentVersion {
		return fmt.Errorf("%w: schema_version=%d current=%d", ErrDatabaseTooNew, version, CurrentVersion)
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
			return fmt.Errorf("migration %d (%s): set schema_version: %w", step.version, step.name, err)
		}
	}
	return nil
}

func (d *DB) ensureSchemaVersionTable() error {
	if _, err := d.exec(`
CREATE TABLE IF NOT EXISTS schema_version (
  version INTEGER NOT NULL
)`); err != nil {
		return err
	}
	_, err := d.exec(`
INSERT INTO schema_version (version)
SELECT 0 WHERE NOT EXISTS (SELECT 1 FROM schema_version)`)
	return err
}

// applyBaseline runs every existing idempotent helper in today's order so a
// database at schema_version 0 upgrades in one step.
func (d *DB) applyBaseline() error {
	if _, err := d.exec(`
CREATE TABLE IF NOT EXISTS game (
  id          TEXT PRIMARY KEY,
  created_at  BIGINT NOT NULL,
  ended_at    BIGINT,
  status      TEXT NOT NULL,
  bot_name    TEXT NOT NULL,
  bot_level   INTEGER NOT NULL,
  first_side  INTEGER NOT NULL,
  winner      INTEGER NOT NULL DEFAULT 0,
  open_w      INTEGER NOT NULL,
  open_b      INTEGER NOT NULL,
  ply_count   INTEGER NOT NULL DEFAULT 0,
  equity      DOUBLE PRECISION NOT NULL DEFAULT 0,
  format      INTEGER NOT NULL DEFAULT 1,
  moves       BYTEA NOT NULL,
  result      TEXT NOT NULL DEFAULT '',
  source      TEXT NOT NULL DEFAULT ''
)`); err != nil {
		return err
	}
	if _, err := d.exec(`CREATE INDEX IF NOT EXISTS idx_game_created ON game(created_at DESC)`); err != nil {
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
	err := d.queryRow(`SELECT version FROM schema_version LIMIT 1`).Scan(&v)
	return v, err
}

func (d *DB) setUserVersion(v int) error {
	if v < 0 {
		return fmt.Errorf("schema_version %d", v)
	}
	_, err := d.exec(`UPDATE schema_version SET version=?`, v)
	return err
}

// UserVersion is schema_version for tests and backup tools.
func (d *DB) UserVersion() (int, error) {
	return d.userVersion()
}

// MigrationSteps is how many numbered migrations ran during Open.
func (d *DB) MigrationSteps() int {
	return d.migrationSteps
}
