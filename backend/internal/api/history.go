package api

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
)

type historyListResponse struct {
	Games      []db.GameSummary `json:"games"`
	NextCursor string           `json:"nextCursor,omitempty"`
}

type historyDetailsResponse struct {
	Games      []db.GameDetail `json:"games"`
	NextCursor string          `json:"nextCursor,omitempty"`
}

func parseHistoryQuery(v url.Values) (db.HistoryQuery, error) {
	var q db.HistoryQuery
	if raw := strings.TrimSpace(v.Get("bot")); raw != "" {
		diff, err := bg.ParseDifficulty(raw)
		if err != nil {
			return db.HistoryQuery{}, err
		}
		q.BotLevel = int(diff)
	}
	if raw := strings.TrimSpace(v.Get("result")); raw != "" {
		switch raw {
		case "win", "loss", "resigned":
			q.Result = raw
		default:
			return db.HistoryQuery{}, fmt.Errorf("invalid result %q: want win, loss, or resigned", raw)
		}
	}
	if raw := strings.TrimSpace(v.Get("from")); raw != "" {
		unix, _, err := parseHistoryTime(raw, false)
		if err != nil {
			return db.HistoryQuery{}, err
		}
		q.From = unix
		q.HasFrom = true
	}
	if raw := strings.TrimSpace(v.Get("to")); raw != "" {
		unix, exclusive, err := parseHistoryTime(raw, true)
		if err != nil {
			return db.HistoryQuery{}, err
		}
		q.To = unix
		q.ToExclusive = exclusive
		q.HasTo = true
	}
	if q.HasFrom && q.HasTo && historyRangeInverted(q) {
		return db.HistoryQuery{}, fmt.Errorf("from is after to")
	}
	if raw := strings.TrimSpace(v.Get("minGrade")); raw != "" {
		switch raw {
		case "top", "good", "doubtful", "error", "blunder":
			q.MinGrade = raw
		default:
			return db.HistoryQuery{}, fmt.Errorf("invalid minGrade %q: want top, good, doubtful, error, or blunder", raw)
		}
	}
	if raw := strings.TrimSpace(v.Get("match")); raw != "" {
		q.MatchID = raw
	}
	limit, err := parseListLimit(v.Get("limit"))
	if err != nil {
		return db.HistoryQuery{}, err
	}
	q.Limit = limit
	if raw := strings.TrimSpace(v.Get("cursor")); raw != "" {
		created, id, err := db.ParseHistoryCursor(raw)
		if err != nil {
			return db.HistoryQuery{}, err
		}
		q.HasCursor = true
		q.CursorAt = created
		q.CursorID = id
	}
	return q, nil
}

// parseListLimit reads ?limit= the same way as the game history list.
// Omitted means the default page size. Anything outside 1..HistoryMaxLimit is rejected.
func parseListLimit(raw string) (int, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return db.HistoryDefaultLimit, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 || n > db.HistoryMaxLimit {
		return 0, fmt.Errorf("invalid limit %q: want an integer from 1 to %d", raw, db.HistoryMaxLimit)
	}
	return n, nil
}

// parseHistoryTime accepts YYYY-MM-DD (UTC calendar day) or RFC3339.
// For a date-only `to`, the bound is exclusive at the next midnight so the day is included.
// An RFC3339 `to` is inclusive of that second. `from` is always inclusive.
func parseHistoryTime(raw string, end bool) (unix int64, exclusive bool, err error) {
	if len(raw) == 10 && raw[4] == '-' && raw[7] == '-' {
		t, perr := time.Parse("2006-01-02", raw)
		if perr != nil {
			return 0, false, historyTimeErr(raw, end)
		}
		if end {
			return t.AddDate(0, 0, 1).Unix(), true, nil
		}
		return t.Unix(), false, nil
	}
	t, perr := time.Parse(time.RFC3339, raw)
	if perr != nil {
		t, perr = time.Parse(time.RFC3339Nano, raw)
	}
	if perr != nil {
		return 0, false, historyTimeErr(raw, end)
	}
	return t.Unix(), false, nil
}

func historyTimeErr(raw string, end bool) error {
	name := "from"
	if end {
		name = "to"
	}
	return fmt.Errorf("invalid %s %q: want YYYY-MM-DD or RFC3339", name, raw)
}

func historyRangeInverted(q db.HistoryQuery) bool {
	last := q.To
	if q.ToExclusive {
		last--
	}
	return q.From > last
}
