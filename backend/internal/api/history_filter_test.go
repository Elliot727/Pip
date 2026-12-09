package api

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"net/url"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/game"
	"github.com/Elliot727/pip-backend/internal/gamelog"
)

func newHistoryHandler(t *testing.T, seed func(t *testing.T, database *db.DB)) http.Handler {
	t.Helper()
	database, err := db.Open(filepath.Join(t.TempDir(), "pip.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Errorf("close db: %v", err)
		}
	})
	if seed != nil {
		seed(t, database)
	}
	return New(game.NewStore(database)).Handler()
}

func insertHistoryGame(t *testing.T, database *db.DB, id string, created time.Time, diff bg.Difficulty, status string, winner uint8, result string, losses ...uint16) {
	t.Helper()
	events := make([]gamelog.Event, 0, len(losses))
	for _, loss := range losses {
		events = append(events, gamelog.Event{
			Kind:       gamelog.KindTurn,
			Side:       gamelog.SideWhite,
			D1:         3,
			D2:         1,
			Decision:   true,
			LossMilli:  loss,
			Plays:      []gamelog.Play{{From: 13, To: 8}},
			Candidates: []gamelog.Candidate{{Plays: []gamelog.Play{{From: 13, To: 8}}, LossMilli: loss}},
		})
	}
	h := gamelog.Header{
		Version:  gamelog.VersionV4,
		Analysis: 1,
		First:    gamelog.SideWhite,
		BotLevel: uint8(diff),
		OpenW:    6,
		OpenB:    5,
	}
	if err := database.UpsertGame(id, created, diff.Label(), h, events, status, winner, 0, result, ""); err != nil {
		t.Fatal(err)
	}
}

func utc(y int, m time.Month, d, hh, mm, ss int) time.Time {
	return time.Date(y, m, d, hh, mm, ss, 0, time.UTC)
}

// seedHistoryFilter builds a small fixed set. Ids sort so that equal timestamps
// page by id descending: f-blunder before e-play.
//
//	a-top     Jan 1        random      win        top, plus an ungraded blunder and a bot blunder
//	b-good    Jan 2 noon   random      loss       good
//	c-doubt   Jan 3        ply2-full   win        doubtful
//	d-resign  Jan 4        ply2-full   resigned   top + error
//	e-play    Jan 5        basic       playing    good
//	f-blunder Jan 5        basic       win        good + blunder
//	z-abandon Jan 6        random      win        blunder (hidden)
func seedHistoryFilter(t *testing.T, database *db.DB) {
	t.Helper()
	insertHistoryGame(t, database, "a-top", utc(2026, 1, 1, 0, 0, 0), bg.DiffRandom, "finished", gamelog.SideWhite, "", 0)
	// Ungraded moves must not affect counts or minGrade: a forced human blunder, and a bot blunder.
	if err := appendDecoys(database, "a-top"); err != nil {
		t.Fatal(err)
	}
	insertHistoryGame(t, database, "b-good", utc(2026, 1, 2, 12, 0, 0), bg.DiffRandom, "finished", gamelog.SideBlack, "", 15)
	insertHistoryGame(t, database, "c-doubt", utc(2026, 1, 3, 0, 0, 0), bg.DiffPly2Full, "finished", gamelog.SideWhite, "", 25)
	insertHistoryGame(t, database, "d-resign", utc(2026, 1, 4, 0, 0, 0), bg.DiffPly2Full, "finished", gamelog.SideBlack, "resigned", 0, 50)
	insertHistoryGame(t, database, "e-play", utc(2026, 1, 5, 0, 0, 0), bg.DiffBasic0, "playing", 0, "", 12)
	insertHistoryGame(t, database, "f-blunder", utc(2026, 1, 5, 0, 0, 0), bg.DiffBasic0, "finished", gamelog.SideWhite, "", 15, 100)
	insertHistoryGame(t, database, "z-abandon", utc(2026, 1, 6, 0, 0, 0), bg.DiffRandom, "abandoned", gamelog.SideWhite, "", 200)
}

// appendDecoys rewrites a-top with the graded top move plus moves that must not count.
func appendDecoys(database *db.DB, id string) error {
	events := []gamelog.Event{
		{Kind: gamelog.KindTurn, Side: gamelog.SideBlack, D1: 6, D2: 5, Decision: true, LossMilli: 200,
			Plays: []gamelog.Play{{From: 24, To: 18}}},
		{Kind: gamelog.KindTurn, Side: gamelog.SideWhite, D1: 3, D2: 1, Decision: false, LossMilli: 200,
			Plays: []gamelog.Play{{From: 8, To: 5}}},
		{Kind: gamelog.KindTurn, Side: gamelog.SideWhite, D1: 3, D2: 1, Decision: true, LossMilli: 0,
			Plays:      []gamelog.Play{{From: 13, To: 8}},
			Candidates: []gamelog.Candidate{{Plays: []gamelog.Play{{From: 13, To: 8}}}}},
	}
	h := gamelog.Header{Version: gamelog.VersionV4, Analysis: 1, First: gamelog.SideWhite, BotLevel: uint8(bg.DiffRandom), OpenW: 6, OpenB: 5}
	return database.UpsertGame(id, utc(2026, 1, 1, 0, 0, 0), bg.DiffRandom.Label(), h, events, "finished", gamelog.SideWhite, 0, "", "")
}

type historyBody struct {
	Games      []db.GameSummary `json:"games"`
	NextCursor string           `json:"nextCursor"`
	Error      string           `json:"error"`
}

func getHistoryQuery(t *testing.T, h http.Handler, q url.Values) (int, historyBody) {
	t.Helper()
	path := "/api/v1/history"
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	rec := doJSON(t, h, http.MethodGet, path, nil)
	var body historyBody
	decodeJSON(t, rec, &body)
	return rec.Code, body
}

func historyIDs(games []db.GameSummary) []string {
	ids := make([]string, len(games))
	for i, g := range games {
		ids[i] = g.ID
	}
	return ids
}

func TestHistoryFilters(t *testing.T) {
	h := newHistoryHandler(t, seedHistoryFilter)
	all := []string{"f-blunder", "e-play", "d-resign", "c-doubt", "b-good", "a-top"}

	tests := []struct {
		name string
		q    url.Values
		want []string
	}{
		{name: "unfiltered", want: all},
		{name: "empty params ignored", q: url.Values{"bot": {""}, "result": {""}, "from": {""}, "to": {""}, "minGrade": {""}, "limit": {""}, "cursor": {""}}, want: all},
		{name: "bot alone", q: url.Values{"bot": {"random"}}, want: []string{"b-good", "a-top"}},
		{name: "bot ply2-full", q: url.Values{"bot": {"ply2-full"}}, want: []string{"d-resign", "c-doubt"}},
		{name: "bot basic", q: url.Values{"bot": {"basic"}}, want: []string{"f-blunder", "e-play"}},
		{name: "result win", q: url.Values{"result": {"win"}}, want: []string{"f-blunder", "c-doubt", "a-top"}},
		{name: "result loss", q: url.Values{"result": {"loss"}}, want: []string{"b-good"}},
		{name: "result resigned", q: url.Values{"result": {"resigned"}}, want: []string{"d-resign"}},
		{name: "from date", q: url.Values{"from": {"2026-01-03"}}, want: []string{"f-blunder", "e-play", "d-resign", "c-doubt"}},
		{name: "to date", q: url.Values{"to": {"2026-01-02"}}, want: []string{"b-good", "a-top"}},
		{name: "from and to", q: url.Values{"from": {"2026-01-02"}, "to": {"2026-01-04"}}, want: []string{"d-resign", "c-doubt", "b-good"}},
		{name: "from rfc3339", q: url.Values{"from": {"2026-01-02T12:00:00Z"}}, want: []string{"f-blunder", "e-play", "d-resign", "c-doubt", "b-good"}},
		{name: "to rfc3339", q: url.Values{"to": {"2026-01-02T11:00:00Z"}}, want: []string{"a-top"}},
		{name: "exact instant", q: url.Values{"from": {"2026-01-02T12:00:00Z"}, "to": {"2026-01-02T12:00:00Z"}}, want: []string{"b-good"}},
		{name: "from with offset", q: url.Values{"from": {"2026-01-02T07:00:00-05:00"}}, want: []string{"f-blunder", "e-play", "d-resign", "c-doubt", "b-good"}},
		{name: "same calendar day", q: url.Values{"from": {"2026-01-05"}, "to": {"2026-01-05"}}, want: []string{"f-blunder", "e-play"}},
		{name: "midnight bound excludes noon", q: url.Values{"from": {"2026-01-02"}, "to": {"2026-01-02T00:00:00Z"}}, want: []string{}},
		{name: "minGrade blunder", q: url.Values{"minGrade": {"blunder"}}, want: []string{"f-blunder"}},
		{name: "minGrade error", q: url.Values{"minGrade": {"error"}}, want: []string{"f-blunder", "d-resign"}},
		{name: "minGrade doubtful", q: url.Values{"minGrade": {"doubtful"}}, want: []string{"f-blunder", "d-resign", "c-doubt"}},
		{name: "minGrade good", q: url.Values{"minGrade": {"good"}}, want: []string{"f-blunder", "e-play", "d-resign", "c-doubt", "b-good"}},
		{name: "minGrade top", q: url.Values{"minGrade": {"top"}}, want: all},
		{name: "limit 10000", q: url.Values{"limit": {"10000"}}, want: all},
		{
			name: "combined",
			q:    url.Values{"bot": {"basic"}, "result": {"win"}, "from": {"2026-01-05"}, "to": {"2026-01-05"}, "minGrade": {"blunder"}},
			want: []string{"f-blunder"},
		},
		{
			name: "combined miss",
			q:    url.Values{"bot": {"random"}, "result": {"win"}, "minGrade": {"blunder"}},
			want: []string{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			code, body := getHistoryQuery(t, h, tc.q)
			if code != http.StatusOK {
				t.Fatalf("status %d error %q", code, body.Error)
			}
			if body.Error != "" {
				t.Fatalf("error %q", body.Error)
			}
			got := historyIDs(body.Games)
			if tc.want == nil {
				tc.want = []string{}
			}
			if got == nil {
				got = []string{}
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("ids %v want %v", got, tc.want)
			}
			if tc.name == "unfiltered" {
				if body.NextCursor != "" {
					t.Fatalf("nextCursor %q on a short list", body.NextCursor)
				}
				byID := map[string]db.GameSummary{}
				for _, g := range body.Games {
					byID[g.ID] = g
				}
				if byID["a-top"].Winner != "white" || byID["a-top"].BotName != "1. Random" || byID["a-top"].BotLevel != 1 || byID["a-top"].Result != "" {
					t.Fatalf("a-top fields: %+v", byID["a-top"])
				}
				if byID["b-good"].Winner != "black" || byID["b-good"].Result != "" {
					t.Fatalf("b-good fields: %+v", byID["b-good"])
				}
				if byID["d-resign"].Result != "resigned" || byID["d-resign"].Winner != "black" || byID["d-resign"].Status != "finished" {
					t.Fatalf("d-resign fields: %+v", byID["d-resign"])
				}
				if byID["e-play"].Status != "playing" || byID["e-play"].Winner != "" {
					t.Fatalf("e-play fields: %+v", byID["e-play"])
				}
				if byID["a-top"].GradeCounts != (db.GradeCounts{Top: 1}) {
					t.Fatalf("a-top grades %+v", byID["a-top"].GradeCounts)
				}
				if byID["d-resign"].GradeCounts != (db.GradeCounts{Top: 1, Error: 1}) {
					t.Fatalf("d-resign grades %+v", byID["d-resign"].GradeCounts)
				}
				if byID["f-blunder"].GradeCounts != (db.GradeCounts{Good: 1, Blunder: 1}) {
					t.Fatalf("f-blunder grades %+v", byID["f-blunder"].GradeCounts)
				}
				if byID["c-doubt"].GradeCounts != (db.GradeCounts{Doubtful: 1}) {
					t.Fatalf("c-doubt grades %+v", byID["c-doubt"].GradeCounts)
				}
				raw := doJSON(t, h, http.MethodGet, "/api/v1/history", nil)
				if !strings.Contains(raw.Body.String(), `"gradeCounts":{"top":1,"good":0,"doubtful":0,"error":0,"blunder":0}`) {
					t.Fatalf("grade counts omitted zeros: %s", raw.Body.String())
				}
			}
		})
	}
}

func TestHistoryGradeBoundaries(t *testing.T) {
	h := newHistoryHandler(t, func(t *testing.T, database *db.DB) {
		// 0 and 9 top, 10 and 19 good, 20 and 39 doubtful, 40 and 79 error, 80 blunder.
		insertHistoryGame(t, database, "bounds", utc(2026, 2, 1, 0, 0, 0), bg.DiffPly1Full, "finished", gamelog.SideWhite, "",
			0, 9, 10, 19, 20, 39, 40, 79, 80)
	})
	code, body := getHistoryQuery(t, h, nil)
	if code != http.StatusOK || len(body.Games) != 1 {
		t.Fatalf("status %d games %d error %q", code, len(body.Games), body.Error)
	}
	want := db.GradeCounts{Top: 2, Good: 2, Doubtful: 2, Error: 2, Blunder: 1}
	if body.Games[0].GradeCounts != want {
		t.Fatalf("counts %+v want %+v", body.Games[0].GradeCounts, want)
	}
	for _, grade := range []string{"top", "good", "doubtful", "error", "blunder"} {
		code, filtered := getHistoryQuery(t, h, url.Values{"minGrade": {grade}})
		if code != http.StatusOK || historyIDs(filtered.Games) == nil || len(filtered.Games) != 1 || filtered.Games[0].ID != "bounds" {
			t.Fatalf("minGrade %s: status %d ids %v error %q", grade, code, historyIDs(filtered.Games), filtered.Error)
		}
	}
}

func TestHistoryPaging(t *testing.T) {
	h := newHistoryHandler(t, seedHistoryFilter)
	fullCode, full := getHistoryQuery(t, h, nil)
	if fullCode != http.StatusOK {
		t.Fatal(full.Error)
	}

	cases := []struct {
		name  string
		q     url.Values
		want  []string
		pages int
		size  int
	}{
		{
			name:  "pages of two",
			q:     url.Values{"limit": {"2"}},
			want:  historyIDs(full.Games),
			pages: 3,
			size:  2,
		},
		{
			name:  "tie broken across pages",
			q:     url.Values{"bot": {"basic"}, "limit": {"1"}},
			want:  []string{"f-blunder", "e-play"},
			pages: 2,
			size:  1,
		},
		{
			name:  "minGrade skips non-matches",
			q:     url.Values{"minGrade": {"error"}, "limit": {"1"}},
			want:  []string{"f-blunder", "d-resign"},
			pages: 2,
			size:  1,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, pages := walkHistory(t, h, tc.q, tc.size)
			if pages != tc.pages {
				t.Fatalf("pages %d want %d (ids %v)", pages, tc.pages, got)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("ids %v want %v", got, tc.want)
			}
		})
	}

	// The same cursor returns the same page.
	q := url.Values{"limit": {"2"}}
	_, first := getHistoryQuery(t, h, q)
	_, again := getHistoryQuery(t, h, q)
	if !reflect.DeepEqual(historyIDs(first.Games), historyIDs(again.Games)) || first.NextCursor == "" || first.NextCursor != again.NextCursor {
		t.Fatalf("unstable first page %v / %v cursors %q %q", historyIDs(first.Games), historyIDs(again.Games), first.NextCursor, again.NextCursor)
	}
}

func walkHistory(t *testing.T, h http.Handler, q url.Values, pageSize int) ([]string, int) {
	t.Helper()
	q = cloneValues(q)
	var got []string
	seen := map[string]bool{}
	pages := 0
	for pages < 20 {
		code, body := getHistoryQuery(t, h, q)
		if code != http.StatusOK {
			t.Fatalf("status %d %s", code, body.Error)
		}
		pages++
		if len(body.Games) == 0 || len(body.Games) > pageSize {
			t.Fatalf("page %d size %d", pages, len(body.Games))
		}
		for _, g := range body.Games {
			if seen[g.ID] {
				t.Fatalf("duplicate %s", g.ID)
			}
			seen[g.ID] = true
			got = append(got, g.ID)
		}
		if body.NextCursor == "" {
			return got, pages
		}
		if len(body.Games) != pageSize {
			t.Fatalf("short page %d before the last", len(body.Games))
		}
		q.Set("cursor", body.NextCursor)
	}
	t.Fatal("too many pages")
	return nil, 0
}

func cloneValues(v url.Values) url.Values {
	out := url.Values{}
	for k, vals := range v {
		out[k] = append([]string(nil), vals...)
	}
	return out
}

func TestHistoryBadParams(t *testing.T) {
	h := newHistoryHandler(t, seedHistoryFilter)
	junk := base64.RawURLEncoding.EncodeToString([]byte("nope"))
	tests := []struct {
		name string
		q    url.Values
		want string
	}{
		{name: "bot", q: url.Values{"bot": {"nope"}}, want: "unknown difficulty"},
		{name: "result", q: url.Values{"result": {"draw"}}, want: "invalid result"},
		{name: "result case", q: url.Values{"result": {"Win"}}, want: "invalid result"},
		{name: "from", q: url.Values{"from": {"yesterday"}}, want: "invalid from"},
		{name: "to", q: url.Values{"to": {"2026-13-01"}}, want: "invalid to"},
		{name: "from after to", q: url.Values{"from": {"2026-01-05"}, "to": {"2026-01-01"}}, want: "from is after to"},
		{name: "from instant after to date", q: url.Values{"from": {"2026-01-03T00:00:00Z"}, "to": {"2026-01-02"}}, want: "from is after to"},
		{name: "minGrade", q: url.Values{"minGrade": {"optimal"}}, want: "invalid minGrade"},
		{name: "minGrade case", q: url.Values{"minGrade": {"Blunder"}}, want: "invalid minGrade"},
		{name: "limit zero", q: url.Values{"limit": {"0"}}, want: "invalid limit"},
		{name: "limit negative", q: url.Values{"limit": {"-1"}}, want: "invalid limit"},
		{name: "limit over max", q: url.Values{"limit": {"10001"}}, want: "invalid limit"},
		{name: "limit text", q: url.Values{"limit": {"abc"}}, want: "invalid limit"},
		{name: "cursor", q: url.Values{"cursor": {"@@@"}}, want: "invalid cursor"},
		{name: "cursor payload", q: url.Values{"cursor": {junk}}, want: "invalid cursor"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			code, body := getHistoryQuery(t, h, tc.q)
			if code != http.StatusBadRequest {
				t.Fatalf("status %d body %+v", code, body)
			}
			if !strings.Contains(body.Error, tc.want) {
				t.Fatalf("error %q want substring %q", body.Error, tc.want)
			}
		})
	}
}

func TestHistoryDefaultLimit(t *testing.T) {
	const n = 55
	h := newHistoryHandler(t, func(t *testing.T, database *db.DB) {
		for i := 0; i < n; i++ {
			insertHistoryGame(t, database, fmt.Sprintf("g%02d", i), time.Unix(1_700_000_000+int64(i), 0).UTC(), bg.DiffRandom, "finished", gamelog.SideWhite, "", 0)
		}
	})
	code, first := getHistoryQuery(t, h, nil)
	if code != http.StatusOK {
		t.Fatal(first.Error)
	}
	if len(first.Games) != db.HistoryDefaultLimit || first.NextCursor == "" {
		t.Fatalf("default page %d cursor %q", len(first.Games), first.NextCursor)
	}
	got, pages := walkHistory(t, h, nil, db.HistoryDefaultLimit)
	if pages != 2 || len(got) != n {
		t.Fatalf("pages %d ids %d", pages, len(got))
	}
	for i := 0; i < n; i++ {
		want := fmt.Sprintf("g%02d", n-1-i)
		if got[i] != want {
			t.Fatalf("index %d id %s want %s", i, got[i], want)
		}
	}
	wide, wideBody := getHistoryQuery(t, h, url.Values{"limit": {"100"}})
	if wide != http.StatusOK || len(wideBody.Games) != n || wideBody.NextCursor != "" {
		t.Fatalf("limit 100: status %d n %d cursor %q", wide, len(wideBody.Games), wideBody.NextCursor)
	}
}

func TestHistoryDetailGradeCounts(t *testing.T) {
	h := newHistoryHandler(t, seedHistoryFilter)
	rec := doJSON(t, h, http.MethodGet, "/api/v1/history/f-blunder", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("detail %d %s", rec.Code, rec.Body.String())
	}
	var detail db.GameDetail
	decodeJSON(t, rec, &detail)
	if detail.ID != "f-blunder" || detail.GradeCounts != (db.GradeCounts{Good: 1, Blunder: 1}) {
		t.Fatalf("detail %+v", detail.GradeCounts)
	}
	if detail.BotName != "2. 0-Ply Basic" || detail.Result != "" || detail.Winner != "white" {
		t.Fatalf("detail fields bot %q result %q winner %q", detail.BotName, detail.Result, detail.Winner)
	}
}

type historyDetailsBody struct {
	Games      []db.GameDetail `json:"games"`
	NextCursor string          `json:"nextCursor"`
	Error      string          `json:"error"`
}

func getHistoryDetailsQuery(t *testing.T, h http.Handler, q url.Values) (int, historyDetailsBody) {
	t.Helper()
	path := "/api/v1/history/details"
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	rec := doJSON(t, h, http.MethodGet, path, nil)
	var body historyDetailsBody
	decodeJSON(t, rec, &body)
	return rec.Code, body
}

func historyDetailIDs(games []db.GameDetail) []string {
	ids := make([]string, len(games))
	for i, g := range games {
		ids[i] = g.ID
	}
	return ids
}

func TestHistoryDetailsNotAnID(t *testing.T) {
	h := newHistoryHandler(t, seedHistoryFilter)
	code, body := getHistoryDetailsQuery(t, h, nil)
	if code != http.StatusOK {
		t.Fatalf("status %d error %q", code, body.Error)
	}
	if len(body.Games) == 0 {
		t.Fatal("empty details; /history/details was treated as an id")
	}
	if body.Games[0].Log == nil || len(body.Games[0].Log.Events) == 0 {
		t.Fatalf("missing log on %s", body.Games[0].ID)
	}
}

func TestHistoryDetailsMatchesListFilters(t *testing.T) {
	h := newHistoryHandler(t, seedHistoryFilter)
	queries := []url.Values{
		nil,
		{"bot": {"random"}},
		{"result": {"win"}},
		{"minGrade": {"blunder"}},
		{"from": {"2026-01-05"}, "to": {"2026-01-05"}},
		{"bot": {"basic"}, "result": {"win"}, "from": {"2026-01-05"}, "to": {"2026-01-05"}, "minGrade": {"blunder"}},
	}
	for _, q := range queries {
		t.Run(q.Encode(), func(t *testing.T) {
			listCode, list := getHistoryQuery(t, h, q)
			detCode, det := getHistoryDetailsQuery(t, h, q)
			if listCode != http.StatusOK || detCode != http.StatusOK {
				t.Fatalf("list %d %q details %d %q", listCode, list.Error, detCode, det.Error)
			}
			if !reflect.DeepEqual(historyIDs(list.Games), historyDetailIDs(det.Games)) {
				t.Fatalf("ids list %v details %v", historyIDs(list.Games), historyDetailIDs(det.Games))
			}
			if list.NextCursor != det.NextCursor {
				t.Fatalf("cursor list %q details %q", list.NextCursor, det.NextCursor)
			}
		})
	}
}

func TestHistoryDetailsEqualPerGame(t *testing.T) {
	h := newHistoryHandler(t, seedHistoryFilter)
	_, det := getHistoryDetailsQuery(t, h, nil)
	for _, g := range det.Games {
		rec := doJSON(t, h, http.MethodGet, "/api/v1/history/"+g.ID, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status %d %s", g.ID, rec.Code, rec.Body.String())
		}
		var one db.GameDetail
		decodeJSON(t, rec, &one)
		if one.ID != g.ID || one.GradeCounts != g.GradeCounts || one.Winner != g.Winner || one.BotName != g.BotName {
			t.Fatalf("%s bulk %+v per-id %+v", g.ID, g.GameSummary, one.GameSummary)
		}
		if one.Log == nil || g.Log == nil || len(one.Log.Events) != len(g.Log.Events) {
			t.Fatalf("%s log events bulk %v per-id %v", g.ID, g.Log, one.Log)
		}
	}
}

func TestHistoryDetailsPaging(t *testing.T) {
	h := newHistoryHandler(t, seedHistoryFilter)
	_, full := getHistoryDetailsQuery(t, h, nil)
	want := historyDetailIDs(full.Games)
	q := url.Values{"limit": {"2"}}
	var got []string
	pages := 0
	for pages < 20 {
		code, body := getHistoryDetailsQuery(t, h, q)
		if code != http.StatusOK {
			t.Fatalf("status %d %s", code, body.Error)
		}
		pages++
		got = append(got, historyDetailIDs(body.Games)...)
		if body.NextCursor == "" {
			break
		}
		q.Set("cursor", body.NextCursor)
	}
	if pages != 3 || !reflect.DeepEqual(got, want) {
		t.Fatalf("pages %d ids %v want %v", pages, got, want)
	}
}

func TestHistoryDetailsBadParams(t *testing.T) {
	h := newHistoryHandler(t, seedHistoryFilter)
	code, body := getHistoryDetailsQuery(t, h, url.Values{"result": {"draw"}})
	if code != http.StatusBadRequest || !strings.Contains(body.Error, "invalid result") {
		t.Fatalf("status %d error %q", code, body.Error)
	}
}

func TestHistoryDetailsDefaultLimit(t *testing.T) {
	const n = 120
	h := newHistoryHandler(t, func(t *testing.T, database *db.DB) {
		for i := 0; i < n; i++ {
			insertHistoryGame(t, database, fmt.Sprintf("d%03d", i), time.Unix(1_800_000_000+int64(i), 0).UTC(), bg.DiffRandom, "finished", gamelog.SideWhite, "", 0)
		}
	})
	code, first := getHistoryDetailsQuery(t, h, nil)
	if code != http.StatusOK {
		t.Fatal(first.Error)
	}
	if len(first.Games) != db.HistoryDetailsDefaultLimit || first.NextCursor == "" {
		t.Fatalf("default page %d cursor %q", len(first.Games), first.NextCursor)
	}
}

func TestHistoryDetailsBulkVsPerGame(t *testing.T) {
	const n = 200
	h := newHistoryHandler(t, func(t *testing.T, database *db.DB) {
		for i := 0; i < n; i++ {
			insertHistoryGame(t, database, fmt.Sprintf("b%03d", i), time.Unix(1_900_000_000+int64(i), 0).UTC(), bg.DiffRandom, "finished", gamelog.SideWhite, "", uint16(i%5*20))
		}
	})

	perStart := time.Now()
	perIDs := make([]string, 0, n)
	for i := n - 1; i >= 0; i-- {
		id := fmt.Sprintf("b%03d", i)
		rec := doJSON(t, h, http.MethodGet, "/api/v1/history/"+id, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status %d", id, rec.Code)
		}
		var one db.GameDetail
		decodeJSON(t, rec, &one)
		perIDs = append(perIDs, one.ID)
	}
	perDur := time.Since(perStart)

	bulkStart := time.Now()
	q := url.Values{"limit": {"100"}}
	var bulkIDs []string
	pages := 0
	for pages < 10 {
		code, body := getHistoryDetailsQuery(t, h, q)
		if code != http.StatusOK {
			t.Fatalf("bulk status %d %s", code, body.Error)
		}
		pages++
		bulkIDs = append(bulkIDs, historyDetailIDs(body.Games)...)
		if body.NextCursor == "" {
			break
		}
		q.Set("cursor", body.NextCursor)
	}
	bulkDur := time.Since(bulkStart)

	if pages != 2 {
		t.Fatalf("bulk pages %d, want 2", pages)
	}
	if !reflect.DeepEqual(bulkIDs, perIDs) {
		t.Fatalf("bulk ids %d per-id %d first bulk %q per %q", len(bulkIDs), len(perIDs), bulkIDs[0], perIDs[0])
	}
	t.Logf("200 games: per-id %d requests in %s; bulk %d requests in %s", n, perDur, pages, bulkDur)
}
