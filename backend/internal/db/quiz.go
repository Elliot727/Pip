package db

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/Elliot727/pip-backend/internal/bg"
)

// QuizAttempt is one graded answer and the rating it produced.
type QuizAttempt struct {
	ID           int64   `json:"id"`
	PlayerID     string  `json:"playerId"`
	PlayedAt     int64   `json:"playedAt"`
	XGID         string  `json:"xgid"`
	Dice         string  `json:"dice"`
	Move         string  `json:"move"`
	EquityLoss   float64 `json:"equityLoss"`
	RatingBefore float64 `json:"ratingBefore"`
	RatingAfter  float64 `json:"ratingAfter"`
}

// QuizAnswer is one graded answer to record.
type QuizAnswer struct {
	PlayerID   string
	XGID       string
	Dice       string
	Move       string
	Loss       float64
	Difficulty float64
	Choices    int
}

// QuizFamilies are the theme-pack tags on a researched ranked-bank row.
// Self-play seedquiz rows leave Family empty.
const (
	QuizFamilyHolding  = "holding"
	QuizFamilyBackgame = "backgame"
	QuizFamilyPrime    = "prime"
	QuizFamilyBlitz    = "blitz"
	QuizFamilyRace     = "race"
	QuizFamilyOpening  = "opening"
)

// QuizFamilyNames is the allowed set for quiz_position.family and ?family=.
var QuizFamilyNames = []string{
	QuizFamilyHolding,
	QuizFamilyBackgame,
	QuizFamilyPrime,
	QuizFamilyBlitz,
	QuizFamilyRace,
	QuizFamilyOpening,
}

// QuizPosition is a curated position used by ranked quiz mode.
type QuizPosition struct {
	ID     int64
	XGID   string
	Dice   [2]int
	Tier   string
	Family string
	Active bool
}

// QuizCubePosition is a curated pre-roll cube decision for the cube trainer.
// Prompt is double (no-double vs double) or take (take vs drop).
type QuizCubePosition struct {
	ID     int64
	XGID   string
	Prompt string
	Active bool
}

func (d *DB) migrateQuiz() error {
	if err := d.ensureQuizRatingColumn(); err != nil {
		return err
	}
	_, err := d.sql.Exec(`
CREATE TABLE IF NOT EXISTS quiz_attempt (
  id            INTEGER PRIMARY KEY AUTOINCREMENT,
  player_id     TEXT NOT NULL,
  played_at     INTEGER NOT NULL,
  xgid          TEXT NOT NULL,
  dice          TEXT NOT NULL,
  move          TEXT NOT NULL,
  equity_loss   REAL NOT NULL,
  rating_before REAL NOT NULL,
  rating_after  REAL NOT NULL
);
CREATE TABLE IF NOT EXISTS quiz_position (
  id         INTEGER PRIMARY KEY AUTOINCREMENT,
  xgid       TEXT NOT NULL,
  die_one    INTEGER NOT NULL CHECK (die_one BETWEEN 1 AND 6),
  die_two    INTEGER NOT NULL CHECK (die_two BETWEEN 1 AND 6),
  tier       TEXT NOT NULL DEFAULT 'core' CHECK (tier IN ('core', 'advanced')),
  turn       INTEGER NOT NULL CHECK (turn IN (1, -1)),
  source     TEXT NOT NULL DEFAULT 'seedquiz',
  family     TEXT NOT NULL DEFAULT '',
  active     INTEGER NOT NULL DEFAULT 1,
  created_at INTEGER NOT NULL DEFAULT (unixepoch()),
  UNIQUE (xgid, die_one, die_two)
);
CREATE INDEX IF NOT EXISTS idx_quiz_position_active ON quiz_position(active);
CREATE TABLE IF NOT EXISTS quiz_cube_position (
  id         INTEGER PRIMARY KEY AUTOINCREMENT,
  xgid       TEXT NOT NULL,
  prompt     TEXT NOT NULL CHECK (prompt IN ('double', 'take')),
  turn       INTEGER NOT NULL CHECK (turn IN (1, -1)),
  active     INTEGER NOT NULL DEFAULT 1,
  created_at INTEGER NOT NULL DEFAULT (unixepoch()),
  UNIQUE (xgid, prompt)
);
CREATE INDEX IF NOT EXISTS idx_quiz_cube_position_active ON quiz_cube_position(active);
`)
	if err != nil {
		return err
	}
	if err := d.ensureQuizPositionTierColumn(); err != nil {
		return err
	}
	if err := d.ensureQuizPositionTurnColumn(); err != nil {
		return err
	}
	if err := d.ensureQuizPositionSourceColumn(); err != nil {
		return err
	}
	if err := d.ensureQuizPositionFamilyColumn(); err != nil {
		return err
	}
	if _, err := d.sql.Exec(`CREATE INDEX IF NOT EXISTS idx_quiz_position_family ON quiz_position(active, turn, family, tier)`); err != nil {
		return err
	}
	if err := d.ensureQuizCubePositionTable(); err != nil {
		return err
	}
	return d.migrateQuizHistory()
}

// ensureQuizCubePositionTable adds the cube trainer bank on databases that
// already had the checker quiz tables.
func (d *DB) ensureQuizCubePositionTable() error {
	_, err := d.sql.Exec(`
CREATE TABLE IF NOT EXISTS quiz_cube_position (
  id         INTEGER PRIMARY KEY AUTOINCREMENT,
  xgid       TEXT NOT NULL,
  prompt     TEXT NOT NULL CHECK (prompt IN ('double', 'take')),
  turn       INTEGER NOT NULL CHECK (turn IN (1, -1)),
  active     INTEGER NOT NULL DEFAULT 1,
  created_at INTEGER NOT NULL DEFAULT (unixepoch()),
  UNIQUE (xgid, prompt)
);
CREATE INDEX IF NOT EXISTS idx_quiz_cube_position_active ON quiz_cube_position(active);
`)
	return err
}

func (d *DB) ensureQuizPositionTierColumn() error {
	found, err := d.columnExists("quiz_position", "tier")
	if err != nil {
		return err
	}
	if found {
		return nil
	}
	_, err = d.sql.Exec(`ALTER TABLE quiz_position ADD COLUMN tier TEXT NOT NULL DEFAULT 'core'`)
	return err
}

// ensureQuizPositionTurnColumn adds quiz_position.turn on databases that
// predate it, then fills the column from XGID field 4. turn is 1 when White
// is to move and -1 when Black is. It is not the cube owner. Safe to rerun.
func (d *DB) ensureQuizPositionTurnColumn() error {
	found, err := d.columnExists("quiz_position", "turn")
	if err != nil {
		return err
	}
	if !found {
		if _, err := d.sql.Exec(`ALTER TABLE quiz_position ADD COLUMN turn INTEGER NOT NULL DEFAULT 0`); err != nil {
			return err
		}
	}
	return d.backfillQuizPositionTurn()
}

// QuizSourceSeed is the source written by cmd/seedquiz. Imported JSONL rows
// use whatever source the file names so seedquiz rows can be deactivated later.
const QuizSourceSeed = "seedquiz"

func (d *DB) ensureQuizPositionSourceColumn() error {
	found, err := d.columnExists("quiz_position", "source")
	if err != nil {
		return err
	}
	if found {
		return nil
	}
	_, err = d.sql.Exec(`ALTER TABLE quiz_position ADD COLUMN source TEXT NOT NULL DEFAULT 'seedquiz'`)
	return err
}

func (d *DB) ensureQuizPositionFamilyColumn() error {
	found, err := d.columnExists("quiz_position", "family")
	if err != nil {
		return err
	}
	if found {
		return nil
	}
	_, err = d.sql.Exec(`ALTER TABLE quiz_position ADD COLUMN family TEXT NOT NULL DEFAULT ''`)
	return err
}

func (d *DB) backfillQuizPositionTurn() error {
	rows, err := d.sql.Query(`SELECT id, xgid FROM quiz_position WHERE turn IS NULL OR turn NOT IN (1, -1)`)
	if err != nil {
		return err
	}
	defer rows.Close()
	type pendingTurn struct {
		id   int64
		xgid string
	}
	var pending []pendingTurn
	for rows.Next() {
		var item pendingTurn
		if err := rows.Scan(&item.id, &item.xgid); err != nil {
			return err
		}
		pending = append(pending, item)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}
	for _, item := range pending {
		turn, err := quizTurnFromXGID(item.xgid)
		if err != nil {
			return fmt.Errorf("quiz position %d: %w", item.id, err)
		}
		if _, err := d.sql.Exec(`UPDATE quiz_position SET turn=? WHERE id=?`, turn, item.id); err != nil {
			return err
		}
	}
	return nil
}

// quizTurnFromXGID reads XGID field 4. 1 is White to move, -1 is Black.
func quizTurnFromXGID(xgid string) (int, error) {
	board, err := bg.DecodeXGID(xgid)
	if err != nil {
		return 0, err
	}
	switch board.Turn {
	case bg.White:
		return 1, nil
	case bg.Black:
		return -1, nil
	default:
		return 0, fmt.Errorf("invalid quiz turn")
	}
}

// AddQuizPosition inserts one curated ranked-quiz position. Duplicate positions
// are ignored so a later population job can safely be rerun.
func (d *DB) AddQuizPosition(xgid string, dice [2]int) error {
	return d.AddCuratedQuizPosition(xgid, dice, "core")
}

// AddCuratedQuizPosition inserts one curated ranked-quiz position with a
// difficulty tier. Duplicate positions are ignored.
func (d *DB) AddCuratedQuizPosition(xgid string, dice [2]int, tier string) error {
	_, err := d.insertQuizPosition(xgid, dice, tier, "", QuizSourceSeed)
	return err
}

// ImportQuizPosition inserts one researched ranked-quiz position. source is
// required so seedquiz rows can be deactivated later without touching
// imported ones. A duplicate xgid+dice with a theme family updates family
// and tier so import can tag a seedquiz row. A duplicate with an empty
// family is skipped.
func (d *DB) ImportQuizPosition(xgid string, dice [2]int, tier, family, source string) (inserted bool, err error) {
	source = strings.TrimSpace(source)
	if source == "" {
		return false, fmt.Errorf("invalid quiz source")
	}
	n, err := d.insertQuizPosition(xgid, dice, tier, strings.TrimSpace(family), source)
	return n > 0, err
}

func (d *DB) insertQuizPosition(xgid string, dice [2]int, tier, family, source string) (int64, error) {
	return insertQuizPositionOn(d.sql, xgid, dice, tier, family, source)
}

// SetQuizPositionFamily tags a curated row with a position pack.
func (d *DB) SetQuizPositionFamily(xgid string, dice [2]int, family string) error {
	if err := ValidateQuizFamily(family, true); err != nil {
		return err
	}
	_, err := d.sql.Exec(
		`UPDATE quiz_position SET family=? WHERE xgid=? AND die_one=? AND die_two=?`,
		family, xgid, dice[0], dice[1],
	)
	return err
}

// ValidateQuizFamily reports whether family is a theme pack.
// omitOK is true when an empty value means "any" or untagged.
func ValidateQuizFamily(family string, omitOK bool) error {
	if family == "" {
		if omitOK {
			return nil
		}
		return fmt.Errorf("invalid quiz family %q: want holding, backgame, prime, blitz, race, or opening", family)
	}
	for _, name := range QuizFamilyNames {
		if family == name {
			return nil
		}
	}
	return fmt.Errorf("invalid quiz family %q: want holding, backgame, prime, blitz, race, or opening", family)
}

const quizPositionCols = `id, xgid, die_one, die_two, tier, family, active`

// RandomQuizPosition returns one active curated position, or nil when the
// ranked quiz bank has not been populated yet. An empty tier draws from the
// whole bank. "core" and "advanced" keep only that difficulty. An empty
// family draws any pack, including untagged seedquiz rows.
func (d *DB) RandomQuizPosition(tier, family string) (*QuizPosition, error) {
	if err := ValidateQuizFamily(family, true); err != nil {
		return nil, err
	}
	q := `SELECT ` + quizPositionCols + `
FROM quiz_position WHERE active=1 AND turn=1`
	args := make([]any, 0, 2)
	if tier != "" {
		q += ` AND tier=?`
		args = append(args, tier)
	}
	if family != "" {
		q += ` AND family=?`
		args = append(args, family)
	}
	q += ` ORDER BY RANDOM() LIMIT 1`
	return d.scanQuizPosition(d.sql.QueryRow(q, args...))
}

// QuizPositionByID returns one curated position, including an inactive row.
// A missing id returns nil.
func (d *DB) QuizPositionByID(id int64) (*QuizPosition, error) {
	if id <= 0 {
		return nil, nil
	}
	return d.scanQuizPosition(d.sql.QueryRow(`
SELECT `+quizPositionCols+`
FROM quiz_position WHERE id=?`, id))
}

// ActiveQuizPosition returns the active bank row for this xgid and dice, or
// nil when the answer is not from the ranked bank.
func (d *DB) ActiveQuizPosition(xgid string, dice [2]int) (*QuizPosition, error) {
	return d.scanQuizPosition(d.sql.QueryRow(`
SELECT `+quizPositionCols+`
FROM quiz_position
WHERE active=1 AND xgid=? AND die_one=? AND die_two=?`, xgid, dice[0], dice[1]))
}

const (
	CubePromptDouble = "double"
	CubePromptTake   = "take"
)

// AddQuizCubePosition inserts one curated cube-trainer position. Duplicate
// (xgid, prompt) rows are ignored so a later population job can be rerun.
func (d *DB) AddQuizCubePosition(xgid, prompt string) error {
	prompt, err := normalizeCubePrompt(prompt)
	if err != nil {
		return err
	}
	board, err := bg.ParseXGID(xgid)
	if err != nil {
		return fmt.Errorf("invalid quiz cube position")
	}
	if board.Dice[0] != 0 || board.Dice[1] != 0 || len(board.Remaining) != 0 {
		return fmt.Errorf("cube quiz is pre-roll only")
	}
	turn, err := quizTurnFromXGID(xgid)
	if err != nil {
		return fmt.Errorf("invalid quiz cube position")
	}
	_, err = d.sql.Exec(`
INSERT INTO quiz_cube_position (xgid, prompt, turn) VALUES (?, ?, ?)
ON CONFLICT(xgid, prompt) DO NOTHING`, xgid, prompt, turn)
	return err
}

func normalizeCubePrompt(prompt string) (string, error) {
	switch prompt {
	case CubePromptDouble, CubePromptTake:
		return prompt, nil
	default:
		return "", fmt.Errorf("invalid cube prompt %q: want double or take", prompt)
	}
}

// RandomQuizCubePosition returns one active cube-trainer row, or nil when the
// bank has not been populated yet.
func (d *DB) RandomQuizCubePosition() (*QuizCubePosition, error) {
	return d.scanQuizCubePosition(d.sql.QueryRow(`
SELECT id, xgid, prompt, active
FROM quiz_cube_position WHERE active=1 ORDER BY RANDOM() LIMIT 1`))
}

// QuizCubePositionByID returns one cube-trainer row, including an inactive row.
// A missing id returns nil.
func (d *DB) QuizCubePositionByID(id int64) (*QuizCubePosition, error) {
	if id <= 0 {
		return nil, nil
	}
	return d.scanQuizCubePosition(d.sql.QueryRow(`
SELECT id, xgid, prompt, active
FROM quiz_cube_position WHERE id=?`, id))
}

// ActiveQuizCubePosition returns the active cube-trainer row for this xgid and
// prompt, or nil when the answer is not from the cube bank.
func (d *DB) ActiveQuizCubePosition(xgid, prompt string) (*QuizCubePosition, error) {
	prompt, err := normalizeCubePrompt(prompt)
	if err != nil {
		return nil, err
	}
	return d.scanQuizCubePosition(d.sql.QueryRow(`
SELECT id, xgid, prompt, active
FROM quiz_cube_position
WHERE active=1 AND xgid=? AND prompt=?`, xgid, prompt))
}

func (d *DB) scanQuizCubePosition(row *sql.Row) (*QuizCubePosition, error) {
	var p QuizCubePosition
	var active int
	err := row.Scan(&p.ID, &p.XGID, &p.Prompt, &active)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	p.Active = active != 0
	return &p, nil
}

func (d *DB) scanQuizPosition(row *sql.Row) (*QuizPosition, error) {
	var p QuizPosition
	var active int
	err := row.Scan(&p.ID, &p.XGID, &p.Dice[0], &p.Dice[1], &p.Tier, &p.Family, &active)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	p.Active = active != 0
	return &p, nil
}

// DeleteNonWhiteQuizPositions removes positions where Black is to move.
// Ranked quiz always presents the human as White. A White-to-move position
// whose cube owner is Black is kept.
func (d *DB) DeleteNonWhiteQuizPositions() error {
	_, err := d.sql.Exec(`DELETE FROM quiz_position WHERE turn <> 1`)
	return err
}

// ensureQuizRatingColumn adds rating.quiz_rating on databases that predate it.
// Existing rows keep their other columns and receive the default 1500.
func (d *DB) ensureQuizRatingColumn() error {
	found, err := d.columnExists("rating", "quiz_rating")
	if err != nil || found {
		return err
	}
	_, err = d.sql.Exec(`ALTER TABLE rating ADD COLUMN quiz_rating REAL NOT NULL DEFAULT 1500`)
	return err
}

func (d *DB) columnExists(table, column string) (bool, error) {
	rows, err := d.sql.Query(`PRAGMA table_info(` + table + `)`)
	if err != nil {
		return false, err
	}
	defer rows.Close()
	for rows.Next() {
		var cid, notnull, pk int
		var name, typ string
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &typ, &notnull, &dflt, &pk); err != nil {
			return false, err
		}
		if name == column {
			return true, nil
		}
	}
	return false, rows.Err()
}

// RollbackQuiz is the down migration. It drops the cube trainer bank, the
// attempt log, a quiz_rating table from an earlier draft of this change, and
// the quiz_rating column. It is safe to run more than once. It resets
// PRAGMA user_version so the next Open reapplies the baseline.
func (d *DB) RollbackQuiz() error {
	if _, err := d.sql.Exec(`DROP TABLE IF EXISTS quiz_cube_position`); err != nil {
		return err
	}
	if _, err := d.sql.Exec(`DROP TABLE IF EXISTS quiz_attempt`); err != nil {
		return err
	}
	if _, err := d.sql.Exec(`DROP TABLE IF EXISTS quiz_rating`); err != nil {
		return err
	}
	found, err := d.columnExists("rating", "quiz_rating")
	if err != nil {
		return err
	}
	if found {
		if _, err = d.sql.Exec(`ALTER TABLE rating DROP COLUMN quiz_rating`); err != nil {
			return err
		}
	}
	return d.setUserVersion(0)
}

// QuizRating returns the player's quiz rating.
func (d *DB) QuizRating(playerID string) (float64, error) {
	var rating float64
	err := d.sql.QueryRow(`SELECT quiz_rating FROM rating WHERE id=?`, playerID).Scan(&rating)
	if err == sql.ErrNoRows {
		return 0, fmt.Errorf("player not found: %s", playerID)
	}
	if err != nil {
		return 0, err
	}
	return rating, nil
}

// quizAttemptExists is true when this player already has a row for xgid+dice
// (any move). Used to stop rating the same position twice.
func quizAttemptExists(tx *sql.Tx, playerID, xgid, dice string) (bool, error) {
	var n int
	err := tx.QueryRow(`
SELECT COUNT(*) FROM quiz_attempt WHERE player_id=? AND xgid=? AND dice=?
`, playerID, xgid, dice).Scan(&n)
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// RecordQuizAnswer updates the quiz rating and inserts one attempt row in the
// same transaction. apply computes the new rating from the rating read inside
// the transaction. A failure leaves both unchanged.
//
// A second answer with the same player_id, xgid, and dice (any move) does not
// change the rating, does not insert another attempt, and returns rated=false
// with change 0.
func (d *DB) RecordQuizAnswer(a QuizAnswer, apply func(before float64) (float64, float64, error)) (before, after, change float64, rated bool, err error) {
	if a.PlayerID == "" || a.XGID == "" || a.Dice == "" || a.Move == "" || apply == nil {
		return 0, 0, 0, false, fmt.Errorf("invalid quiz attempt")
	}
	tx, err := d.sql.Begin()
	if err != nil {
		return 0, 0, 0, false, err
	}
	defer func() { _ = tx.Rollback() }()

	err = tx.QueryRow(`SELECT quiz_rating FROM rating WHERE id=?`, a.PlayerID).Scan(&before)
	if err == sql.ErrNoRows {
		return 0, 0, 0, false, fmt.Errorf("player not found: %s", a.PlayerID)
	}
	if err != nil {
		return 0, 0, 0, false, err
	}
	dup, err := quizAttemptExists(tx, a.PlayerID, a.XGID, a.Dice)
	if err != nil {
		return 0, 0, 0, false, err
	}
	if dup {
		return before, before, 0, false, nil
	}
	after, change, err = apply(before)
	if err != nil {
		return 0, 0, 0, false, err
	}
	res, err := tx.Exec(`UPDATE rating SET quiz_rating=? WHERE id=?`, after, a.PlayerID)
	if err != nil {
		return 0, 0, 0, false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, 0, 0, false, err
	}
	if n != 1 {
		return 0, 0, 0, false, fmt.Errorf("quiz rating was not updated")
	}
	res, err = tx.Exec(`
INSERT INTO quiz_attempt (player_id, played_at, xgid, dice, move, equity_loss, rating_before, rating_after)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)
`, a.PlayerID, time.Now().Unix(), a.XGID, a.Dice, a.Move, a.Loss, before, after)
	if err != nil {
		return 0, 0, 0, false, err
	}
	n, err = res.RowsAffected()
	if err != nil {
		return 0, 0, 0, false, err
	}
	if n != 1 {
		return 0, 0, 0, false, fmt.Errorf("quiz attempt was not logged")
	}
	if err = tx.Commit(); err != nil {
		return 0, 0, 0, false, err
	}
	return before, after, change, true, nil
}

// ListQuizAttempts returns a player's attempts, oldest first.
func (d *DB) ListQuizAttempts(playerID string) ([]QuizAttempt, error) {
	rows, err := d.sql.Query(`
SELECT id, player_id, played_at, xgid, dice, move, equity_loss, rating_before, rating_after
FROM quiz_attempt WHERE player_id=? ORDER BY id ASC`, playerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []QuizAttempt
	for rows.Next() {
		var a QuizAttempt
		if err := rows.Scan(&a.ID, &a.PlayerID, &a.PlayedAt, &a.XGID, &a.Dice, &a.Move, &a.EquityLoss, &a.RatingBefore, &a.RatingAfter); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// CountQuizAttempts is the number of attempt rows for this player.
func (d *DB) CountQuizAttempts(playerID string) (int, error) {
	var n int
	err := d.sql.QueryRow(`SELECT COUNT(*) FROM quiz_attempt WHERE player_id=?`, playerID).Scan(&n)
	return n, err
}

// ListQuizAttemptsLimit returns the latest limit attempts, oldest of those first.
func (d *DB) ListQuizAttemptsLimit(playerID string, limit int) ([]QuizAttempt, error) {
	if limit < 1 {
		return []QuizAttempt{}, nil
	}
	rows, err := d.sql.Query(`
SELECT id, player_id, played_at, xgid, dice, move, equity_loss, rating_before, rating_after
FROM quiz_attempt WHERE player_id=? ORDER BY id DESC LIMIT ?`, playerID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []QuizAttempt{}
	for rows.Next() {
		var a QuizAttempt
		if err := rows.Scan(&a.ID, &a.PlayerID, &a.PlayedAt, &a.XGID, &a.Dice, &a.Move, &a.EquityLoss, &a.RatingBefore, &a.RatingAfter); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out, nil
}

// QuizPositionFilter selects ranked-bank rows for ListQuizPositions.
// Empty Family, Tier, or Source means any. Inactive rows are omitted unless
// IncludeInactive is set.
type QuizPositionFilter struct {
	Family          string
	Tier            string
	Source          string
	IncludeInactive bool
}

// QuizPositionRow is one quiz_position for listing and export.
type QuizPositionRow struct {
	ID     int64
	XGID   string
	Dice   [2]int
	Tier   string
	Family string
	Source string
	Active bool
}

// ListQuizPositions returns ranked-bank rows matching filter, ordered by id.
func (d *DB) ListQuizPositions(filter QuizPositionFilter) ([]QuizPositionRow, error) {
	family := strings.TrimSpace(filter.Family)
	if err := ValidateQuizFamily(family, true); err != nil {
		return nil, err
	}
	tier := strings.TrimSpace(filter.Tier)
	if tier != "" && tier != "core" && tier != "advanced" {
		return nil, fmt.Errorf("invalid quiz tier %q", tier)
	}
	source := strings.TrimSpace(filter.Source)

	q := `SELECT id, xgid, die_one, die_two, tier, family, source, active FROM quiz_position`
	var where []string
	var args []any
	if !filter.IncludeInactive {
		where = append(where, `active=1`)
	}
	if family != "" {
		where = append(where, `family=?`)
		args = append(args, family)
	}
	if tier != "" {
		where = append(where, `tier=?`)
		args = append(args, tier)
	}
	if source != "" {
		where = append(where, `source=?`)
		args = append(args, source)
	}
	if len(where) > 0 {
		q += ` WHERE ` + strings.Join(where, ` AND `)
	}
	q += ` ORDER BY id ASC`

	rows, err := d.sql.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []QuizPositionRow
	for rows.Next() {
		var p QuizPositionRow
		var active int
		if err := rows.Scan(&p.ID, &p.XGID, &p.Dice[0], &p.Dice[1], &p.Tier, &p.Family, &p.Source, &active); err != nil {
			return nil, err
		}
		p.Active = active != 0
		out = append(out, p)
	}
	if out == nil {
		out = []QuizPositionRow{}
	}
	return out, rows.Err()
}

// QuizImportRow is one researched ranked-quiz position for a batch import.
type QuizImportRow struct {
	XGID   string
	Dice   [2]int
	Tier   string
	Family string
	Source string
}

type quizExecer interface {
	Exec(query string, args ...any) (sql.Result, error)
	QueryRow(query string, args ...any) *sql.Row
}

func insertQuizPositionOn(ex quizExecer, xgid string, dice [2]int, tier, family, source string) (int64, error) {
	if xgid == "" || dice[0] < 1 || dice[0] > 6 || dice[1] < 1 || dice[1] > 6 {
		return 0, fmt.Errorf("invalid quiz position")
	}
	if tier != "core" && tier != "advanced" {
		return 0, fmt.Errorf("invalid quiz tier %q", tier)
	}
	if err := ValidateQuizFamily(family, true); err != nil {
		return 0, err
	}
	turn, err := quizTurnFromXGID(xgid)
	if err != nil {
		return 0, fmt.Errorf("invalid quiz position")
	}
	if family == "" {
		res, err := ex.Exec(`
INSERT INTO quiz_position (xgid, die_one, die_two, tier, turn, family, source) VALUES (?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(xgid, die_one, die_two) DO NOTHING`, xgid, dice[0], dice[1], tier, turn, family, source)
		if err != nil {
			return 0, err
		}
		return res.RowsAffected()
	}
	var id int64
	err = ex.QueryRow(`SELECT id FROM quiz_position WHERE xgid=? AND die_one=? AND die_two=?`, xgid, dice[0], dice[1]).Scan(&id)
	if err == nil {
		_, err = ex.Exec(`UPDATE quiz_position SET family=?, tier=? WHERE id=?`, family, tier, id)
		return 0, err
	}
	if err != sql.ErrNoRows {
		return 0, err
	}
	res, err := ex.Exec(`
INSERT INTO quiz_position (xgid, die_one, die_two, tier, turn, family, source) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		xgid, dice[0], dice[1], tier, turn, family, source)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// ImportQuizPositions inserts researched ranked-quiz positions in one
// transaction. On any error nothing from the batch is written. A duplicate
// xgid+dice is skipped the same way as ImportQuizPosition, including tagging
// family and tier in place when family is set.
func (d *DB) ImportQuizPositions(rows []QuizImportRow) (inserted, skipped int, err error) {
	if len(rows) == 0 {
		return 0, 0, nil
	}
	tx, err := d.sql.Begin()
	if err != nil {
		return 0, 0, err
	}
	defer func() { _ = tx.Rollback() }()
	for i, row := range rows {
		source := strings.TrimSpace(row.Source)
		if source == "" {
			return 0, 0, fmt.Errorf("row %d: invalid quiz source", i+1)
		}
		n, err := insertQuizPositionOn(tx, row.XGID, row.Dice, row.Tier, strings.TrimSpace(row.Family), source)
		if err != nil {
			return 0, 0, err
		}
		if n > 0 {
			inserted++
		} else {
			skipped++
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, 0, err
	}
	return inserted, skipped, nil
}

// QuizPositionExists reports whether xgid+dice is already in the ranked bank.
func (d *DB) QuizPositionExists(xgid string, dice [2]int) (bool, error) {
	var id int64
	err := d.sql.QueryRow(
		`SELECT id FROM quiz_position WHERE xgid=? AND die_one=? AND die_two=?`,
		xgid, dice[0], dice[1],
	).Scan(&id)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// CountQuizPositions returns the number of ranked-bank rows, including inactive.
func (d *DB) CountQuizPositions() (int, error) {
	var n int
	err := d.sql.QueryRow(`SELECT COUNT(*) FROM quiz_position`).Scan(&n)
	return n, err
}
