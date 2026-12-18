package db_test

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Elliot727/pip-backend/internal/api"
	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/game"
	"github.com/Elliot727/pip-backend/internal/gamelog"
	"github.com/Elliot727/pip-backend/internal/rating"
	_ "github.com/jackc/pgx/v5/stdlib"
)

// TestRatingHistory migrates a database from before rating_history, finishes
// three rated games, and checks that limit keeps the newest rows, oldest first.
func TestRatingHistory(t *testing.T) {
	url := db.CreateEmptyURL(t)
	seedOldSchema(t, url)

	database, err := db.Open(url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Errorf("close db: %v", err)
		}
	})

	assertLegacyIntact(t, database)
	human, err := database.GetRating(rating.HumanID)
	if err != nil {
		t.Fatal(err)
	}
	if human.Rating != 1620.5 || human.RD != 210.25 || human.Games != 7 || human.Wins != 4 || human.Losses != 3 || human.UpdatedAt != 1700000100 {
		t.Fatalf("human rating changed by migration: %+v", human)
	}
	empty, err := database.ListHumanRatingHistory(10)
	if err != nil {
		t.Fatal(err)
	}
	if len(empty) != 0 {
		t.Fatalf("migration backfilled %d history rows", len(empty))
	}

	store := game.NewStore(database)
	h := api.New(store).Handler()
	if code, rows, body := getRatingHistory(t, h, ""); code != http.StatusOK || len(rows) != 0 || strings.TrimSpace(body) != "[]" {
		t.Fatalf("empty history: status %d body %s", code, body)
	}

	id1 := resignQuiet(t, store, bg.DiffBasic0)
	afterOne, err := database.ListHumanRatingHistory(10)
	if err != nil {
		t.Fatal(err)
	}
	if len(afterOne) != 1 || afterOne[0].GameID != id1 {
		t.Fatalf("first finish wrote %+v", afterOne)
	}
	r1, err := database.GetRating(rating.HumanID)
	if err != nil {
		t.Fatal(err)
	}

	id2 := resignQuiet(t, store, bg.DiffAggressive0)
	r2, err := database.GetRating(rating.HumanID)
	if err != nil {
		t.Fatal(err)
	}
	id3 := resignQuiet(t, store, bg.DiffPly1Narrow)
	r3, err := database.GetRating(rating.HumanID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Resign(id1, 1); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("second resign: %v", err)
	}

	want := map[string]db.RatingHistory{
		id1: {GameID: id1, GameNumber: 1, Bot: bg.DiffBasic0.String(), Result: "resigned", Rating: r1.Rating, RD: r1.RD},
		id2: {GameID: id2, GameNumber: 1, Bot: bg.DiffAggressive0.String(), Result: "resigned", Rating: r2.Rating, RD: r2.RD},
		id3: {GameID: id3, GameNumber: 1, Bot: bg.DiffPly1Narrow.String(), Result: "resigned", Rating: r3.Rating, RD: r3.RD},
	}
	tests := []struct {
		name    string
		query   string
		status  int
		wantIDs []string
	}{
		{name: "oldest first", query: "", status: http.StatusOK, wantIDs: []string{id1, id2, id3}},
		{name: "limit one is the newest", query: "?limit=1", status: http.StatusOK, wantIDs: []string{id3}},
		{name: "limit two is the most recent", query: "?limit=2", status: http.StatusOK, wantIDs: []string{id2, id3}},
		{name: "invalid limit", query: "?limit=0", status: http.StatusBadRequest},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			code, rows, body := getRatingHistory(t, h, tc.query)
			if code != tc.status {
				t.Fatalf("status %d body %s", code, body)
			}
			if tc.status != http.StatusOK {
				if !strings.Contains(body, "invalid limit") {
					t.Fatalf("body %s", body)
				}
				return
			}
			if len(rows) != len(tc.wantIDs) {
				t.Fatalf("len %d want %d (%+v)", len(rows), len(tc.wantIDs), rows)
			}
			var prevAt int64
			for i, id := range tc.wantIDs {
				got, row := rows[i], want[id]
				if got.GameID != row.GameID || got.GameNumber != row.GameNumber || got.Bot != row.Bot || got.Result != row.Result || got.Rating != row.Rating || got.RD != row.RD {
					t.Fatalf("row %d = %+v want %+v", i, got, row)
				}
				if got.PlayedAt <= 0 || (i > 0 && got.PlayedAt < prevAt) {
					t.Fatalf("playedAt %d after %d", got.PlayedAt, prevAt)
				}
				prevAt = got.PlayedAt
			}
		})
	}

	assertLegacyIntact(t, database)
	human, err = database.GetRating(rating.HumanID)
	if err != nil {
		t.Fatal(err)
	}
	if human.Games != 10 || human.Wins != 4 || human.Losses != 6 {
		t.Fatalf("human record after three games: %+v", human)
	}
}

func TestAppendRatingHistorySameSessionId(t *testing.T) {
	database := db.OpenTest(t)
	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Errorf("close db: %v", err)
		}
	})

	const sessionID = "match-session"
	first := db.RatingHistory{GameID: sessionID, GameNumber: 1, PlayedAt: 1700000001, Bot: "basic", Result: "win", Rating: 1510, RD: 300}
	second := db.RatingHistory{GameID: sessionID, GameNumber: 2, PlayedAt: 1700000002, Bot: "basic", Result: "loss", Rating: 1495, RD: 280}
	if err := database.AppendRatingHistory(first); err != nil {
		t.Fatal(err)
	}
	if err := database.AppendRatingHistory(second); err != nil {
		t.Fatal(err)
	}
	got, err := database.ListHumanRatingHistory(10)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] != first || got[1] != second {
		t.Fatalf("got %+v", got)
	}
	if err := database.AppendRatingHistory(first); err == nil || !strings.Contains(strings.ToLower(err.Error()), "duplicate key") {
		t.Fatalf("duplicate (game_id, game_number): %v", err)
	}
}

func TestRatingHistoryMatchKeyMigration(t *testing.T) {
	url := db.CreateEmptyURL(t)
	seedLegacyRatingHistory(t, url)

	database, err := db.Open(url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Errorf("close db: %v", err)
		}
	})

	kept, err := database.ListHumanRatingHistory(10)
	if err != nil {
		t.Fatal(err)
	}
	if len(kept) != 1 || kept[0].GameID != "sess-1" || kept[0].GameNumber != 1 || kept[0].Rating != 1510 {
		t.Fatalf("migrated row %+v", kept)
	}
	next := db.RatingHistory{GameID: "sess-1", GameNumber: 2, PlayedAt: 1700000100, Bot: "basic", Result: "loss", Rating: 1490, RD: 290}
	if err := database.AppendRatingHistory(next); err != nil {
		t.Fatal(err)
	}
	got, err := database.ListHumanRatingHistory(10)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].GameNumber != 1 || got[1] != next {
		t.Fatalf("after second game %+v", got)
	}
}

func seedLegacyRatingHistory(t *testing.T, url string) {
	t.Helper()
	sqlDB, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	if _, err = sqlDB.Exec(`
CREATE TABLE rating_history (
  id BIGINT GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY,
  game_id TEXT NOT NULL UNIQUE,
  played_at BIGINT NOT NULL,
  bot TEXT NOT NULL,
  result TEXT NOT NULL,
  rating DOUBLE PRECISION NOT NULL,
  rd DOUBLE PRECISION NOT NULL
)`); err != nil {
		t.Fatal(err)
	}
	if _, err = sqlDB.Exec(`
INSERT INTO rating_history (game_id, played_at, bot, result, rating, rd)
VALUES ('sess-1', 1700000000, 'basic', 'win', 1510, 300)`); err != nil {
		t.Fatal(err)
	}
}

func seedOldSchema(t *testing.T, url string) {
	t.Helper()
	sqlDB, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()

	blob, err := gamelog.Encode(gamelog.Header{
		Version:  gamelog.VersionV4,
		First:    gamelog.SideWhite,
		BotLevel: 2,
		OpenW:    6,
		OpenB:    5,
	}, []gamelog.Event{{Kind: gamelog.KindEnd, Winner: gamelog.SideBlack}})
	if err != nil {
		t.Fatal(err)
	}
	for _, stmt := range []string{
		`CREATE TABLE game (
  id TEXT PRIMARY KEY,
  created_at BIGINT NOT NULL,
  ended_at BIGINT,
  status TEXT NOT NULL,
  bot_name TEXT NOT NULL,
  bot_level INTEGER NOT NULL,
  first_side INTEGER NOT NULL,
  winner INTEGER NOT NULL DEFAULT 0,
  open_w INTEGER NOT NULL,
  open_b INTEGER NOT NULL,
  ply_count INTEGER NOT NULL DEFAULT 0,
  equity DOUBLE PRECISION NOT NULL DEFAULT 0,
  format INTEGER NOT NULL DEFAULT 1,
  moves BYTEA NOT NULL,
  result TEXT NOT NULL DEFAULT ''
)`,
		`CREATE TABLE rating (
  id TEXT PRIMARY KEY,
  kind TEXT NOT NULL,
  name TEXT NOT NULL,
  bot_level INTEGER NOT NULL DEFAULT 0,
  rating DOUBLE PRECISION NOT NULL,
  rd DOUBLE PRECISION NOT NULL,
  volatility DOUBLE PRECISION NOT NULL,
  games INTEGER NOT NULL DEFAULT 0,
  wins INTEGER NOT NULL DEFAULT 0,
  losses INTEGER NOT NULL DEFAULT 0,
  updated_at BIGINT NOT NULL
)`,
		`CREATE TABLE pair_stats (
  player_a TEXT NOT NULL,
  player_b TEXT NOT NULL,
  games INTEGER NOT NULL DEFAULT 0,
  a_wins INTEGER NOT NULL DEFAULT 0,
  b_wins INTEGER NOT NULL DEFAULT 0,
  last_at BIGINT NOT NULL DEFAULT 0,
  PRIMARY KEY (player_a, player_b)
)`,
		`CREATE TABLE rating_match (
  id BIGINT GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY,
  played_at BIGINT NOT NULL,
  white_id TEXT NOT NULL,
  black_id TEXT NOT NULL,
  winner TEXT NOT NULL,
  source TEXT NOT NULL,
  white_rating DOUBLE PRECISION NOT NULL,
  black_rating DOUBLE PRECISION NOT NULL,
  white_rd DOUBLE PRECISION NOT NULL,
  black_rd DOUBLE PRECISION NOT NULL
)`,
	} {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatal(err)
		}
	}
	_, err = sqlDB.Exec(`
INSERT INTO game (id, created_at, ended_at, status, bot_name, bot_level, first_side, winner, open_w, open_b, ply_count, equity, format, moves, result)
VALUES ('legacy-game', 1700000000, 1700000100, 'finished', 'Legacy Bot', 2, 1, 2, 6, 5, 4, 1.25, 1, $1, 'resigned')`, blob)
	if err != nil {
		t.Fatal(err)
	}
	_, err = sqlDB.Exec(`
INSERT INTO rating (id, kind, name, bot_level, rating, rd, volatility, games, wins, losses, updated_at)
VALUES ('human', 'human', 'You', 0, 1620.5, 210.25, 0.06, 7, 4, 3, 1700000100),
       ('bot:random', 'bot', '1. Random', 1, 733.5, 77, 0.06, 11, 6, 5, 1700000100)`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = sqlDB.Exec(`
INSERT INTO pair_stats (player_a, player_b, games, a_wins, b_wins, last_at)
VALUES ('bot:random', 'human', 7, 3, 4, 1700000100)`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = sqlDB.Exec(`
INSERT INTO rating_match (played_at, white_id, black_id, winner, source, white_rating, black_rating, white_rd, black_rd)
VALUES (1700000200, 'human', 'bot:random', 'white', 'human', 1600, 700, 300, 80)`)
	if err != nil {
		t.Fatal(err)
	}
	var n int
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = current_schema() AND table_name = 'rating_history'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatal("seed database already has rating_history")
	}
}

func assertLegacyIntact(t *testing.T, database *db.DB) {
	t.Helper()
	g, err := database.GetGame("legacy-game")
	if err != nil {
		t.Fatal(err)
	}
	if g.BotName != "Legacy Bot" || g.Equity != 1.25 || g.Status != "finished" || g.Winner != "black" || g.Result != "resigned" || g.PlyCount != 4 || g.CreatedAt != 1700000000 || g.EndedAt == nil || *g.EndedAt != 1700000100 || g.BotLevel != 2 || g.OpenW != 6 || g.OpenB != 5 {
		t.Fatalf("legacy game changed: %+v", g)
	}
	bot, err := database.GetRating("bot:random")
	if err != nil {
		t.Fatal(err)
	}
	if bot.Rating != 733.5 || bot.RD != 77 || bot.Games != 11 || bot.Wins != 6 || bot.Losses != 5 {
		t.Fatalf("bot:random changed: %+v", bot)
	}
	pairs, err := database.ListPairStats(false)
	if err != nil {
		t.Fatal(err)
	}
	var pairOK bool
	for _, p := range pairs {
		if p.PlayerA == "bot:random" && p.PlayerB == "human" && p.Games == 7 && p.AWins == 3 && p.BWins == 4 && p.LastAt == 1700000100 {
			pairOK = true
		}
	}
	if !pairOK {
		t.Fatalf("pair_stats changed: %+v", pairs)
	}
	matches, err := database.ListRecentMatches(20)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range matches {
		if m.PlayedAt == 1700000200 && m.WhiteID == "human" && m.BlackID == "bot:random" && m.Winner == "white" && m.Source == "human" && m.WhiteRating == 1600 && m.BlackRating == 700 && m.WhiteRD == 300 && m.BlackRD == 80 {
			return
		}
	}
	t.Fatalf("rating_match missing: %+v", matches)
}

func resignQuiet(t *testing.T, store *game.Store, diff bg.Difficulty) string {
	t.Helper()
	board := bg.NewStartingBoard()
	board.Turn = bg.White
	board.SetDice(3, 1)
	sess, err := store.LoadXGID(bg.EncodeXGID(&board), diff, bg.White, bg.StyleStandard)
	if err != nil {
		t.Fatal(err)
	}
	if sess.GameOver {
		t.Fatal("quiet position finished during load")
	}
	out, err := store.Resign(sess.ID, 1)
	if err != nil {
		t.Fatal(err)
	}
	return out.ID
}

func getRatingHistory(t *testing.T, h http.Handler, query string) (int, []db.RatingHistory, string) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/ratings/human/history"+query, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var rows []db.RatingHistory
	if rec.Code == http.StatusOK {
		if err := json.Unmarshal(rec.Body.Bytes(), &rows); err != nil {
			t.Fatalf("decode: %v body=%s", err, rec.Body.String())
		}
	}
	return rec.Code, rows, rec.Body.String()
}
