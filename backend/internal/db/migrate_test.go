package db_test

import (
	"database/sql"
	"errors"
	"strings"
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/gamelog"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func TestOpenUpgradesLegacySchemaAndSetsUserVersion(t *testing.T) {
	url := db.CreateEmptyURL(t)
	seedLegacySchema(t, url)

	first, err := db.Open(url)
	if err != nil {
		t.Fatal(err)
	}
	if first.MigrationSteps() != db.CurrentVersion {
		t.Fatalf("steps %d, want %d", first.MigrationSteps(), db.CurrentVersion)
	}
	version, err := first.UserVersion()
	if err != nil {
		t.Fatal(err)
	}
	if version != db.CurrentVersion {
		t.Fatalf("schema_version %d, want %d", version, db.CurrentVersion)
	}
	assertLegacyUpgrade(t, url, first)
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}

	second, err := db.Open(url)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	if second.MigrationSteps() != 0 {
		t.Fatalf("second Open ran %d steps", second.MigrationSteps())
	}
	version, err = second.UserVersion()
	if err != nil {
		t.Fatal(err)
	}
	if version != db.CurrentVersion {
		t.Fatalf("second Open schema_version %d", version)
	}
	assertLegacyUpgrade(t, url, second)
}

func TestOpenFreshDatabaseSetsBaselineVersion(t *testing.T) {
	database := db.OpenTest(t)
	if database.MigrationSteps() != 0 {
		t.Fatalf("OpenTest ran %d steps; cloned template should already be migrated", database.MigrationSteps())
	}
	version, err := database.UserVersion()
	if err != nil {
		t.Fatal(err)
	}
	if version != db.CurrentVersion {
		t.Fatalf("schema_version %d, want %d", version, db.CurrentVersion)
	}

	url := db.CreateEmptyURL(t)
	fresh, err := db.Open(url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = fresh.Close() })
	if fresh.MigrationSteps() != db.CurrentVersion {
		t.Fatalf("steps %d, want %d", fresh.MigrationSteps(), db.CurrentVersion)
	}
}

func TestOpenPersistMatchesFromV1(t *testing.T) {
	url := db.CreateEmptyURL(t)
	ready, err := db.Open(url)
	if err != nil {
		t.Fatal(err)
	}
	if err := ready.Close(); err != nil {
		t.Fatal(err)
	}
	sqlDB := openRaw(t, url)
	if _, err := sqlDB.Exec(`UPDATE schema_version SET version = 1`); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.Exec(`DROP TABLE IF EXISTS "match"`); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.Exec(`ALTER TABLE game DROP COLUMN IF EXISTS match_id`); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.Exec(`ALTER TABLE game DROP COLUMN IF EXISTS game_number`); err != nil {
		t.Fatal(err)
	}
	if err := sqlDB.Close(); err != nil {
		t.Fatal(err)
	}

	database, err := db.Open(url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if database.MigrationSteps() != db.CurrentVersion-1 {
		t.Fatalf("steps %d, want %d", database.MigrationSteps(), db.CurrentVersion-1)
	}
	version, err := database.UserVersion()
	if err != nil {
		t.Fatal(err)
	}
	if version != db.CurrentVersion {
		t.Fatalf("schema_version %d", version)
	}
	mustHaveColumn(t, url, "game", "match_id")
	mustHaveColumn(t, url, "game", "game_number")
	raw := openRaw(t, url)
	t.Cleanup(func() { _ = raw.Close() })
	var n int
	if err := raw.QueryRow(`SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = current_schema() AND table_name = 'match'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("match table n=%d err %v", n, err)
	}
}

func TestOpenAccountsFromV2(t *testing.T) {
	url := db.CreateEmptyURL(t)
	ready, err := db.Open(url)
	if err != nil {
		t.Fatal(err)
	}
	if err := ready.Close(); err != nil {
		t.Fatal(err)
	}
	sqlDB := openRaw(t, url)
	if _, err := sqlDB.Exec(`UPDATE schema_version SET version = 2`); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.Exec(`DROP TABLE IF EXISTS local_import`); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.Exec(`DROP TABLE IF EXISTS session`); err != nil {
		t.Fatal(err)
	}
	for _, stmt := range []string{
		`ALTER TABLE game DROP COLUMN IF EXISTS account_id`,
		`ALTER TABLE "match" DROP COLUMN IF EXISTS account_id`,
		`ALTER TABLE rating_history DROP COLUMN IF EXISTS account_id`,
		`ALTER TABLE quiz_attempt DROP COLUMN IF EXISTS account_id`,
		`ALTER TABLE quiz_history DROP COLUMN IF EXISTS account_id`,
	} {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := sqlDB.Exec(`DROP TABLE IF EXISTS account`); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.Exec(`
INSERT INTO game (id, created_at, ended_at, status, bot_name, bot_level, first_side, winner, open_w, open_b, ply_count, equity, format, moves, result, source)
VALUES ('keep-game', 1700000000, 1700000100, 'finished', 'Legacy Bot', 2, 1, 2, 6, 5, 4, 1.25, 1, $1, '', '')`, []byte{1, 2, 3}); err != nil {
		t.Fatal(err)
	}
	if err := sqlDB.Close(); err != nil {
		t.Fatal(err)
	}

	database, err := db.Open(url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if database.MigrationSteps() != db.CurrentVersion-2 {
		t.Fatalf("steps %d, want %d", database.MigrationSteps(), db.CurrentVersion-2)
	}
	version, err := database.UserVersion()
	if err != nil {
		t.Fatal(err)
	}
	if version != db.CurrentVersion {
		t.Fatalf("schema_version %d, want %d", version, db.CurrentVersion)
	}
	mustHaveColumn(t, url, "account", "handle")
	mustHaveColumn(t, url, "account", "password_hash")
	mustHaveColumn(t, url, "session", "token_hash")
	mustHaveColumn(t, url, "session", "account_id")
	mustHaveColumn(t, url, "game", "account_id")
	raw := openRaw(t, url)
	t.Cleanup(func() { _ = raw.Close() })
	var n int
	if err := raw.QueryRow(`SELECT COUNT(*) FROM account`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("account rows n=%d err %v", n, err)
	}
	var id string
	if err := raw.QueryRow(`SELECT id FROM game WHERE id='keep-game'`).Scan(&id); err != nil || id != "keep-game" {
		t.Fatalf("legacy game %q err %v", id, err)
	}
}

func TestOpenImportLocalFromV4(t *testing.T) {
	url := db.CreateEmptyURL(t)
	ready, err := db.Open(url)
	if err != nil {
		t.Fatal(err)
	}
	if err := ready.Close(); err != nil {
		t.Fatal(err)
	}
	sqlDB := openRaw(t, url)
	if _, err := sqlDB.Exec(`UPDATE schema_version SET version = 4`); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.Exec(`DROP TABLE IF EXISTS local_import`); err != nil {
		t.Fatal(err)
	}
	for _, stmt := range []string{
		`ALTER TABLE game DROP COLUMN IF EXISTS account_id`,
		`ALTER TABLE "match" DROP COLUMN IF EXISTS account_id`,
		`ALTER TABLE rating_history DROP COLUMN IF EXISTS account_id`,
		`ALTER TABLE quiz_attempt DROP COLUMN IF EXISTS account_id`,
		`ALTER TABLE quiz_history DROP COLUMN IF EXISTS account_id`,
	} {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := sqlDB.Exec(`
INSERT INTO game (id, created_at, ended_at, status, bot_name, bot_level, first_side, winner, open_w, open_b, ply_count, equity, format, moves, result, source)
VALUES ('pre-account', 1700000000, 1700000100, 'finished', 'Basic', 2, 1, 1, 6, 5, 4, 0.5, 1, $1, '', '')`, []byte{1, 2, 3}); err != nil {
		t.Fatal(err)
	}
	if err := sqlDB.Close(); err != nil {
		t.Fatal(err)
	}

	database, err := db.Open(url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if database.MigrationSteps() != 1 {
		t.Fatalf("steps %d, want 1", database.MigrationSteps())
	}
	version, err := database.UserVersion()
	if err != nil {
		t.Fatal(err)
	}
	if version != db.CurrentVersion {
		t.Fatalf("schema_version %d, want %d", version, db.CurrentVersion)
	}
	mustHaveColumn(t, url, "game", "account_id")
	mustHaveColumn(t, url, "match", "account_id")
	mustHaveColumn(t, url, "rating_history", "account_id")
	mustHaveColumn(t, url, "quiz_attempt", "account_id")
	mustHaveColumn(t, url, "quiz_history", "account_id")
	raw := openRaw(t, url)
	t.Cleanup(func() { _ = raw.Close() })
	var owner sql.NullString
	if err := raw.QueryRow(`SELECT account_id FROM game WHERE id='pre-account'`).Scan(&owner); err != nil {
		t.Fatal(err)
	}
	if owner.Valid {
		t.Fatalf("migration assigned account_id %q", owner.String)
	}
	var n int
	if err := raw.QueryRow(`SELECT COUNT(*) FROM local_import`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("local_import rows n=%d err %v", n, err)
	}
}

func TestOpenProfilesFromV3(t *testing.T) {
	url := db.CreateEmptyURL(t)
	ready, err := db.Open(url)
	if err != nil {
		t.Fatal(err)
	}
	if err := ready.Close(); err != nil {
		t.Fatal(err)
	}
	sqlDB := openRaw(t, url)
	if _, err := sqlDB.Exec(`UPDATE schema_version SET version = 3`); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.Exec(`ALTER TABLE account DROP COLUMN IF EXISTS country`); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.Exec(`ALTER TABLE account DROP COLUMN IF EXISTS avatar_id`); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.Exec(`ALTER TABLE account DROP COLUMN IF EXISTS handle_changed_at`); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.Exec(`
INSERT INTO account (id, handle, email, password_hash, status, created_at)
VALUES ('keep-acct', 'maya', NULL, 'xhash', 'active', 1700000000)`); err != nil {
		t.Fatal(err)
	}
	if err := sqlDB.Close(); err != nil {
		t.Fatal(err)
	}

	database, err := db.Open(url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if database.MigrationSteps() != db.CurrentVersion-3 {
		t.Fatalf("steps %d, want %d", database.MigrationSteps(), db.CurrentVersion-3)
	}
	version, err := database.UserVersion()
	if err != nil {
		t.Fatal(err)
	}
	if version != db.CurrentVersion {
		t.Fatalf("schema_version %d, want %d", version, db.CurrentVersion)
	}
	mustHaveColumn(t, url, "account", "country")
	mustHaveColumn(t, url, "account", "avatar_id")
	mustHaveColumn(t, url, "account", "handle_changed_at")
	raw := openRaw(t, url)
	t.Cleanup(func() { _ = raw.Close() })
	var handle, avatar string
	var changed int64
	if err := raw.QueryRow(`SELECT handle, avatar_id, handle_changed_at FROM account WHERE id='keep-acct'`).Scan(&handle, &avatar, &changed); err != nil {
		t.Fatal(err)
	}
	if handle != "maya" || avatar != "pip" || changed != 1700000000 {
		t.Fatalf("row handle=%s avatar=%s changed=%d", handle, avatar, changed)
	}
}

func TestOpenDatabaseTooNew(t *testing.T) {
	url := db.CreateEmptyURL(t)
	sqlDB := openRaw(t, url)
	var err error
	for _, stmt := range []string{
		`CREATE TABLE keep_me (id INTEGER PRIMARY KEY GENERATED BY DEFAULT AS IDENTITY, note TEXT)`,
		`INSERT INTO keep_me (note) VALUES ('untouched')`,
		`CREATE TABLE schema_version (version INTEGER NOT NULL)`,
		`INSERT INTO schema_version (version) VALUES (99)`,
	} {
		if _, err = sqlDB.Exec(stmt); err != nil {
			break
		}
	}
	_ = sqlDB.Close()
	if err != nil {
		t.Fatal(err)
	}

	database, err := db.Open(url)
	if database != nil {
		_ = database.Close()
		t.Fatal("Open succeeded on a too-new database")
	}
	if err == nil || !errors.Is(err, db.ErrDatabaseTooNew) {
		t.Fatalf("err %v, want ErrDatabaseTooNew", err)
	}
	if !strings.Contains(err.Error(), "database was written by a newer Pip; update the binary or restore a backup") {
		t.Fatalf("err %v", err)
	}

	sqlDB = openRaw(t, url)
	defer sqlDB.Close()
	var version int
	if err := sqlDB.QueryRow(`SELECT version FROM schema_version`).Scan(&version); err != nil {
		t.Fatal(err)
	}
	if version != 99 {
		t.Fatalf("schema_version %d, want 99", version)
	}
	var note string
	if err := sqlDB.QueryRow(`SELECT note FROM keep_me`).Scan(&note); err != nil || note != "untouched" {
		t.Fatalf("keep_me %q err %v", note, err)
	}
	var n int
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = current_schema() AND table_name IN ('game', 'quiz_position')`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatal("baseline created tables on a too-new database")
	}
}

func assertLegacyUpgrade(t *testing.T, url string, database *db.DB) {
	t.Helper()
	mustHaveColumn(t, url, "game", "result")
	mustHaveColumn(t, url, "game", "source")
	mustHaveColumn(t, url, "quiz_position", "tier")
	mustHaveColumn(t, url, "quiz_position", "turn")
	mustHaveColumn(t, url, "quiz_position", "source")
	mustHaveColumn(t, url, "quiz_position", "family")
	mustHaveColumn(t, url, "rating_history", "game_number")

	g, err := database.GetGame("legacy-game")
	if err != nil {
		t.Fatal(err)
	}
	if g.BotName != "Legacy Bot" || g.Equity != 1.25 || g.Status != "finished" || g.Result != "" || g.Source != "" {
		t.Fatalf("game %+v", g)
	}

	human, err := database.GetRating("human")
	if err != nil {
		t.Fatal(err)
	}
	if human.Rating != 1620.5 || human.Games != 7 {
		t.Fatalf("rating %+v", human)
	}

	history, err := database.ListHumanRatingHistory(10)
	if err != nil {
		t.Fatal(err)
	}
	if len(history) != 1 || history[0].GameID != "sess-1" || history[0].GameNumber != 1 || history[0].Rating != 1510 {
		t.Fatalf("rating_history %+v", history)
	}

	positions, err := database.ListQuizPositions(db.QuizPositionFilter{IncludeInactive: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(positions) != 1 || positions[0].Tier != "core" || positions[0].Family != "" || positions[0].Source != db.QuizSourceSeed {
		t.Fatalf("quiz_position %+v", positions)
	}
	if turn := quizPositionTurn(t, url, positions[0].XGID); turn != 1 {
		t.Fatalf("quiz turn %d, want 1", turn)
	}
}

func quizPositionTurn(t *testing.T, url, xgid string) int {
	t.Helper()
	sqlDB := openRaw(t, url)
	defer sqlDB.Close()
	var turn int
	if err := sqlDB.QueryRow(`SELECT turn FROM quiz_position WHERE xgid=$1`, xgid).Scan(&turn); err != nil {
		t.Fatal(err)
	}
	return turn
}

func mustHaveColumn(t *testing.T, url, table, column string) {
	t.Helper()
	sqlDB := openRaw(t, url)
	defer sqlDB.Close()
	var found bool
	if err := sqlDB.QueryRow(`
SELECT EXISTS (
  SELECT 1 FROM information_schema.columns
  WHERE table_schema = current_schema() AND table_name = $1 AND column_name = $2
)`, table, column).Scan(&found); err != nil {
		t.Fatal(err)
	}
	if !found {
		t.Fatalf("%s.%s missing", table, column)
	}
}

func seedLegacySchema(t *testing.T, url string) {
	t.Helper()
	sqlDB := openRaw(t, url)
	defer sqlDB.Close()

	blob, err := gamelog.Encode(gamelog.Header{
		Version:  gamelog.VersionV4,
		First:    gamelog.SideWhite,
		BotLevel: 2,
		OpenW:    6,
		OpenB:    5,
	}, []gamelog.Event{{Kind: gamelog.KindEnd, Winner: gamelog.SideBlack}})
	if err != nil {
		t.Fatal(err)
	}

	board := bg.NewStartingBoard()
	board.Turn = bg.White
	board.SetDice(3, 1)
	xgid := bg.EncodeXGID(&board)

	stmts := []string{
		`CREATE TABLE game (
  id TEXT PRIMARY KEY,
  created_at BIGINT NOT NULL,
  ended_at BIGINT,
  status TEXT NOT NULL,
  bot_name TEXT NOT NULL,
  bot_level INTEGER NOT NULL,
  first_side INTEGER NOT NULL,
  winner INTEGER NOT NULL DEFAULT 0,
  open_w INTEGER NOT NULL,
  open_b INTEGER NOT NULL,
  ply_count INTEGER NOT NULL DEFAULT 0,
  equity DOUBLE PRECISION NOT NULL DEFAULT 0,
  format INTEGER NOT NULL DEFAULT 1,
  moves BYTEA NOT NULL
)`,
		`CREATE TABLE rating (
  id TEXT PRIMARY KEY,
  kind TEXT NOT NULL,
  name TEXT NOT NULL,
  bot_level INTEGER NOT NULL DEFAULT 0,
  rating DOUBLE PRECISION NOT NULL,
  rd DOUBLE PRECISION NOT NULL,
  volatility DOUBLE PRECISION NOT NULL,
  games INTEGER NOT NULL DEFAULT 0,
  wins INTEGER NOT NULL DEFAULT 0,
  losses INTEGER NOT NULL DEFAULT 0,
  updated_at BIGINT NOT NULL
)`,
		`CREATE TABLE rating_history (
  id BIGINT GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY,
  game_id TEXT NOT NULL UNIQUE,
  played_at BIGINT NOT NULL,
  bot TEXT NOT NULL,
  result TEXT NOT NULL,
  rating DOUBLE PRECISION NOT NULL,
  rd DOUBLE PRECISION NOT NULL
)`,
		`CREATE TABLE quiz_position (
  id BIGINT GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY,
  xgid TEXT NOT NULL,
  die_one INTEGER NOT NULL,
  die_two INTEGER NOT NULL,
  active INTEGER NOT NULL DEFAULT 1,
  created_at BIGINT NOT NULL DEFAULT (EXTRACT(EPOCH FROM NOW())::BIGINT),
  UNIQUE (xgid, die_one, die_two)
)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := sqlDB.Exec(`
INSERT INTO game (id, created_at, ended_at, status, bot_name, bot_level, first_side, winner, open_w, open_b, ply_count, equity, format, moves)
VALUES ('legacy-game', 1700000000, 1700000100, 'finished', 'Legacy Bot', 2, 1, 2, 6, 5, 4, 1.25, 1, $1)`, blob); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.Exec(`
INSERT INTO rating (id, kind, name, bot_level, rating, rd, volatility, games, wins, losses, updated_at)
VALUES ('human', 'human', 'You', 0, 1620.5, 210.25, 0.06, 7, 4, 3, 1700000100)`); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.Exec(`
INSERT INTO rating_history (game_id, played_at, bot, result, rating, rd)
VALUES ('sess-1', 1700000000, 'basic', 'win', 1510, 300)`); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.Exec(`INSERT INTO quiz_position (xgid, die_one, die_two) VALUES ($1, 3, 1)`, xgid); err != nil {
		t.Fatal(err)
	}
}

func openRaw(t *testing.T, url string) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatal(err)
	}
	if err := sqlDB.Ping(); err != nil {
		t.Fatal(err)
	}
	return sqlDB
}
