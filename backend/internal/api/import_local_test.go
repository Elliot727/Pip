package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Elliot727/pip-backend/internal/auth"
	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/game"
	"github.com/Elliot727/pip-backend/internal/gamelog"
	"github.com/Elliot727/pip-backend/internal/rating"
)

func TestImportLocalRequiresAuth(t *testing.T) {
	_, h := newHandler(t)
	rec := doJSON(t, h, http.MethodPost, "/api/auth/import-local", nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("anon import %d %s", rec.Code, rec.Body.String())
	}
}

func TestImportLocalClaimsPreaccountRowsOnce(t *testing.T) {
	database := db.OpenTest(t)
	h := New(game.NewStore(database)).Handler()

	now := time.Unix(1_700_000_200, 0).UTC()
	header := gamelog.Header{Version: gamelog.VersionV6, First: gamelog.SideWhite, OpenW: 3, OpenB: 1, HumanSide: gamelog.SideWhite}
	end := []gamelog.Event{{Kind: gamelog.KindEnd, Winner: gamelog.SideWhite}}
	if err := database.UpsertGame("api-local", now, "Basic", header, end, "finished", gamelog.SideWhite, 0, "", ""); err != nil {
		t.Fatal(err)
	}
	if err := database.AppendRatingHistory(db.RatingHistory{
		GameID: "api-local", PlayedAt: now.Unix(), Bot: "basic", Result: "win", Rating: 1512, RD: 290,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Exec(`
INSERT INTO quiz_attempt (player_id, played_at, xgid, dice, move, equity_loss, rating_before, rating_after)
VALUES ('human', ?, 'XGID', '3-1', '8/5 6/5', 0, 1500, 1501)`, now.Unix()); err != nil {
		t.Fatal(err)
	}
	beforeHuman, err := database.GetRating(rating.HumanID)
	if err != nil {
		t.Fatal(err)
	}

	signup := doJSON(t, h, http.MethodPost, "/api/auth/signup", map[string]any{
		"handle":   "importer",
		"password": "password10",
	})
	if signup.Code != http.StatusCreated {
		t.Fatalf("signup %d %s", signup.Code, signup.Body.String())
	}
	tok := mustCookie(t, signup, auth.CookieName)

	first := doJSONCookie(t, h, http.MethodPost, "/api/auth/import-local", nil, tok)
	if first.Code != http.StatusOK {
		t.Fatalf("import %d %s", first.Code, first.Body.String())
	}
	var got localImportResponse
	decodeJSON(t, first, &got)
	if got.AlreadyImported || got.Games != 1 || got.RatingHistory != 1 || got.QuizAttempts != 1 || got.ClaimedAt == 0 {
		t.Fatalf("import %+v", got)
	}

	hist := httptest.NewRecorder()
	h.ServeHTTP(hist, httptest.NewRequest(http.MethodGet, "/api/v1/history", nil))
	if hist.Code != http.StatusOK {
		t.Fatalf("history %d %s", hist.Code, hist.Body.String())
	}
	var listed historyListResponse
	if err := json.Unmarshal(hist.Body.Bytes(), &listed); err != nil {
		t.Fatal(err)
	}
	if len(listed.Games) != 1 || listed.Games[0].ID != "api-local" {
		t.Fatalf("history after import %+v", listed.Games)
	}

	afterHuman, err := database.GetRating(rating.HumanID)
	if err != nil {
		t.Fatal(err)
	}
	if afterHuman.Rating != beforeHuman.Rating || afterHuman.Games != beforeHuman.Games {
		t.Fatalf("online/local human rating changed: %+v -> %+v", beforeHuman, afterHuman)
	}

	again := doJSONCookie(t, h, http.MethodPost, "/api/auth/import-local", nil, tok)
	if again.Code != http.StatusOK {
		t.Fatalf("retry %d %s", again.Code, again.Body.String())
	}
	var retry localImportResponse
	decodeJSON(t, again, &retry)
	if !retry.AlreadyImported || retry.Games != got.Games || retry.QuizAttempts != got.QuizAttempts {
		t.Fatalf("retry %+v first %+v", retry, got)
	}
	var n int
	if err := database.QueryRow(`SELECT COUNT(*) FROM game`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("duplicated games n=%d err %v", n, err)
	}

	other := doJSON(t, h, http.MethodPost, "/api/auth/signup", map[string]any{
		"handle":   "otheruser",
		"password": "password10",
	})
	if other.Code != http.StatusCreated {
		t.Fatalf("other signup %d %s", other.Code, other.Body.String())
	}
	tok2 := mustCookie(t, other, auth.CookieName)
	conflict := doJSONCookie(t, h, http.MethodPost, "/api/auth/import-local", nil, tok2)
	if conflict.Code != http.StatusConflict {
		t.Fatalf("second account %d %s", conflict.Code, conflict.Body.String())
	}
}

func TestImportLocalUnsignedPlayStillWorks(t *testing.T) {
	_, h := newHandler(t)
	start := doJSON(t, h, http.MethodPost, "/api/v1/game/start", map[string]any{
		"difficulty": "random",
		"seed":       int64(1),
	})
	if start.Code != http.StatusOK {
		t.Fatalf("start %d %s", start.Code, start.Body.String())
	}
	hist := httptest.NewRecorder()
	h.ServeHTTP(hist, httptest.NewRequest(http.MethodGet, "/api/v1/history", nil))
	if hist.Code != http.StatusOK {
		t.Fatalf("history %d %s", hist.Code, hist.Body.String())
	}
	ratings := httptest.NewRecorder()
	h.ServeHTTP(ratings, httptest.NewRequest(http.MethodGet, "/api/v1/ratings", nil))
	if ratings.Code != http.StatusOK {
		t.Fatalf("ratings %d %s", ratings.Code, ratings.Body.String())
	}
}
