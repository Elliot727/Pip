package db

import (
	"database/sql"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/gamelog"
)

const (
	// HistoryDefaultLimit is the page size when the client omits limit.
	HistoryDefaultLimit = 50
	// HistoryDetailsDefaultLimit is the page size for GET /history/details
	// when the client omits limit. Full logs are larger than list rows.
	HistoryDetailsDefaultLimit = 100
	// HistoryMaxLimit is the largest page size the list accepts.
	// The history UI requests 10000, which was the cap before paging.
	HistoryMaxLimit = 10000
)

// HistoryQuery is a filtered, keyset-paged read of saved games.
// Rows are ordered by (created_at, id) descending: the same order as the
// unfiltered list, with id as a tie-break so pages neither skip nor repeat.
// ended_at is null while a game is still in progress, so it is not the key.
type HistoryQuery struct {
	// AccountID scopes results to one signed-in player. Empty preserves legacy
	// anonymous queries used by import and maintenance tools.
	AccountID   string
	BotLevel    int // 0 = any. Ladder levels are 1..max.
	Result      string
	From        int64
	HasFrom     bool
	To          int64
	ToExclusive bool
	HasTo       bool
	MinGrade    string
	MatchID     string
	Limit       int
	HasCursor   bool
	CursorAt    int64
	CursorID    string
}

// ListGames returns one page of history and an opaque cursor for the next page.
// The cursor is empty when this page is the last.
func (d *DB) ListGames(q HistoryQuery) ([]GameSummary, string, error) {
	details, next, err := d.listHistoryPage(q)
	if err != nil {
		return nil, "", err
	}
	out := make([]GameSummary, len(details))
	for i, g := range details {
		out[i] = g.GameSummary
	}
	return out, next, nil
}

// ListGameDetails returns the same filtered page as ListGames, with decoded logs.
func (d *DB) ListGameDetails(q HistoryQuery) ([]GameDetail, string, error) {
	return d.listHistoryPage(q)
}

func (d *DB) listHistoryPage(q HistoryQuery) ([]GameDetail, string, error) {
	if q.Limit <= 0 || q.Limit > HistoryMaxLimit {
		q.Limit = HistoryDefaultLimit
	}
	batch := q.Limit + 1
	if q.MinGrade != "" && batch < 64 {
		// Grade lives in the move blob, so a page may require reading past non-matches.
		batch = 64
	}

	var out []GameDetail
	hasCursor := q.HasCursor
	curAt, curID := q.CursorAt, q.CursorID
	for {
		scanned, err := d.scanHistory(q, hasCursor, curAt, curID, batch)
		if err != nil {
			return nil, "", err
		}
		for _, g := range scanned {
			if !g.GradeCounts.meets(q.MinGrade) {
				continue
			}
			out = append(out, g)
			if len(out) == q.Limit+1 {
				break
			}
		}
		if len(out) == q.Limit+1 || len(scanned) < batch {
			break
		}
		last := scanned[len(scanned)-1]
		if hasCursor && curAt == last.CreatedAt && curID == last.ID {
			break
		}
		hasCursor = true
		curAt, curID = last.CreatedAt, last.ID
	}

	var next string
	if len(out) > q.Limit {
		last := out[q.Limit-1]
		next = FormatHistoryCursor(last.CreatedAt, last.ID)
		out = out[:q.Limit]
	}
	return out, next, nil
}

func (d *DB) scanHistory(q HistoryQuery, hasCursor bool, curAt int64, curID string, batch int) ([]GameDetail, error) {
	query, args := historySQL(q, hasCursor, curAt, curID, batch)
	rows, err := d.query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []GameDetail
	for rows.Next() {
		g, err := scanHistoryRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

func historySQL(q HistoryQuery, hasCursor bool, curAt int64, curID string, batch int) (string, []any) {
	var b strings.Builder
	b.WriteString(`SELECT game.id, game.created_at, game.ended_at, game.status, game.bot_name, game.bot_level, game.first_side, game.winner, game.ply_count, game.equity, game.open_w, game.open_b, game.result, game.source, game.moves, "match".id, "match".length, "match".score_white, "match".score_black
FROM game
LEFT JOIN "match" ON "match".id = game.match_id
WHERE game.status IN ('finished', 'playing')`)
	args := make([]any, 0, 9)
	if q.AccountID != "" {
		b.WriteString(` AND game.account_id = ?`)
		args = append(args, q.AccountID)
	}
	if q.BotLevel != 0 {
		b.WriteString(` AND game.bot_level = ?`)
		args = append(args, q.BotLevel)
	}
	switch q.Result {
	case "win":
		// Human side is file byte 14 (SQLite substr is 1-based): 2 = Black, else White.
		b.WriteString(` AND game.result = '' AND ((` + sqlGameHumanIsBlack + ` AND game.winner = ?) OR (NOT (` + sqlGameHumanIsBlack + `) AND game.winner = ?))`)
		args = append(args, int(gamelog.SideBlack), int(gamelog.SideWhite))
	case "loss":
		b.WriteString(` AND game.result = '' AND ((` + sqlGameHumanIsBlack + ` AND game.winner = ?) OR (NOT (` + sqlGameHumanIsBlack + `) AND game.winner = ?))`)
		args = append(args, int(gamelog.SideWhite), int(gamelog.SideBlack))
	case "resigned":
		b.WriteString(` AND game.result = 'resigned'`)
	}
	if q.MatchID != "" {
		b.WriteString(` AND game.match_id = ?`)
		args = append(args, q.MatchID)
	}
	if q.HasFrom {
		b.WriteString(` AND game.created_at >= ?`)
		args = append(args, q.From)
	}
	if q.HasTo {
		if q.ToExclusive {
			b.WriteString(` AND game.created_at < ?`)
		} else {
			b.WriteString(` AND game.created_at <= ?`)
		}
		args = append(args, q.To)
	}
	if hasCursor {
		b.WriteString(` AND (game.created_at < ? OR (game.created_at = ? AND game.id < ?))`)
		args = append(args, curAt, curAt, curID)
	}
	if q.MatchID != "" {
		b.WriteString(` ORDER BY game.game_number ASC, game.id ASC LIMIT ?`)
	} else {
		b.WriteString(` ORDER BY game.created_at DESC, game.id DESC LIMIT ?`)
	}
	args = append(args, batch)
	return b.String(), args
}

func scanHistoryRow(rows *sql.Rows) (GameDetail, error) {
	var g GameDetail
	var ended sql.NullInt64
	var first, winner int
	var blob []byte
	var matchID sql.NullString
	var matchLen, scoreW, scoreB sql.NullInt64
	if err := rows.Scan(&g.ID, &g.CreatedAt, &ended, &g.Status, &g.BotName, &g.BotLevel,
		&first, &winner, &g.PlyCount, &g.Equity, &g.OpenW, &g.OpenB, &g.Result, &g.Source, &blob,
		&matchID, &matchLen, &scoreW, &scoreB); err != nil {
		return GameDetail{}, err
	}
	if ended.Valid {
		v := ended.Int64
		g.EndedAt = &v
	}
	g.First = sideName(first)
	if winner != 0 {
		g.Winner = sideName(winner)
	}
	if matchID.Valid {
		g.GameSummary.Match = &MatchSummary{
			ID:         matchID.String,
			Length:     int(matchLen.Int64),
			ScoreWhite: int(scoreW.Int64),
			ScoreBlack: int(scoreB.Int64),
		}
	}
	log, err := gamelog.Decode(blob)
	if err != nil {
		return GameDetail{}, fmt.Errorf("decode moves: %w", err)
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
	return g, nil
}

// sqlHumanIsBlack is true when gamelog header byte 14 is Black (2).
// substr on a BLOB is 1-based, so byte offset 14 is index 15.
const sqlHumanIsBlack = `get_byte(moves, 14) = 2`
const sqlGameHumanIsBlack = `get_byte(game.moves, 14) = 2`

func humanSideJSON(h uint8) string {
	switch h {
	case gamelog.SideBlack:
		return "black"
	case gamelog.SideWhite:
		return "white"
	default:
		return ""
	}
}

func sqlHumanSideExpr() string {
	return `CASE WHEN ` + sqlHumanIsBlack + ` THEN 2 ELSE 1 END`
}

// countsFromEvents tallies the human's decisions. Unknown human side (0) is White.
// Cube grades count Decision cube events on the human's side.
func countsFromEvents(events []gamelog.Event, human uint8) GradeCounts {
	if human != gamelog.SideBlack {
		human = gamelog.SideWhite
	}
	var c GradeCounts
	for _, e := range events {
		if !e.Decision {
			continue
		}
		if e.Kind == gamelog.KindTurn {
			if e.Side != human {
				continue
			}
		} else if !gamelog.IsCubeKind(e.Kind) {
			continue
		} else if e.Side != human {
			continue
		}
		switch GradeFromMilli(e.LossMilli) {
		case "top":
			c.Top++
		case "good":
			c.Good++
		case "doubtful":
			c.Doubtful++
		case "error":
			c.Error++
		default:
			c.Blunder++
		}
	}
	return c
}

// GradeFromMilli is the history grade for a loss stored in milli-equity.
// The bands are bg.GradeBands.
func GradeFromMilli(m uint16) string {
	return bg.GradeFromMilli(m)
}

// meets reports whether the game has a decision at min or worse.
// An empty min matches every game.
func (c GradeCounts) meets(min string) bool {
	if min == "" {
		return true
	}
	var n int
	switch min {
	case "top":
		n = c.Top + c.Good + c.Doubtful + c.Error + c.Blunder
	case "good":
		n = c.Good + c.Doubtful + c.Error + c.Blunder
	case "doubtful":
		n = c.Doubtful + c.Error + c.Blunder
	case "error":
		n = c.Error + c.Blunder
	case "blunder":
		n = c.Blunder
	default:
		return false
	}
	return n > 0
}

// FormatHistoryCursor encodes a (created_at, id) keyset position.
func FormatHistoryCursor(createdAt int64, id string) string {
	raw := strconv.FormatInt(createdAt, 10) + " " + id
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

// ParseHistoryCursor decodes a cursor produced by FormatHistoryCursor.
func ParseHistoryCursor(s string) (int64, string, error) {
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return 0, "", fmt.Errorf("invalid cursor")
	}
	raw := string(b)
	i := strings.IndexByte(raw, ' ')
	if i <= 0 || i == len(raw)-1 {
		return 0, "", fmt.Errorf("invalid cursor")
	}
	created, err := strconv.ParseInt(raw[:i], 10, 64)
	if err != nil {
		return 0, "", fmt.Errorf("invalid cursor")
	}
	id := raw[i+1:]
	if id == "" || strings.ContainsAny(id, " \r\n") {
		return 0, "", fmt.Errorf("invalid cursor")
	}
	return created, id, nil
}
