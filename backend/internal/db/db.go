package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/Elliot727/pip-backend/internal/gamelog"
	_ "modernc.org/sqlite"
)

type DB struct {
	sql *sql.DB
}

type GameSummary struct {
	ID        string  `json:"id"`
	CreatedAt int64   `json:"createdAt"`
	EndedAt   *int64  `json:"endedAt,omitempty"`
	Status    string  `json:"status"` // playing | finished
	BotName   string  `json:"botName"`
	BotLevel  int     `json:"botLevel"`
	First     string  `json:"first"` // white | black
	Winner    string  `json:"winner,omitempty"`
	PlyCount  int     `json:"plyCount"`
	Equity    float64 `json:"equity"`
	OpenW     int     `json:"openW"`
	OpenB     int     `json:"openB"`
	// Result is "" for a normal game and "resigned" when the human resigned.
	Result string `json:"result,omitempty"`
}

type GameDetail struct {
	GameSummary
	Log *gamelog.Log `json:"log"`
}

func Open(path string) (*DB, error) {
	if path == "" {
		path = defaultPath()
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	sqlDB, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)")
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(1)
	d := &DB{sql: sqlDB}
	if err := d.migrate(); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	return d, nil
}

func defaultPath() string {
	if v := os.Getenv("PIP_DB"); v != "" {
		return v
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "pip.db"
	}
	return filepath.Join(home, ".pip", "pip.db")
}

func (d *DB) Path() string {
	// best-effort: not stored; callers use env
	return defaultPath()
}

func (d *DB) Close() error {
	return d.sql.Close()
}

func (d *DB) migrate() error {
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
  result      TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_game_created ON game(created_at DESC);
`)
	if err != nil {
		return err
	}
	if err := d.ensureGameResultColumn(); err != nil {
		return err
	}
	return d.migrateRatings()
}

// ensureGameResultColumn adds game.result on databases created before resign.
func (d *DB) ensureGameResultColumn() error {
	rows, err := d.sql.Query(`PRAGMA table_info(game)`)
	if err != nil {
		return err
	}
	found := false
	for rows.Next() {
		var cid, notnull, pk int
		var name, typ string
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &typ, &notnull, &dflt, &pk); err != nil {
			rows.Close()
			return err
		}
		if name == "result" {
			found = true
		}
	}
	err = rows.Err()
	rows.Close()
	if err != nil || found {
		return err
	}
	_, err = d.sql.Exec(`ALTER TABLE game ADD COLUMN result TEXT NOT NULL DEFAULT ''`)
	return err
}

func (d *DB) UpsertGame(id string, created time.Time, botName string, h gamelog.Header, events []gamelog.Event, status string, winner uint8, equity float64, result string) error {
	blob, err := gamelog.Encode(h, events)
	if err != nil {
		return err
	}
	ply := 0
	for _, e := range events {
		if e.Kind == gamelog.KindTurn || e.Kind == gamelog.KindPass {
			ply++
		}
	}
	var ended any
	if status == "finished" {
		ended = time.Now().Unix()
	}
	_, err = d.sql.Exec(`
INSERT INTO game (id, created_at, ended_at, status, bot_name, bot_level, first_side, winner, open_w, open_b, ply_count, equity, format, moves, result)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 1, ?, ?)
ON CONFLICT(id) DO UPDATE SET
  ended_at=excluded.ended_at,
  status=excluded.status,
  winner=excluded.winner,
  ply_count=excluded.ply_count,
  equity=excluded.equity,
  moves=excluded.moves,
  result=excluded.result
`, id, created.Unix(), ended, status, botName, int(h.BotLevel), int(h.First), int(winner),
		int(h.OpenW), int(h.OpenB), ply, equity, blob, result)
	return err
}

// AbandonPlaying marks other in-progress games abandoned (e.g. after starting a new one).
func (d *DB) AbandonPlaying(exceptID string) error {
	_, err := d.sql.Exec(`
UPDATE game SET status='abandoned', ended_at=COALESCE(ended_at, ?)
WHERE status='playing' AND id!=?`, time.Now().Unix(), exceptID)
	return err
}

func (d *DB) ListGames(limit int) ([]GameSummary, error) {
	if limit <= 0 || limit > 10000 {
		limit = 50
	}
	// Hide abandoned restarts — only finished games + the current playing one.
	rows, err := d.sql.Query(`
SELECT id, created_at, ended_at, status, bot_name, bot_level, first_side, winner, ply_count, equity, open_w, open_b, result
FROM game
WHERE status IN ('finished', 'playing')
ORDER BY created_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []GameSummary
	for rows.Next() {
		var g GameSummary
		var ended sql.NullInt64
		var first, winner int
		if err := rows.Scan(&g.ID, &g.CreatedAt, &ended, &g.Status, &g.BotName, &g.BotLevel,
			&first, &winner, &g.PlyCount, &g.Equity, &g.OpenW, &g.OpenB, &g.Result); err != nil {
			return nil, err
		}
		if ended.Valid {
			v := ended.Int64
			g.EndedAt = &v
		}
		g.First = sideName(first)
		if winner != 0 {
			g.Winner = sideName(winner)
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

func (d *DB) GetGame(id string) (*GameDetail, error) {
	var g GameDetail
	var ended sql.NullInt64
	var first, winner, format int
	var blob []byte
	err := d.sql.QueryRow(`
SELECT id, created_at, ended_at, status, bot_name, bot_level, first_side, winner, ply_count, equity, open_w, open_b, format, moves, result
FROM game WHERE id=?`, id).Scan(
		&g.ID, &g.CreatedAt, &ended, &g.Status, &g.BotName, &g.BotLevel,
		&first, &winner, &g.PlyCount, &g.Equity, &g.OpenW, &g.OpenB, &format, &blob, &g.Result,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("game not found")
	}
	if err != nil {
		return nil, err
	}
	if ended.Valid {
		v := ended.Int64
		g.EndedAt = &v
	}
	g.First = sideName(first)
	if winner != 0 {
		g.Winner = sideName(winner)
	}
	log, err := gamelog.Decode(blob)
	if err != nil {
		return nil, fmt.Errorf("decode moves: %w", err)
	}
	g.Log = log
	return &g, nil
}

func sideName(s int) string {
	if s == int(gamelog.SideBlack) {
		return "black"
	}
	if s == int(gamelog.SideWhite) {
		return "white"
	}
	return ""
}
