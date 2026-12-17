package db

import (
	"database/sql"
	"fmt"
	"time"
)

// PlayerRating is a row from the rating table (JSON-friendly).
type PlayerRating struct {
	ID         string  `json:"id"`
	Kind       string  `json:"kind"` // human | bot
	Name       string  `json:"name"`
	BotLevel   int     `json:"botLevel,omitempty"`
	Rating     float64 `json:"rating"`
	RD         float64 `json:"rd"`
	Volatility float64 `json:"volatility"`
	Games      int     `json:"games"`
	Wins       int     `json:"wins"`
	Losses     int     `json:"losses"`
	UpdatedAt  int64   `json:"updatedAt"`
	Elo        int     `json:"elo"`
}

// PairStat is head-to-head aggregate between two players.
type PairStat struct {
	PlayerA  string  `json:"playerA"`
	PlayerB  string  `json:"playerB"`
	NameA    string  `json:"nameA"`
	NameB    string  `json:"nameB"`
	Games    int     `json:"games"`
	AWins    int     `json:"aWins"`
	BWins    int     `json:"bWins"`
	AWinRate float64 `json:"aWinRate"`
	LastAt   int64   `json:"lastAt,omitempty"`
}

// MatchRow is a single logged rating game.
type MatchRow struct {
	ID          int64   `json:"id"`
	PlayedAt    int64   `json:"playedAt"`
	WhiteID     string  `json:"whiteId"`
	BlackID     string  `json:"blackId"`
	Winner      string  `json:"winner"`
	Source      string  `json:"source"`
	WhiteRating float64 `json:"whiteRating"`
	BlackRating float64 `json:"blackRating"`
	WhiteRD     float64 `json:"whiteRd"`
	BlackRD     float64 `json:"blackRd"`
}

// RatingSummary for API.
type RatingSummary struct {
	Players []PlayerRating `json:"players"`
	Pairs   []PairStat     `json:"pairs"`
}

// Known ladder bot metadata (kept here to avoid import cycles with rating).
var seedPlayers = []struct {
	ID       string
	Kind     string
	Name     string
	BotLevel int
	R, RD    float64
}{
	{"human", "human", "You", 0, 1500, 350},
	{"bot:random", "bot", "1. Random", 1, 700, 80},
	{"bot:basic", "bot", "2. 0-Ply Basic", 2, 950, 80},
	{"bot:aggressive", "bot", "3. 0-Ply Aggressive", 3, 1000, 80},
	{"bot:ply1-narrow", "bot", "4. 1-Ply Narrow", 4, 1200, 80},
	{"bot:ply1-full", "bot", "5. 1-Ply Full", 5, 1350, 80},
	{"bot:ply1-plus", "bot", "6. 1-Ply + Eval", 6, 1500, 80},
	{"bot:ply2-narrow", "bot", "7. 2-Ply Narrow", 7, 1650, 80},
	{"bot:ply2-full", "bot", "8. 2-Ply Standard", 8, 1800, 80},
	{"bot:ply2-wide", "bot", "9. 2-Ply Wide", 9, 1920, 80},
	{"bot:rollout", "bot", "10. 2-Ply + Rollout", 10, 2050, 80},
	{"bot:ply3-narrow", "bot", "11. 3-Ply Narrow", 11, 2150, 80},
	{"bot:ply3-full", "bot", "12. 3-Ply Standard", 12, 2250, 80},
	{"bot:ply4-narrow", "bot", "13. 4-Ply Narrow", 13, 2350, 80},
	{"bot:ply3-rollout", "bot", "14. 3-Ply + Rollout", 14, 2500, 80},
}

const defaultVol = 0.06

// BotPrior, when set, supplies Glicko priors for a new rating row.
// rating registers this on import so ensurePlayers can read
// ladder_calibrated.json without importing rating (cycle).
var BotPrior func(id string) (r, rd, vol float64, ok bool)

func (d *DB) migrateRatings() error {
	_, err := d.sql.Exec(`
CREATE TABLE IF NOT EXISTS rating (
  id          TEXT PRIMARY KEY,
  kind        TEXT NOT NULL,
  name        TEXT NOT NULL,
  bot_level   INTEGER NOT NULL DEFAULT 0,
  rating      REAL NOT NULL,
  rd          REAL NOT NULL,
  volatility  REAL NOT NULL,
  games       INTEGER NOT NULL DEFAULT 0,
  wins        INTEGER NOT NULL DEFAULT 0,
  losses      INTEGER NOT NULL DEFAULT 0,
  updated_at  INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS pair_stats (
  player_a    TEXT NOT NULL,
  player_b    TEXT NOT NULL,
  games       INTEGER NOT NULL DEFAULT 0,
  a_wins      INTEGER NOT NULL DEFAULT 0,
  b_wins      INTEGER NOT NULL DEFAULT 0,
  last_at     INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (player_a, player_b)
);
CREATE TABLE IF NOT EXISTS rating_match (
  id            INTEGER PRIMARY KEY AUTOINCREMENT,
  played_at     INTEGER NOT NULL,
  white_id      TEXT NOT NULL,
  black_id      TEXT NOT NULL,
  winner        TEXT NOT NULL,
  source        TEXT NOT NULL,
  white_rating  REAL NOT NULL,
  black_rating  REAL NOT NULL,
  white_rd      REAL NOT NULL,
  black_rd      REAL NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_rating_match_at ON rating_match(played_at DESC);
CREATE INDEX IF NOT EXISTS idx_rating_elo ON rating(rating DESC);
-- Human rating after each rated game. Unique per session and match-game
-- number so a match can keep more than one row. Existing rows are left
-- alone; no backfill of missing games.
CREATE TABLE IF NOT EXISTS rating_history (
  id          INTEGER PRIMARY KEY AUTOINCREMENT,
  game_id     TEXT NOT NULL,
  game_number INTEGER NOT NULL DEFAULT 1,
  played_at   INTEGER NOT NULL,
  bot         TEXT NOT NULL,
  result      TEXT NOT NULL,
  rating      REAL NOT NULL,
  rd          REAL NOT NULL,
  UNIQUE (game_id, game_number)
);
CREATE INDEX IF NOT EXISTS idx_rating_history_played ON rating_history(played_at, id);
`)
	if err != nil {
		return err
	}
	if err := d.migrateRatingHistoryMatchKey(); err != nil {
		return err
	}
	return d.ensurePlayers()
}

// migrateRatingHistoryMatchKey rebuilds rating_history created with a unique
// game_id so match games that reuse the session id can store more than one row.
func (d *DB) migrateRatingHistoryMatchKey() error {
	found, err := d.columnExists("rating_history", "game_number")
	if err != nil {
		return err
	}
	if found {
		return nil
	}
	tx, err := d.sql.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.Exec(`
CREATE TABLE rating_history_v2 (
  id          INTEGER PRIMARY KEY AUTOINCREMENT,
  game_id     TEXT NOT NULL,
  game_number INTEGER NOT NULL DEFAULT 1,
  played_at   INTEGER NOT NULL,
  bot         TEXT NOT NULL,
  result      TEXT NOT NULL,
  rating      REAL NOT NULL,
  rd          REAL NOT NULL,
  UNIQUE (game_id, game_number)
);
INSERT INTO rating_history_v2 (id, game_id, game_number, played_at, bot, result, rating, rd)
SELECT id, game_id, 1, played_at, bot, result, rating, rd FROM rating_history;
DROP TABLE rating_history;
ALTER TABLE rating_history_v2 RENAME TO rating_history;
CREATE INDEX IF NOT EXISTS idx_rating_history_played ON rating_history(played_at, id);
`)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (d *DB) ensurePlayers() error {
	now := time.Now().Unix()
	for _, p := range seedPlayers {
		r, rd, vol := p.R, p.RD, defaultVol
		if BotPrior != nil {
			if pr, prd, pv, ok := BotPrior(p.ID); ok {
				r, rd, vol = pr, prd, pv
			}
		}
		if err := d.insertPlayerIfMissing(p.ID, p.Kind, p.Name, p.BotLevel, r, rd, vol, now); err != nil {
			return err
		}
	}
	return nil
}

func (d *DB) insertPlayerIfMissing(id, kind, name string, level int, r, rd, vol float64, now int64) error {
	_, err := d.sql.Exec(`
INSERT OR IGNORE INTO rating (id, kind, name, bot_level, rating, rd, volatility, games, wins, losses, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, 0, 0, 0, ?)
`, id, kind, name, level, r, rd, vol, now)
	if err != nil {
		return err
	}
	// Labels and levels are application metadata, not calibration results.
	_, err = d.sql.Exec(`UPDATE rating SET kind=?, name=?, bot_level=? WHERE id=?`, kind, name, level, id)
	return err
}

// ResetRatings reseeds all known players to priors.
func (d *DB) ResetRatings(wipePairs bool) error {
	now := time.Now().Unix()
	for _, p := range seedPlayers {
		_, err := d.sql.Exec(`
INSERT INTO rating (id, kind, name, bot_level, rating, rd, volatility, games, wins, losses, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, 0, 0, 0, ?)
ON CONFLICT(id) DO UPDATE SET
  rating=excluded.rating, rd=excluded.rd, volatility=excluded.volatility,
  games=0, wins=0, losses=0, name=excluded.name, updated_at=excluded.updated_at
`, p.ID, p.Kind, p.Name, p.BotLevel, p.R, p.RD, defaultVol, now)
		if err != nil {
			return err
		}
	}
	if wipePairs {
		if _, err := d.sql.Exec(`DELETE FROM pair_stats`); err != nil {
			return err
		}
		if _, err := d.sql.Exec(`DELETE FROM rating_match WHERE source='calib'`); err != nil {
			return err
		}
	}
	return nil
}

// ResetBotCalibration reseeds bot ratings (not human) and wipes pair_stats +
// calib match log. Use for `calibrate -reset` so H2H tables match this run only.
func (d *DB) ResetBotCalibration() error {
	now := time.Now().Unix()
	for _, p := range seedPlayers {
		if p.Kind != "bot" {
			continue
		}
		_, err := d.sql.Exec(`
INSERT INTO rating (id, kind, name, bot_level, rating, rd, volatility, games, wins, losses, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, 0, 0, 0, ?)
ON CONFLICT(id) DO UPDATE SET
  rating=excluded.rating, rd=excluded.rd, volatility=excluded.volatility,
  games=0, wins=0, losses=0, name=excluded.name, updated_at=excluded.updated_at
`, p.ID, p.Kind, p.Name, p.BotLevel, p.R, p.RD, defaultVol, now)
		if err != nil {
			return err
		}
	}
	if _, err := d.sql.Exec(`DELETE FROM pair_stats`); err != nil {
		return err
	}
	if _, err := d.sql.Exec(`DELETE FROM rating_match WHERE source='calib'`); err != nil {
		return err
	}
	return nil
}

func (d *DB) GetRating(id string) (*PlayerRating, error) {
	_ = d.ensurePlayers()
	var p PlayerRating
	err := d.sql.QueryRow(`
SELECT id, kind, name, bot_level, rating, rd, volatility, games, wins, losses, updated_at
FROM rating WHERE id=?`, id).Scan(
		&p.ID, &p.Kind, &p.Name, &p.BotLevel, &p.Rating, &p.RD, &p.Volatility,
		&p.Games, &p.Wins, &p.Losses, &p.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("player not found: %s", id)
	}
	if err != nil {
		return nil, err
	}
	p.Elo = int(p.Rating + 0.5)
	return &p, nil
}

func (d *DB) ListRatings() ([]PlayerRating, error) {
	_ = d.ensurePlayers()
	rows, err := d.sql.Query(`
SELECT id, kind, name, bot_level, rating, rd, volatility, games, wins, losses, updated_at
FROM rating ORDER BY rating DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PlayerRating
	for rows.Next() {
		var p PlayerRating
		if err := rows.Scan(&p.ID, &p.Kind, &p.Name, &p.BotLevel, &p.Rating, &p.RD, &p.Volatility,
			&p.Games, &p.Wins, &p.Losses, &p.UpdatedAt); err != nil {
			return nil, err
		}
		p.Elo = int(p.Rating + 0.5)
		out = append(out, p)
	}
	return out, rows.Err()
}

// WriteMatch applies pre-computed Glicko values for both players + pair_stats.
// Caller computes new ratings. winnerSide is "white" or "black".
func (d *DB) WriteMatch(
	whiteID, blackID, winnerSide, source string,
	wR, wRD, wVol, bR, bRD, bVol float64,
	wBeforeR, wBeforeRD, bBeforeR, bBeforeRD float64,
	logMatch bool,
) error {
	if winnerSide != "white" && winnerSide != "black" {
		return fmt.Errorf("bad winner %q", winnerSide)
	}
	now := time.Now().Unix()
	tx, err := d.sql.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	wScore, bScore := 0.0, 1.0
	if winnerSide == "white" {
		wScore, bScore = 1, 0
	}
	if err := updatePlayerTx(tx, whiteID, wR, wRD, wVol, wScore, now); err != nil {
		return err
	}
	if err := updatePlayerTx(tx, blackID, bR, bRD, bVol, bScore, now); err != nil {
		return err
	}

	lo, hi := whiteID, blackID
	if lo > hi {
		lo, hi = hi, lo
	}
	aWins, bWins := 0, 0
	if winnerSide == "white" {
		if whiteID == lo {
			aWins = 1
		} else {
			bWins = 1
		}
	} else {
		if blackID == lo {
			aWins = 1
		} else {
			bWins = 1
		}
	}
	_, err = tx.Exec(`
INSERT INTO pair_stats (player_a, player_b, games, a_wins, b_wins, last_at)
VALUES (?, ?, 1, ?, ?, ?)
ON CONFLICT(player_a, player_b) DO UPDATE SET
  games = games + 1,
  a_wins = a_wins + excluded.a_wins,
  b_wins = b_wins + excluded.b_wins,
  last_at = excluded.last_at
`, lo, hi, aWins, bWins, now)
	if err != nil {
		return err
	}

	if logMatch {
		_, err = tx.Exec(`
INSERT INTO rating_match (played_at, white_id, black_id, winner, source, white_rating, black_rating, white_rd, black_rd)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
`, now, whiteID, blackID, winnerSide, source, wBeforeR, bBeforeR, wBeforeRD, bBeforeRD)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

func updatePlayerTx(tx *sql.Tx, id string, r, rd, vol, score float64, now int64) error {
	win, loss := 0, 0
	if score >= 1 {
		win = 1
	} else if score <= 0 {
		loss = 1
	}
	_, err := tx.Exec(`
UPDATE rating SET rating=?, rd=?, volatility=?,
  games=games+1, wins=wins+?, losses=losses+?, updated_at=?
WHERE id=?`, r, rd, vol, win, loss, now, id)
	return err
}

func (d *DB) SetRating(id string, r, rd, vol float64, resetStats bool) error {
	_ = d.ensurePlayers()
	now := time.Now().Unix()
	if resetStats {
		_, err := d.sql.Exec(`
UPDATE rating SET rating=?, rd=?, volatility=?, games=0, wins=0, losses=0, updated_at=? WHERE id=?`,
			r, rd, vol, now, id)
		return err
	}
	return d.SetRatingAt(id, r, rd, vol, now)
}

// SetRatingAt writes Glicko values and updated_at. Games, wins, and losses stay.
func (d *DB) SetRatingAt(id string, r, rd, vol float64, updatedAt int64) error {
	_ = d.ensurePlayers()
	_, err := d.sql.Exec(`
UPDATE rating SET rating=?, rd=?, volatility=?, updated_at=? WHERE id=?`,
		r, rd, vol, updatedAt, id)
	return err
}

// SetRatingUpdatedAt backdates or stamps updated_at without changing Glicko values.
func (d *DB) SetRatingUpdatedAt(id string, updatedAt int64) error {
	_, err := d.sql.Exec(`UPDATE rating SET updated_at=? WHERE id=?`, updatedAt, id)
	return err
}

func (d *DB) ListPairStats(botsOnly bool) ([]PairStat, error) {
	rows, err := d.sql.Query(`
SELECT player_a, player_b, games, a_wins, b_wins, last_at
FROM pair_stats WHERE games > 0 ORDER BY games DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	nameOf := map[string]string{}
	for _, p := range seedPlayers {
		nameOf[p.ID] = p.Name
	}
	var out []PairStat
	for rows.Next() {
		var p PairStat
		if err := rows.Scan(&p.PlayerA, &p.PlayerB, &p.Games, &p.AWins, &p.BWins, &p.LastAt); err != nil {
			return nil, err
		}
		if botsOnly && (p.PlayerA == "human" || p.PlayerB == "human") {
			continue
		}
		p.NameA = nameOf[p.PlayerA]
		if p.NameA == "" {
			p.NameA = p.PlayerA
		}
		p.NameB = nameOf[p.PlayerB]
		if p.NameB == "" {
			p.NameB = p.PlayerB
		}
		if p.Games > 0 {
			p.AWinRate = float64(p.AWins) / float64(p.Games)
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// RatingSnapshot is an absolute player rating write (for bulk calib flush).
type RatingSnapshot struct {
	ID                  string
	R, RD, Vol          float64
	Games, Wins, Losses int
}

// PairDelta is an additive head-to-head increment.
type PairDelta struct {
	PlayerA, PlayerB    string
	Games, AWins, BWins int
}

// FlushRatings writes absolute player ratings + additive pair stats in one transaction.
func (d *DB) FlushRatings(players []RatingSnapshot, pairs []PairDelta) error {
	if len(players) == 0 && len(pairs) == 0 {
		return nil
	}
	now := time.Now().Unix()
	tx, err := d.sql.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	for _, p := range players {
		_, err := tx.Exec(`
UPDATE rating SET rating=?, rd=?, volatility=?, games=?, wins=?, losses=?, updated_at=?
WHERE id=?`, p.R, p.RD, p.Vol, p.Games, p.Wins, p.Losses, now, p.ID)
		if err != nil {
			return err
		}
	}
	for _, p := range pairs {
		if p.Games <= 0 {
			continue
		}
		_, err := tx.Exec(`
INSERT INTO pair_stats (player_a, player_b, games, a_wins, b_wins, last_at)
VALUES (?, ?, ?, ?, ?, ?)
ON CONFLICT(player_a, player_b) DO UPDATE SET
  games = games + excluded.games,
  a_wins = a_wins + excluded.a_wins,
  b_wins = b_wins + excluded.b_wins,
  last_at = excluded.last_at
`, p.PlayerA, p.PlayerB, p.Games, p.AWins, p.BWins, now)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

// RatingHistory is the human rating and RD after one finished rated game.
type RatingHistory struct {
	GameID     string  `json:"gameId"`
	GameNumber int     `json:"gameNumber"`
	PlayedAt   int64   `json:"playedAt"`
	Bot        string  `json:"bot"`
	Result     string  `json:"result"` // win | loss | resigned
	Rating     float64 `json:"rating"`
	RD         float64 `json:"rd"`
}

// AppendRatingHistory stores the human rating after a rated game.
// playedAt defaults to now. GameNumber 0 is stored as 1. Rows are unique on
// (game_id, game_number) so a match can keep one row per game.
func (d *DB) AppendRatingHistory(h RatingHistory) error {
	played := h.PlayedAt
	if played == 0 {
		played = time.Now().Unix()
	}
	n := h.GameNumber
	if n <= 0 {
		n = 1
	}
	_, err := d.sql.Exec(`
INSERT INTO rating_history (game_id, game_number, played_at, bot, result, rating, rd)
VALUES (?, ?, ?, ?, ?, ?, ?)`,
		h.GameID, n, played, h.Bot, h.Result, h.Rating, h.RD)
	return err
}

// ListHumanRatingHistory returns the most recent limit rows, oldest first.
// limit uses the same default and cap as the game history list.
func (d *DB) ListHumanRatingHistory(limit int) ([]RatingHistory, error) {
	if limit <= 0 || limit > HistoryMaxLimit {
		limit = HistoryDefaultLimit
	}
	rows, err := d.sql.Query(`
SELECT game_id, game_number, played_at, bot, result, rating, rd FROM (
  SELECT * FROM rating_history ORDER BY played_at DESC, id DESC LIMIT ?
) ORDER BY played_at ASC, id ASC`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []RatingHistory
	for rows.Next() {
		var h RatingHistory
		if err := rows.Scan(&h.GameID, &h.GameNumber, &h.PlayedAt, &h.Bot, &h.Result, &h.Rating, &h.RD); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

func (d *DB) ListRecentMatches(limit int) ([]MatchRow, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := d.sql.Query(`
SELECT id, played_at, white_id, black_id, winner, source, white_rating, black_rating, white_rd, black_rd
FROM rating_match ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []MatchRow
	for rows.Next() {
		var m MatchRow
		if err := rows.Scan(&m.ID, &m.PlayedAt, &m.WhiteID, &m.BlackID, &m.Winner, &m.Source,
			&m.WhiteRating, &m.BlackRating, &m.WhiteRD, &m.BlackRD); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}
