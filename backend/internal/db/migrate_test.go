package db_test

import (
	"database/sql"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/gamelog"
	_ "modernc.org/sqlite"
)

func TestOpenUpgradesLegacySchemaAndSetsUserVersion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pip.db")
	seedLegacySchema(t, path)

	first, err := db.Open(path)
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
		t.Fatalf("user_version %d, want %d", version, db.CurrentVersion)
	}
	assertLegacyUpgrade(t, path, first)
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}

	second, err := db.Open(path)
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
		t.Fatalf("second Open user_version %d", version)
	}
	assertLegacyUpgrade(t, path, second)
}

func TestOpenFreshDatabaseSetsBaselineVersion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pip.db")
	database, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Error(err)
		}
	})
	if database.MigrationSteps() != db.CurrentVersion {
		t.Fatalf("steps %d, want %d", database.MigrationSteps(), db.CurrentVersion)
	}
	version, err := database.UserVersion()
	if err != nil {
		t.Fatal(err)
	}
	if version != db.CurrentVersion {
		t.Fatalf("user_version %d, want %d", version, db.CurrentVersion)
	}
}

func TestOpenPersistMatchesFromV1(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pip.db")
	seedLegacySchema(t, path)
	sqlDB := openRawMigrate(t, path)
	_, err := sqlDB.Exec(`PRAGMA user_version = 1`)
	if cerr := sqlDB.Close(); cerr != nil {
		t.Fatal(cerr)
	}
	if err != nil {
		t.Fatal(err)
	}

	database, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Error(err)
		}
	})
	if database.MigrationSteps() != 1 {
		t.Fatalf("steps %d, want 1", database.MigrationSteps())
	}
	version, err := database.UserVersion()
	if err != nil {
		t.Fatal(err)
	}
	if version != db.CurrentVersion {
		t.Fatalf("user_version %d", version)
	}
	mustHaveColumn(t, path, "game", "match_id")
	mustHaveColumn(t, path, "game", "game_number")
	raw := openRawMigrate(t, path)
	t.Cleanup(func() {
		if err := raw.Close(); err != nil {
			t.Error(err)
		}
	})
	var n int
	if err := raw.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='match'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("match table n=%d err %v", n, err)
	}
	var id string
	if err := raw.QueryRow(`SELECT id FROM game WHERE id='legacy-game'`).Scan(&id); err != nil || id != "legacy-game" {
		t.Fatalf("legacy game %q err %v", id, err)
	}
}

func TestOpenDatabaseTooNew(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pip.db")
	sqlDB := openRawMigrate(t, path)
	_, err := sqlDB.Exec(`
CREATE TABLE keep_me (id INTEGER PRIMARY KEY, note TEXT);
INSERT INTO keep_me (note) VALUES ('untouched');
`)
	if err == nil {
		_, err = sqlDB.Exec(`PRAGMA user_version = 99`)
	}
	sqlDB.Close()
	if err != nil {
		t.Fatal(err)
	}

	database, err := db.Open(path)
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

	sqlDB = openRawMigrate(t, path)
	defer sqlDB.Close()
	var version int
	if err := sqlDB.QueryRow(`PRAGMA user_version`).Scan(&version); err != nil {
		t.Fatal(err)
	}
	if version != 99 {
		t.Fatalf("user_version %d, want 99", version)
	}
	var note string
	if err := sqlDB.QueryRow(`SELECT note FROM keep_me`).Scan(&note); err != nil || note != "untouched" {
		t.Fatalf("keep_me %q err %v", note, err)
	}
	var n int
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name IN ('game', 'quiz_position')`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatal("baseline created tables on a too-new database")
	}
}

func assertLegacyUpgrade(t *testing.T, path string, database *db.DB) {
	t.Helper()
	mustHaveColumn(t, path, "game", "result")
	mustHaveColumn(t, path, "game", "source")
	mustHaveColumn(t, path, "quiz_position", "tier")
	mustHaveColumn(t, path, "quiz_position", "turn")
	mustHaveColumn(t, path, "quiz_position", "source")
	mustHaveColumn(t, path, "quiz_position", "family")
	mustHaveColumn(t, path, "rating_history", "game_number")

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
	if turn := quizPositionTurn(t, path, positions[0].XGID); turn != 1 {
		t.Fatalf("quiz turn %d, want 1", turn)
	}
}

func quizPositionTurn(t *testing.T, path, xgid string) int {
	t.Helper()
	sqlDB := openRawMigrate(t, path)
	defer sqlDB.Close()
	var turn int
	if err := sqlDB.QueryRow(`SELECT turn FROM quiz_position WHERE xgid=?`, xgid).Scan(&turn); err != nil {
		t.Fatal(err)
	}
	return turn
}

func mustHaveColumn(t *testing.T, path, table, column string) {
	t.Helper()
	sqlDB := openRawMigrate(t, path)
	defer sqlDB.Close()
	rows, err := sqlDB.Query(`PRAGMA table_info(` + table + `)`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var cid, notnull, pk int
		var name, typ string
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &typ, &notnull, &dflt, &pk); err != nil {
			t.Fatal(err)
		}
		if name == column {
			return
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	t.Fatalf("%s.%s missing", table, column)
}

func seedLegacySchema(t *testing.T, path string) {
	t.Helper()
	sqlDB := openRawMigrate(t, path)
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

	_, err = sqlDB.Exec(`
CREATE TABLE game (
  id TEXT PRIMARY KEY,
  created_at INTEGER NOT NULL,
  ended_at INTEGER,
  status TEXT NOT NULL,
  bot_name TEXT NOT NULL,
  bot_level INTEGER NOT NULL,
  first_side INTEGER NOT NULL,
  winner INTEGER NOT NULL DEFAULT 0,
  open_w INTEGER NOT NULL,
  open_b INTEGER NOT NULL,
  ply_count INTEGER NOT NULL DEFAULT 0,
  equity REAL NOT NULL DEFAULT 0,
  format INTEGER NOT NULL DEFAULT 1,
  moves BLOB NOT NULL
);
CREATE TABLE rating (
  id TEXT PRIMARY KEY,
  kind TEXT NOT NULL,
  name TEXT NOT NULL,
  bot_level INTEGER NOT NULL DEFAULT 0,
  rating REAL NOT NULL,
  rd REAL NOT NULL,
  volatility REAL NOT NULL,
  games INTEGER NOT NULL DEFAULT 0,
  wins INTEGER NOT NULL DEFAULT 0,
  losses INTEGER NOT NULL DEFAULT 0,
  updated_at INTEGER NOT NULL
);
CREATE TABLE rating_history (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  game_id TEXT NOT NULL UNIQUE,
  played_at INTEGER NOT NULL,
  bot TEXT NOT NULL,
  result TEXT NOT NULL,
  rating REAL NOT NULL,
  rd REAL NOT NULL
);
CREATE TABLE quiz_position (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  xgid TEXT NOT NULL,
  die_one INTEGER NOT NULL,
  die_two INTEGER NOT NULL,
  active INTEGER NOT NULL DEFAULT 1,
  created_at INTEGER NOT NULL DEFAULT (unixepoch()),
  UNIQUE (xgid, die_one, die_two)
);`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.Exec(`
INSERT INTO game (id, created_at, ended_at, status, bot_name, bot_level, first_side, winner, open_w, open_b, ply_count, equity, format, moves)
VALUES ('legacy-game', 1700000000, 1700000100, 'finished', 'Legacy Bot', 2, 1, 2, 6, 5, 4, 1.25, 1, ?)`, blob); err != nil {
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
	if _, err := sqlDB.Exec(`INSERT INTO quiz_position (xgid, die_one, die_two) VALUES (?, 3, 1)`, xgid); err != nil {
		t.Fatal(err)
	}
}

func openRawMigrate(t *testing.T, path string) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	return sqlDB
}
