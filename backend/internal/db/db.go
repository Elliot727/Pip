package db

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/Elliot727/pip-backend/internal/gamelog"
	"github.com/Elliot727/pip-backend/internal/quizindex"
	_ "github.com/jackc/pgx/v5/stdlib"
)

type DB struct {
	sql            *sql.DB
	url            string
	migrationSteps int
	closeOnce      sync.Once
	closeErr       error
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

// AccountID scopes user-created game data. Empty means legacy anonymous data.
// It is intentionally not exposed in API JSON.
type AccountScoped struct {
	AccountID string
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

// Open connects to PostgreSQL using databaseURL, or DATABASE_URL when empty,
// and applies versioned migrations.
func Open(databaseURL string) (*DB, error) {
	if databaseURL == "" {
		databaseURL = strings.TrimSpace(os.Getenv("DATABASE_URL"))
	}
	if databaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}
	sqlDB, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(10)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(time.Hour)
	if err := sqlDB.Ping(); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	d := &DB{sql: sqlDB, url: databaseURL}
	if err := d.migrate(); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	return d, nil
}

// URL is the PostgreSQL connection string this handle was opened with.
func (d *DB) URL() string {
	return d.url
}

func (d *DB) Close() error {
	if d == nil {
		return nil
	}
	d.closeOnce.Do(func() {
		if d.sql != nil {
			d.closeErr = d.sql.Close()
		}
	})
	return d.closeErr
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
	_, err = d.exec(`ALTER TABLE game ADD COLUMN source TEXT NOT NULL DEFAULT ''`)
	return err
}

// ensureGameResultColumn adds game.result on databases created before resign.
func (d *DB) ensureGameResultColumn() error {
	found, err := d.columnExists("game", "result")
	if err != nil || found {
		return err
	}
	_, err = d.exec(`ALTER TABLE game ADD COLUMN result TEXT NOT NULL DEFAULT ''`)
	return err
}

// migratePersistMatches is schema v2: a match table and nullable game.match_id /
// game.game_number. Existing game rows stay readable with those columns null.
func (d *DB) migratePersistMatches() error {
	_, err := d.exec(`
CREATE TABLE IF NOT EXISTS "match" (
  id           TEXT PRIMARY KEY,
  created_at   BIGINT,
  ended_at     BIGINT,
  bot_name     TEXT,
  bot_level    INTEGER,
  length       INTEGER,
  score_white  INTEGER,
  score_black  INTEGER,
  winner       INTEGER,
  status       TEXT
)`)
	if err != nil {
		return err
	}
	if err := d.ensureGameMatchIDColumn(); err != nil {
		return err
	}
	if err := d.ensureGameGameNumberColumn(); err != nil {
		return err
	}
	_, err = d.exec(`CREATE INDEX IF NOT EXISTS idx_game_match ON game(match_id)`)
	return err
}

func (d *DB) ensureGameMatchIDColumn() error {
	found, err := d.columnExists("game", "match_id")
	if err != nil || found {
		return err
	}
	_, err = d.exec(`ALTER TABLE game ADD COLUMN match_id TEXT`)
	return err
}

func (d *DB) ensureGameGameNumberColumn() error {
	found, err := d.columnExists("game", "game_number")
	if err != nil || found {
		return err
	}
	_, err = d.exec(`ALTER TABLE game ADD COLUMN game_number INTEGER`)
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
	_, err := d.exec(`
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

// UpsertMatchForAccount writes a match owned by accountID.
func (d *DB) UpsertMatchForAccount(accountID string, m MatchRecord) error {
	if accountID == "" {
		return fmt.Errorf("account id is required")
	}
	if m.ID == "" || m.Length <= 0 {
		return fmt.Errorf("invalid match")
	}
	var ended any
	if m.EndedAt != nil {
		ended = *m.EndedAt
	}
	_, err := d.exec(`
INSERT INTO "match" (id, account_id, created_at, ended_at, bot_name, bot_level, length, score_white, score_black, winner, status)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(id) DO UPDATE SET
  ended_at=excluded.ended_at, score_white=excluded.score_white, score_black=excluded.score_black,
  winner=excluded.winner, status=excluded.status
`, m.ID, accountID, m.CreatedAt, ended, m.BotName, m.BotLevel, m.Length, m.ScoreWhite, m.ScoreBlack, m.Winner, m.Status)
	return err
}

// LinkGameMatch sets nullable game.match_id and game.game_number.
func (d *DB) LinkGameMatch(gameID, matchID string, gameNumber int) error {
	if gameID == "" || matchID == "" {
		return fmt.Errorf("invalid match link")
	}
	_, err := d.exec(`UPDATE game SET match_id=?, game_number=? WHERE id=?`, matchID, gameNumber, gameID)
	return err
}

// GetMatch returns one match row, or an error if it is missing.
func (d *DB) GetMatch(id string) (*MatchRecord, error) {
	var m MatchRecord
	var ended sql.NullInt64
	err := d.queryRow(`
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
	return d.upsertGame(id, "", created, botName, h, events, status, winner, equity, result, source)
}

// UpsertGameForAccount persists a game owned by the authenticated account.
func (d *DB) UpsertGameForAccount(accountID, id string, created time.Time, botName string, h gamelog.Header, events []gamelog.Event, status string, winner uint8, equity float64, result, source string) error {
	if accountID == "" {
		return fmt.Errorf("account id is required")
	}
	return d.upsertGame(id, accountID, created, botName, h, events, status, winner, equity, result, source)
}

func (d *DB) upsertGame(id, accountID string, created time.Time, botName string, h gamelog.Header, events []gamelog.Event, status string, winner uint8, equity float64, result, source string) error {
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
	tx, err := d.begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	_, err = tx.Exec(`
INSERT INTO game (id, account_id, created_at, ended_at, status, bot_name, bot_level, first_side, winner, open_w, open_b, ply_count, equity, format, moves, result, source)
VALUES (?, NULLIF(?, ''), ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 1, ?, ?, ?)
ON CONFLICT(id) DO UPDATE SET
  ended_at=excluded.ended_at,
  status=excluded.status,
  winner=excluded.winner,
  ply_count=excluded.ply_count,
  equity=excluded.equity,
  moves=excluded.moves,
  result=excluded.result,
	  source=excluded.source
`, id, accountID, created.Unix(), ended, status, botName, int(h.BotLevel), int(h.First), int(winner),
		int(h.OpenW), int(h.OpenB), ply, equity, blob, result, source)
	if err != nil {
		return err
	}
	if status == "abandoned" {
		if _, err := tx.Exec(`DELETE FROM quiz_history WHERE game_id=?`, id); err != nil {
			return err
		}
	} else {
		var historyErr error
		if accountID != "" {
			historyErr = replaceQuizHistoryOwned(tx, accountID, id, quizindex.FromLog(&gamelog.Log{Header: h, Events: events}))
		} else {
			historyErr = replaceQuizHistory(tx, id, quizindex.FromLog(&gamelog.Log{Header: h, Events: events}))
		}
		if historyErr != nil {
			return historyErr
		}
	}
	return tx.Commit()
}

func (d *DB) GetGameForAccount(accountID, id string) (*GameDetail, error) {
	if accountID == "" {
		return nil, fmt.Errorf("account id is required")
	}
	var owned string
	if err := d.queryRow(`SELECT id FROM game WHERE id=? AND account_id=?`, id, accountID).Scan(&owned); err == sql.ErrNoRows {
		return nil, fmt.Errorf("game not found")
	} else if err != nil {
		return nil, err
	}
	return d.GetGame(id)
}

// AbandonPlaying marks other in-progress games abandoned (e.g. after starting a new one).
func (d *DB) AbandonPlaying(exceptID string) error {
	return d.abandonPlaying("", exceptID)
}

func (d *DB) AbandonPlayingForAccount(accountID, exceptID string) error {
	if accountID == "" {
		return fmt.Errorf("account id is required")
	}
	return d.abandonPlaying(accountID, exceptID)
}

func (d *DB) abandonPlaying(accountID, exceptID string) error {
	tx, err := d.begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	where := `status='playing' AND id!=?`
	args := []any{time.Now().Unix(), exceptID}
	if accountID != "" {
		where += ` AND account_id=?`
		args = append(args, accountID)
	}
	if _, err := tx.Exec(`
UPDATE game SET status='abandoned', ended_at=COALESCE(ended_at, ?)

WHERE `+where, args...); err != nil {
		return err
	}
	deleteQuiz := `DELETE FROM quiz_history WHERE game_id IN (SELECT id FROM game WHERE status='abandoned'`
	var deleteArgs []any
	if accountID != "" {
		deleteQuiz += ` AND account_id=?`
		deleteArgs = append(deleteArgs, accountID)
	}
	deleteQuiz += `)`
	if _, err := tx.Exec(deleteQuiz, deleteArgs...); err != nil {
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
	err := d.queryRow(`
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
