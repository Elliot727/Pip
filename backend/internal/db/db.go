package db

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/Elliot727/pip-backend/internal/gamelog"
	"github.com/Elliot727/pip-backend/internal/quizindex"
	_ "modernc.org/sqlite"
)

type DB struct {
	sql            *sql.DB
	migrationSteps int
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
	// Source is "import" for match-file imports. Live games omit it.
	Source string `json:"source,omitempty"`
	// GradeCounts tallies the human's graded decisions in this game.
	GradeCounts GradeCounts `json:"gradeCounts"`
	// HumanSide is "white" or "black" when the log recorded it.
	// Omitted for legacy logs (byte 14 = 0), which reviews treat as White.
	HumanSide string `json:"humanSide,omitempty"`
	// Match is set when this game belongs to a persisted match. Money games omit it.
	Match *MatchSummary `json:"match,omitempty"`
}

// MatchSummary is the additive match object on history list rows (PIP-42).
type MatchSummary struct {
	ID         string `json:"id"`
	Length     int    `json:"length"`
	ScoreWhite int    `json:"scoreWhite"`
	ScoreBlack int    `json:"scoreBlack"`
}

// MatchRecord is the persisted match table (PIP-42). Distinct from rating MatchRow.
type MatchRecord struct {
	ID         string
	CreatedAt  int64
	EndedAt    *int64
	BotName    string
	BotLevel   int
	Length     int
	ScoreWhite int
	ScoreBlack int
	Winner     int
	Status     string
}

// GradeCounts is how many human decisions fell in each existing grade band.
type GradeCounts struct {
	Top      int `json:"top"`
	Good     int `json:"good"`
	Doubtful int `json:"doubtful"`
	Error    int `json:"error"`
	Blunder  int `json:"blunder"`
}

type GameDetail struct {
	GameSummary
	Log       *gamelog.Log       `json:"log"`
	CubeValue int                `json:"cubeValue,omitempty"`
	CubeOwner string             `json:"cubeOwner,omitempty"`
	Match     *gamelog.MatchInfo `json:"match,omitempty"`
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

// OpenReadOnly opens an existing database for reads only. It does not create
// directories, migrate, or set WAL. Use this for tools that must not block or
// modify a live PIP_DB.
func OpenReadOnly(path string) (*DB, error) {
	if path == "" {
		path = defaultPath()
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}
	dsn := "file:" + filepath.ToSlash(abs) + "?mode=ro&_pragma=busy_timeout(5000)"
	sqlDB, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(1)
	if err := sqlDB.Ping(); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	return &DB{sql: sqlDB}, nil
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

// PingContext is a 1s-budget health probe for GET /health.
func (d *DB) PingContext(ctx context.Context) error {
	if d == nil || d.sql == nil {
		return fmt.Errorf("database closed")
	}
	return d.sql.PingContext(ctx)
}

func (d *DB) ensureGameSourceColumn() error {
	found, err := d.columnExists("game", "source")
	if err != nil || found {
		return err
	}
	_, err = d.sql.Exec(`ALTER TABLE game ADD COLUMN source TEXT NOT NULL DEFAULT ''`)
	return err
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

// migratePersistMatches is schema v2: a match table and nullable game.match_id /
// game.game_number. Existing game rows stay readable with those columns null.
func (d *DB) migratePersistMatches() error {
	_, err := d.sql.Exec(`
CREATE TABLE IF NOT EXISTS "match" (
  id           TEXT PRIMARY KEY,
  created_at   INTEGER,
  ended_at     INTEGER,
  bot_name     TEXT,
  bot_level    INTEGER,
  length       INTEGER,
  score_white  INTEGER,
  score_black  INTEGER,
  winner       INTEGER,
  status       TEXT
);
`)
	if err != nil {
		return err
	}
	if err := d.ensureGameMatchIDColumn(); err != nil {
		return err
	}
	if err := d.ensureGameGameNumberColumn(); err != nil {
		return err
	}
	_, err = d.sql.Exec(`CREATE INDEX IF NOT EXISTS idx_game_match ON game(match_id)`)
	return err
}

func (d *DB) ensureGameMatchIDColumn() error {
	found, err := d.columnExists("game", "match_id")
	if err != nil || found {
		return err
	}
	_, err = d.sql.Exec(`ALTER TABLE game ADD COLUMN match_id TEXT`)
	return err
}

func (d *DB) ensureGameGameNumberColumn() error {
	found, err := d.columnExists("game", "game_number")
	if err != nil || found {
		return err
	}
	_, err = d.sql.Exec(`ALTER TABLE game ADD COLUMN game_number INTEGER`)
	return err
}

// UpsertMatch writes the match row at start and updates score/status as it ends.
func (d *DB) UpsertMatch(m MatchRecord) error {
	if m.ID == "" || m.Length <= 0 {
		return fmt.Errorf("invalid match")
	}
	var ended any
	if m.EndedAt != nil {
		ended = *m.EndedAt
	}
	_, err := d.sql.Exec(`
INSERT INTO "match" (id, created_at, ended_at, bot_name, bot_level, length, score_white, score_black, winner, status)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(id) DO UPDATE SET
  ended_at=excluded.ended_at,
  score_white=excluded.score_white,
  score_black=excluded.score_black,
  winner=excluded.winner,
  status=excluded.status
`, m.ID, m.CreatedAt, ended, m.BotName, m.BotLevel, m.Length, m.ScoreWhite, m.ScoreBlack, m.Winner, m.Status)
	return err
}

// LinkGameMatch sets nullable game.match_id and game.game_number.
func (d *DB) LinkGameMatch(gameID, matchID string, gameNumber int) error {
	if gameID == "" || matchID == "" {
		return fmt.Errorf("invalid match link")
	}
	_, err := d.sql.Exec(`UPDATE game SET match_id=?, game_number=? WHERE id=?`, matchID, gameNumber, gameID)
	return err
}

// GetMatch returns one match row, or an error if it is missing.
func (d *DB) GetMatch(id string) (*MatchRecord, error) {
	var m MatchRecord
	var ended sql.NullInt64
	err := d.sql.QueryRow(`
SELECT id, created_at, ended_at, bot_name, bot_level, length, score_white, score_black, winner, status
FROM "match" WHERE id=?`, id).Scan(
		&m.ID, &m.CreatedAt, &ended, &m.BotName, &m.BotLevel, &m.Length, &m.ScoreWhite, &m.ScoreBlack, &m.Winner, &m.Status,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("match not found")
	}
	if err != nil {
		return nil, err
	}
	if ended.Valid {
		v := ended.Int64
		m.EndedAt = &v
	}
	return &m, nil
}

func (d *DB) UpsertGame(id string, created time.Time, botName string, h gamelog.Header, events []gamelog.Event, status string, winner uint8, equity float64, result, source string) error {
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
	tx, err := d.sql.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	_, err = tx.Exec(`
INSERT INTO game (id, created_at, ended_at, status, bot_name, bot_level, first_side, winner, open_w, open_b, ply_count, equity, format, moves, result, source)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 1, ?, ?, ?)
ON CONFLICT(id) DO UPDATE SET
  ended_at=excluded.ended_at,
  status=excluded.status,
  winner=excluded.winner,
  ply_count=excluded.ply_count,
  equity=excluded.equity,
  moves=excluded.moves,
  result=excluded.result,
  source=excluded.source
`, id, created.Unix(), ended, status, botName, int(h.BotLevel), int(h.First), int(winner),
		int(h.OpenW), int(h.OpenB), ply, equity, blob, result, source)
	if err != nil {
		return err
	}
	if status == "abandoned" {
		if _, err := tx.Exec(`DELETE FROM quiz_history WHERE game_id=?`, id); err != nil {
			return err
		}
	} else {
		if err := replaceQuizHistory(tx, id, quizindex.FromLog(&gamelog.Log{Header: h, Events: events})); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// AbandonPlaying marks other in-progress games abandoned (e.g. after starting a new one).
func (d *DB) AbandonPlaying(exceptID string) error {
	tx, err := d.sql.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`
UPDATE game SET status='abandoned', ended_at=COALESCE(ended_at, ?)
WHERE status='playing' AND id!=?`, time.Now().Unix(), exceptID); err != nil {
		return err
	}
	if _, err := tx.Exec(`
DELETE FROM quiz_history
WHERE game_id IN (SELECT id FROM game WHERE status='abandoned')`); err != nil {
		return err
	}
	if _, err := tx.Exec(`
UPDATE "match" SET status='abandoned', ended_at=COALESCE(ended_at, ?)
WHERE status='playing' AND id IN (
  SELECT match_id FROM game WHERE status='abandoned' AND match_id IS NOT NULL
)`, time.Now().Unix()); err != nil {
		return err
	}
	return tx.Commit()
}

func (d *DB) GetGame(id string) (*GameDetail, error) {
	var g GameDetail
	var ended sql.NullInt64
	var first, winner, format int
	var blob []byte
	err := d.sql.QueryRow(`
SELECT id, created_at, ended_at, status, bot_name, bot_level, first_side, winner, ply_count, equity, open_w, open_b, format, moves, result, source
FROM game WHERE id=?`, id).Scan(
		&g.ID, &g.CreatedAt, &ended, &g.Status, &g.BotName, &g.BotLevel,
		&first, &winner, &g.PlyCount, &g.Equity, &g.OpenW, &g.OpenB, &format, &blob, &g.Result, &g.Source,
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
	g.HumanSide = humanSideJSON(log.Header.HumanSide)
	g.GradeCounts = countsFromEvents(log.Events, log.Header.EffectiveHumanSide())
	if log.Header.Version >= gamelog.VersionV5 {
		cube, owner := gamelog.CubeFromLog(log)
		g.CubeValue = cube
		g.CubeOwner = gamelog.CubeOwnerName(owner)
		g.Match = log.Header.Match()
	}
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
