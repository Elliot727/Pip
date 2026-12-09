package db

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/Elliot727/pip-backend/internal/gamelog"
	"github.com/Elliot727/pip-backend/internal/quizindex"
)

// QuizHistoryDecision is one saved history position for mine/bot/mixed quiz.
type QuizHistoryDecision struct {
	XGID string
	Dice [2]int
	Side uint8
}

func (d *DB) migrateQuizHistory() error {
	_, err := d.sql.Exec(`
CREATE TABLE IF NOT EXISTS quiz_history (
  id         INTEGER PRIMARY KEY AUTOINCREMENT,
  game_id    TEXT NOT NULL,
  side       INTEGER NOT NULL CHECK (side IN (1, 2)),
  xgid       TEXT NOT NULL,
  die_one    INTEGER NOT NULL CHECK (die_one BETWEEN 1 AND 6),
  die_two    INTEGER NOT NULL CHECK (die_two BETWEEN 1 AND 6),
  loss_milli INTEGER NOT NULL,
  tags       TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_quiz_history_side ON quiz_history(side);
CREATE INDEX IF NOT EXISTS idx_quiz_history_game ON quiz_history(game_id);
`)
	if err != nil {
		return err
	}
	return d.backfillQuizHistory()
}

func (d *DB) backfillQuizHistory() error {
	var n int
	if err := d.sql.QueryRow(`SELECT COUNT(*) FROM quiz_history`).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	rows, err := d.sql.Query(`SELECT id, moves FROM game WHERE status IN ('finished', 'playing')`)
	if err != nil {
		return err
	}
	defer rows.Close()
	type pending struct {
		id   string
		blob []byte
	}
	var games []pending
	for rows.Next() {
		var g pending
		if err := rows.Scan(&g.id, &g.blob); err != nil {
			return err
		}
		games = append(games, g)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}
	for _, g := range games {
		log, err := gamelog.Decode(g.blob)
		if err != nil {
			continue
		}
		if err := d.replaceQuizHistory(g.id, quizindex.FromLog(log)); err != nil {
			return err
		}
	}
	return nil
}

type execer interface {
	Exec(query string, args ...any) (sql.Result, error)
}

func (d *DB) replaceQuizHistory(gameID string, decisions []quizindex.Decision) error {
	return replaceQuizHistory(d.sql, gameID, decisions)
}

func replaceQuizHistory(e execer, gameID string, decisions []quizindex.Decision) error {
	if _, err := e.Exec(`DELETE FROM quiz_history WHERE game_id=?`, gameID); err != nil {
		return err
	}
	for _, dec := range decisions {
		if dec.XGID == "" || dec.Dice[0] < 1 || dec.Dice[0] > 6 || dec.Dice[1] < 1 || dec.Dice[1] > 6 {
			continue
		}
		if dec.Side != gamelog.SideWhite && dec.Side != gamelog.SideBlack {
			continue
		}
		if _, err := e.Exec(`
INSERT INTO quiz_history (game_id, side, xgid, die_one, die_two, loss_milli, tags)
VALUES (?, ?, ?, ?, ?, ?, ?)`,
			gameID, int(dec.Side), dec.XGID, dec.Dice[0], dec.Dice[1], int(dec.LossMilli), quizindex.JoinTags(dec.Tags),
		); err != nil {
			return err
		}
	}
	return nil
}

// RandomQuizHistory returns one indexed history decision, or nil when none match.
// source is mine, bot, or mixed. tag, when set, matches a stored coach tag.
func (d *DB) RandomQuizHistory(source, tag string) (*QuizHistoryDecision, error) {
	q := `SELECT q.xgid, q.die_one, q.die_two, q.side
FROM quiz_history q
JOIN game g ON g.id = q.game_id
WHERE 1=1`
	args := make([]any, 0, 2)
	human := sqlHumanSideExpr()
	switch source {
	case "mine":
		q += ` AND q.side = ` + human
	case "bot":
		q += ` AND q.side != ` + human
	case "mixed":
	default:
		return nil, fmt.Errorf("invalid source %q", source)
	}
	tag = strings.ToLower(strings.TrimSpace(tag))
	if tag != "" {
		q += ` AND instr(lower(char(10) || tags || char(10)), ?) > 0`
		args = append(args, "\n"+tag+"\n")
	}
	q += ` ORDER BY RANDOM() LIMIT 1`
	return d.scanQuizHistory(d.sql.QueryRow(q, args...))
}

func (d *DB) scanQuizHistory(row *sql.Row) (*QuizHistoryDecision, error) {
	var p QuizHistoryDecision
	var side int
	err := row.Scan(&p.XGID, &p.Dice[0], &p.Dice[1], &side)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	p.Side = uint8(side)
	return &p, nil
}
