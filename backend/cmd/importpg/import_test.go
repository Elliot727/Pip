package main

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/gamelog"
	_ "modernc.org/sqlite"
)

func TestRunUsage(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"extra"}, &stdout, &stderr); code != 2 {
		t.Fatalf("code %d", code)
	}
}

func TestDryRunWritesBackupNotPostgres(t *testing.T) {
	src := seedSQLite(t)
	before := hashFile(t, src)
	dst := db.OpenTest(t)
	backupDir := t.TempDir()
	fixed := time.Date(2026, 12, 18, 15, 4, 5, 0, time.UTC)
	orig := now
	now = func() time.Time { return fixed }
	defer func() { now = orig }()

	var stdout, stderr bytes.Buffer
	code := run([]string{"-db", src, "-url", dst.URL(), "-dry-run", "-backup-dir", backupDir}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("code %d stderr %s stdout %s", code, stderr.String(), stdout.String())
	}
	if !strings.Contains(stdout.String(), "dry-run") {
		t.Fatalf("stdout %s", stdout.String())
	}
	if _, err := os.Stat(filepath.Join(backupDir, "pip-20261218-150405.db")); err != nil {
		t.Fatalf("missing backup: %v\n%s", err, stdout.String())
	}
	if hashFile(t, src) != before {
		t.Fatal("sqlite file changed")
	}
	var n int
	if err := dst.QueryRow(`SELECT COUNT(*) FROM game`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("dry-run wrote %d games", n)
	}
}

func TestImportCopiesEveryTableAndIsIdempotent(t *testing.T) {
	src := seedSQLite(t)
	before := hashFile(t, src)
	dst := db.OpenTest(t)
	backupDir := t.TempDir()

	var stdout, stderr bytes.Buffer
	code := run([]string{"-db", src, "-url", dst.URL(), "-backup-dir", backupDir}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("code %d stderr %s stdout %s", code, stderr.String(), stdout.String())
	}
	if !strings.Contains(stdout.String(), "PASS") {
		t.Fatalf("stdout %s", stdout.String())
	}
	if hashFile(t, src) != before {
		t.Fatal("sqlite file changed")
	}
	assertCopied(t, dst)

	stdout.Reset()
	stderr.Reset()
	code = run([]string{"-db", src, "-url", dst.URL(), "-backup-dir", backupDir}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("second import code %d stderr %s stdout %s", code, stderr.String(), stdout.String())
	}
	assertCopied(t, dst)

	var maxID int64
	if err := dst.QueryRow(`SELECT MAX(id) FROM quiz_position`).Scan(&maxID); err != nil {
		t.Fatal(err)
	}
	if err := dst.AddCuratedQuizPosition(uniqueXGID(t, 4, 2), [2]int{4, 2}, "core"); err != nil {
		t.Fatal(err)
	}
	var newID int64
	if err := dst.QueryRow(`SELECT id FROM quiz_position WHERE die_one=4 AND die_two=2`).Scan(&newID); err != nil {
		t.Fatal(err)
	}
	if newID <= maxID {
		t.Fatalf("new id %d not past imported max %d", newID, maxID)
	}
}

func TestImportRefusesConflictWithoutForce(t *testing.T) {
	src := seedSQLite(t)
	dst := db.OpenTest(t)
	backupDir := t.TempDir()
	if code := run([]string{"-db", src, "-url", dst.URL(), "-backup-dir", backupDir}, io.Discard, io.Discard); code != 0 {
		t.Fatal("first import failed")
	}
	if _, err := dst.Exec(`UPDATE game SET bot_name=? WHERE id=?`, "mutated", "g1"); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	code := run([]string{"-db", src, "-url", dst.URL(), "-backup-dir", backupDir}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("code %d want 1 stdout %s stderr %s", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stderr.String(), "conflicting") || !strings.Contains(stderr.String(), "-force") {
		t.Fatalf("stderr %s", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = run([]string{"-db", src, "-url", dst.URL(), "-force", "-backup-dir", backupDir}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("force code %d stderr %s stdout %s", code, stderr.String(), stdout.String())
	}
	var name string
	if err := dst.QueryRow(`SELECT bot_name FROM game WHERE id=?`, "g1").Scan(&name); err != nil {
		t.Fatal(err)
	}
	if name != "2. 0-Ply Basic" {
		t.Fatalf("force did not restore bot_name %q", name)
	}
}

func TestImportMissingDATABASE_URL(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	src := seedSQLite(t)
	var stdout, stderr bytes.Buffer
	code := run([]string{"-db", src, "-backup-dir", t.TempDir()}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("code %d stderr %s", code, stderr.String())
	}
}

func assertCopied(t *testing.T, dst *db.DB) {
	t.Helper()
	want := map[string]int64{
		"match":              1,
		"game":               1,
		"pair_stats":         1,
		"rating_match":       1,
		"rating_history":     1,
		"quiz_attempt":       1,
		"quiz_position":      1,
		"quiz_cube_position": 1,
		"quiz_history":       1,
	}
	for table, n := range want {
		var got int64
		if err := dst.QueryRow(`SELECT COUNT(*) FROM ` + db.QuoteTable(table)).Scan(&got); err != nil {
			t.Fatalf("%s: %v", table, err)
		}
		if got != n {
			t.Fatalf("%s count %d, want %d", table, got, n)
		}
	}
	g, err := dst.GetGame("g1")
	if err != nil {
		t.Fatal(err)
	}
	if g.Log.Header.Version != gamelog.VersionV6 {
		t.Fatalf("decoded version %d", g.Log.Header.Version)
	}
	if len(g.Log.Events) != 2 {
		t.Fatalf("events %d", len(g.Log.Events))
	}
}

func hashFile(t *testing.T, path string) string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		t.Fatal(err)
	}
	return string(h.Sum(nil))
}

func uniqueXGID(t *testing.T, d1, d2 int) string {
	t.Helper()
	b := bg.NewStartingBoard()
	b.Turn = bg.White
	b.SetDice(int8(d1), int8(d2))
	return bg.EncodeXGID(&b)
}

func seedSQLite(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "pip.db")
	sqlDB, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = sqlDB.Close() }()
	blob, err := gamelog.Encode(gamelog.Header{
		Version:   gamelog.VersionV6,
		First:     gamelog.SideWhite,
		BotLevel:  uint8(bg.DiffBasic0),
		OpenW:     3,
		OpenB:     1,
		Analysis:  1,
		HumanSide: gamelog.SideWhite,
	}, []gamelog.Event{
		{Kind: gamelog.KindTurn, Side: gamelog.SideWhite, D1: 3, D2: 1, Plays: []gamelog.Play{{From: 8, To: 5}, {From: 6, To: 5}}},
		{Kind: gamelog.KindEnd, Winner: gamelog.SideWhite},
	})
	if err != nil {
		t.Fatal(err)
	}
	xgid := uniqueXGID(t, 3, 1)
	for _, stmt := range sqliteSchema {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}
	if _, err := sqlDB.Exec(`INSERT INTO "match" (id, created_at, ended_at, bot_name, bot_level, length, score_white, score_black, winner, status)
VALUES ('m1', 1, 2, '2. 0-Ply Basic', 2, 7, 7, 3, 1, 'finished')`); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.Exec(`INSERT INTO game (id, created_at, ended_at, status, bot_name, bot_level, first_side, winner, open_w, open_b, ply_count, equity, format, moves, result, source, match_id, game_number)
VALUES ('g1', 10, 20, 'finished', '2. 0-Ply Basic', 2, 1, 1, 3, 1, 2, 0.5, 1, ?, '', '', 'm1', 1)`, blob); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.Exec(`INSERT INTO rating (id, kind, name, bot_level, rating, rd, volatility, games, wins, losses, updated_at)
VALUES ('human', 'human', 'You', 0, 1600, 80, 0.06, 4, 3, 1, 30)`); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.Exec(`INSERT INTO pair_stats (player_a, player_b, games, a_wins, b_wins, last_at)
VALUES ('human', 'bot:basic', 4, 3, 1, 30)`); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.Exec(`INSERT INTO rating_match (id, played_at, white_id, black_id, winner, source, white_rating, black_rating, white_rd, black_rd)
VALUES (9, 30, 'human', 'bot:basic', 'white', 'live', 1600, 950, 80, 80)`); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.Exec(`INSERT INTO rating_history (id, game_id, game_number, played_at, bot, result, rating, rd)
VALUES (9, 'g1', 1, 30, 'bot:basic', 'win', 1600, 80)`); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.Exec(`INSERT INTO quiz_attempt (id, player_id, played_at, xgid, dice, move, equity_loss, rating_before, rating_after)
VALUES (9, 'human', 40, ?, '3-1', '8/5 6/5', 0, 1500, 1510)`, xgid); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.Exec(`INSERT INTO quiz_position (id, xgid, die_one, die_two, tier, turn, source, family, active, created_at)
VALUES (9, ?, 3, 1, 'core', 1, 'gnu', 'opening', 1, 50)`, xgid); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.Exec(`INSERT INTO quiz_cube_position (id, xgid, prompt, turn, active, created_at)
VALUES (9, ?, 'double', 1, 1, 50)`, xgid); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.Exec(`INSERT INTO quiz_history (id, game_id, side, xgid, die_one, die_two, loss_milli, tags)
VALUES (9, 'g1', 1, ?, 3, 1, 0, 'opening')`, xgid); err != nil {
		t.Fatal(err)
	}
	return path
}

var sqliteSchema = []string{
	`CREATE TABLE "match" (
  id TEXT PRIMARY KEY, created_at INTEGER, ended_at INTEGER, bot_name TEXT, bot_level INTEGER,
  length INTEGER, score_white INTEGER, score_black INTEGER, winner INTEGER, status TEXT)`,
	`CREATE TABLE game (
  id TEXT PRIMARY KEY, created_at INTEGER NOT NULL, ended_at INTEGER, status TEXT NOT NULL,
  bot_name TEXT NOT NULL, bot_level INTEGER NOT NULL, first_side INTEGER NOT NULL,
  winner INTEGER NOT NULL DEFAULT 0, open_w INTEGER NOT NULL, open_b INTEGER NOT NULL,
  ply_count INTEGER NOT NULL DEFAULT 0, equity REAL NOT NULL DEFAULT 0, format INTEGER NOT NULL DEFAULT 1,
  moves BLOB NOT NULL, result TEXT NOT NULL DEFAULT '', source TEXT NOT NULL DEFAULT '',
  match_id TEXT, game_number INTEGER)`,
	`CREATE TABLE rating (
  id TEXT PRIMARY KEY, kind TEXT NOT NULL, name TEXT NOT NULL, bot_level INTEGER NOT NULL DEFAULT 0,
  rating REAL NOT NULL, rd REAL NOT NULL, volatility REAL NOT NULL, games INTEGER NOT NULL DEFAULT 0,
  wins INTEGER NOT NULL DEFAULT 0, losses INTEGER NOT NULL DEFAULT 0, updated_at INTEGER NOT NULL)`,
	`CREATE TABLE pair_stats (
  player_a TEXT NOT NULL, player_b TEXT NOT NULL, games INTEGER NOT NULL DEFAULT 0,
  a_wins INTEGER NOT NULL DEFAULT 0, b_wins INTEGER NOT NULL DEFAULT 0, last_at INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (player_a, player_b))`,
	`CREATE TABLE rating_match (
  id INTEGER PRIMARY KEY AUTOINCREMENT, played_at INTEGER NOT NULL, white_id TEXT NOT NULL, black_id TEXT NOT NULL,
  winner TEXT NOT NULL, source TEXT NOT NULL, white_rating REAL NOT NULL, black_rating REAL NOT NULL,
  white_rd REAL NOT NULL, black_rd REAL NOT NULL)`,
	`CREATE TABLE rating_history (
  id INTEGER PRIMARY KEY AUTOINCREMENT, game_id TEXT NOT NULL, game_number INTEGER NOT NULL DEFAULT 1,
  played_at INTEGER NOT NULL, bot TEXT NOT NULL, result TEXT NOT NULL, rating REAL NOT NULL, rd REAL NOT NULL,
  UNIQUE (game_id, game_number))`,
	`CREATE TABLE quiz_attempt (
  id INTEGER PRIMARY KEY AUTOINCREMENT, player_id TEXT NOT NULL, played_at INTEGER NOT NULL,
  xgid TEXT NOT NULL, dice TEXT NOT NULL, move TEXT NOT NULL, equity_loss REAL NOT NULL,
  rating_before REAL NOT NULL, rating_after REAL NOT NULL)`,
	`CREATE TABLE quiz_position (
  id INTEGER PRIMARY KEY AUTOINCREMENT, xgid TEXT NOT NULL, die_one INTEGER NOT NULL, die_two INTEGER NOT NULL,
  tier TEXT NOT NULL DEFAULT 'core', turn INTEGER NOT NULL DEFAULT 1, source TEXT NOT NULL DEFAULT 'seedquiz',
  family TEXT NOT NULL DEFAULT '', active INTEGER NOT NULL DEFAULT 1, created_at INTEGER NOT NULL DEFAULT 0,
  UNIQUE (xgid, die_one, die_two))`,
	`CREATE TABLE quiz_cube_position (
  id INTEGER PRIMARY KEY AUTOINCREMENT, xgid TEXT NOT NULL, prompt TEXT NOT NULL, turn INTEGER NOT NULL DEFAULT 1,
  active INTEGER NOT NULL DEFAULT 1, created_at INTEGER NOT NULL DEFAULT 0, UNIQUE (xgid, prompt))`,
	`CREATE TABLE quiz_history (
  id INTEGER PRIMARY KEY AUTOINCREMENT, game_id TEXT NOT NULL, side INTEGER NOT NULL,
  xgid TEXT NOT NULL, die_one INTEGER NOT NULL, die_two INTEGER NOT NULL, loss_milli INTEGER NOT NULL,
  tags TEXT NOT NULL DEFAULT '')`,
}
