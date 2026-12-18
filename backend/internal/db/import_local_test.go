package db_test

import (
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/gamelog"
	"github.com/Elliot727/pip-backend/internal/rating"
)

func TestClaimPreaccountLocalIdempotentAndLeavesOnlineRating(t *testing.T) {
	database := db.OpenTest(t)
	t.Cleanup(func() { _ = database.Close() })

	now := time.Unix(1_700_000_000, 0).UTC()
	header := gamelog.Header{Version: gamelog.VersionV6, First: gamelog.SideWhite, OpenW: 3, OpenB: 1, HumanSide: gamelog.SideWhite}
	end := []gamelog.Event{{Kind: gamelog.KindEnd, Winner: gamelog.SideWhite}}
	if err := database.UpsertGame("local-game", now, "Basic", header, end, "finished", gamelog.SideWhite, 0.2, "", ""); err != nil {
		t.Fatal(err)
	}
	if err := database.UpsertMatch(db.MatchRecord{
		ID: "local-match", CreatedAt: now.Unix(), BotName: "Basic", BotLevel: 2,
		Length: 7, ScoreWhite: 1, ScoreBlack: 0, Status: "playing",
	}); err != nil {
		t.Fatal(err)
	}
	if err := database.LinkGameMatch("local-game", "local-match", 1); err != nil {
		t.Fatal(err)
	}
	if err := database.AppendRatingHistory(db.RatingHistory{
		GameID: "local-game", GameNumber: 1, PlayedAt: now.Unix(), Bot: "basic", Result: "win", Rating: 1510, RD: 300,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Exec(`
INSERT INTO quiz_attempt (player_id, played_at, xgid, dice, move, equity_loss, rating_before, rating_after)
VALUES ('human', ?, 'XGID', '3-1', '8/5 6/5', 0.01, 1500, 1502)`, now.Unix()); err != nil {
		t.Fatal(err)
	}

	beforeHuman, err := database.GetRating(rating.HumanID)
	if err != nil {
		t.Fatal(err)
	}
	beforeQuiz, err := database.QuizRating(rating.HumanID)
	if err != nil {
		t.Fatal(err)
	}

	acct, err := database.CreateAccount("maya", "", "hash-hash-hash", now)
	if err != nil {
		t.Fatal(err)
	}
	first, err := database.ClaimPreaccountLocal(acct.ID, now)
	if err != nil {
		t.Fatal(err)
	}
	if first.AlreadyImported || first.Games != 1 || first.Matches != 1 || first.RatingHistory != 1 || first.QuizAttempts != 1 {
		t.Fatalf("first claim %+v", first)
	}

	games, _, err := database.ListGames(db.HistoryQuery{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(games) != 1 || games[0].ID != "local-game" {
		t.Fatalf("history missing imported game: %+v", games)
	}
	history, err := database.ListHumanRatingHistory(10)
	if err != nil {
		t.Fatal(err)
	}
	if len(history) != 1 || history[0].GameID != "local-game" {
		t.Fatalf("rating history %+v", history)
	}
	attempts, err := database.ListQuizAttempts(rating.HumanID)
	if err != nil {
		t.Fatal(err)
	}
	if len(attempts) != 1 {
		t.Fatalf("quiz attempts %d", len(attempts))
	}
	assertOwner(t, database, "game", "id", "local-game", acct.ID)
	assertOwner(t, database, `"match"`, "id", "local-match", acct.ID)
	assertOwner(t, database, "rating_history", "game_id", "local-game", acct.ID)
	assertOwner(t, database, "quiz_attempt", "player_id", "human", acct.ID)

	afterHuman, err := database.GetRating(rating.HumanID)
	if err != nil {
		t.Fatal(err)
	}
	if afterHuman.Rating != beforeHuman.Rating || afterHuman.Games != beforeHuman.Games || afterHuman.Wins != beforeHuman.Wins {
		t.Fatalf("human rating changed: before %+v after %+v", beforeHuman, afterHuman)
	}
	afterQuiz, err := database.QuizRating(rating.HumanID)
	if err != nil {
		t.Fatal(err)
	}
	if afterQuiz != beforeQuiz {
		t.Fatalf("quiz rating %v -> %v", beforeQuiz, afterQuiz)
	}

	second, err := database.ClaimPreaccountLocal(acct.ID, now.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if !second.AlreadyImported || second.Games != first.Games || second.Matches != first.Matches ||
		second.RatingHistory != first.RatingHistory || second.QuizAttempts != first.QuizAttempts {
		t.Fatalf("retry %+v want %+v", second, first)
	}
	var gameCount, attemptCount int
	if err := database.QueryRow(`SELECT COUNT(*) FROM game`).Scan(&gameCount); err != nil {
		t.Fatal(err)
	}
	if err := database.QueryRow(`SELECT COUNT(*) FROM quiz_attempt`).Scan(&attemptCount); err != nil {
		t.Fatal(err)
	}
	if gameCount != 1 || attemptCount != 1 {
		t.Fatalf("duplicated rows games=%d attempts=%d", gameCount, attemptCount)
	}

	if err := database.UpsertGame("later-local", now.Add(time.Minute), "Basic", header, end, "finished", gamelog.SideWhite, 0, "", ""); err != nil {
		t.Fatal(err)
	}
	retry, err := database.ClaimPreaccountLocal(acct.ID, now.Add(2*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if !retry.AlreadyImported || retry.Games != 1 {
		t.Fatalf("claimed later unsigned play: %+v", retry)
	}
	assertOwnerNull(t, database, "later-local")

	other, err := database.CreateAccount("nico", "", "hash-hash-hash", now)
	if err != nil {
		t.Fatal(err)
	}
	_, err = database.ClaimPreaccountLocal(other.ID, now)
	if !errors.Is(err, db.ErrLocalImportTaken) {
		t.Fatalf("other account err %v, want ErrLocalImportTaken", err)
	}
	assertOwner(t, database, "game", "id", "local-game", acct.ID)
}

func TestUnsignedLocalPlayUnchangedWithoutClaim(t *testing.T) {
	database := db.OpenTest(t)
	t.Cleanup(func() { _ = database.Close() })

	now := time.Unix(1_700_000_100, 0).UTC()
	header := gamelog.Header{Version: gamelog.VersionV6, First: gamelog.SideWhite, OpenW: 3, OpenB: 1, HumanSide: gamelog.SideWhite}
	end := []gamelog.Event{{Kind: gamelog.KindEnd, Winner: gamelog.SideWhite}}
	if err := database.UpsertGame("anon-game", now, "Basic", header, end, "finished", gamelog.SideWhite, 0, "", ""); err != nil {
		t.Fatal(err)
	}
	if err := database.AppendRatingHistory(db.RatingHistory{
		GameID: "anon-game", PlayedAt: now.Unix(), Bot: "basic", Result: "win", Rating: 1505, RD: 340,
	}); err != nil {
		t.Fatal(err)
	}

	games, _, err := database.ListGames(db.HistoryQuery{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(games) != 1 || games[0].ID != "anon-game" || games[0].BotName != "Basic" {
		t.Fatalf("unsigned history %+v", games)
	}
	assertOwnerNull(t, database, "anon-game")
	history, err := database.ListHumanRatingHistory(10)
	if err != nil {
		t.Fatal(err)
	}
	if len(history) != 1 || history[0].GameID != "anon-game" {
		t.Fatalf("unsigned rating history %+v", history)
	}
}

func assertOwner(t *testing.T, database *db.DB, table, keyCol, key, want string) {
	t.Helper()
	var got sql.NullString
	if err := database.QueryRow(`SELECT account_id FROM `+table+` WHERE `+keyCol+`=?`, key).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if !got.Valid || got.String != want {
		t.Fatalf("%s.%s=%s account_id %v, want %s", table, keyCol, key, got, want)
	}
}

func assertOwnerNull(t *testing.T, database *db.DB, gameID string) {
	t.Helper()
	var got sql.NullString
	if err := database.QueryRow(`SELECT account_id FROM game WHERE id=?`, gameID).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if got.Valid {
		t.Fatalf("game %s account_id %q, want null", gameID, got.String)
	}
}
