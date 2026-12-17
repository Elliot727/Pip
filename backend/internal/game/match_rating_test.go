package game

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/rating"
)

func TestSevenPointMatchOneGlickoPeriod(t *testing.T) {
	database, err := db.Open(filepath.Join(t.TempDir(), "pip.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Errorf("close db: %v", err)
		}
	})

	human, err := database.GetRating(rating.HumanID)
	if err != nil {
		t.Fatal(err)
	}
	botID := rating.BotID(bg.DiffRandom)
	bot, err := database.GetRating(botID)
	if err != nil {
		t.Fatal(err)
	}
	wR := rating.Rating{R: human.Rating, RD: human.RD, Vol: human.Volatility}
	bR := rating.Rating{R: bot.Rating, RD: bot.RD, Vol: bot.Volatility}
	want := wR.Update([]rating.Result{{Opp: bR, S: 1}, {Opp: bR, S: 1}})
	oneGame := wR.UpdateOne(bR, 1)

	store := NewStore(database)
	sess := &Session{
		ID:          "m7",
		Created:     time.Now(),
		Diff:        bg.DiffRandom,
		bot:         bg.Bot{Diff: bg.DiffRandom},
		BotName:     bg.Bot{Diff: bg.DiffRandom}.Name(),
		MatchLength: 7,
		GameNumber:  1,
		Winner:      bg.White.String(),
		Points:      6,
		GameOver:    true,
		Board:       bg.NewStartingBoard(),
		rng:         newDiceRNG(1),
	}
	store.mu.Lock()
	store.byID[sess.ID] = sess
	store.endGameLocked(sess)
	store.mu.Unlock()

	if sess.MatchOver || sess.ScoreWhite != 6 || sess.ScoreBlack != 0 || len(sess.matchWinners) != 1 {
		t.Fatalf("after game 1: over=%v score %d-%d winners %v", sess.MatchOver, sess.ScoreWhite, sess.ScoreBlack, sess.matchWinners)
	}
	mid, err := database.ListHumanRatingHistory(10)
	if err != nil {
		t.Fatal(err)
	}
	if len(mid) != 0 {
		t.Fatalf("rated before the match ended: %+v", mid)
	}
	still, err := database.GetRating(rating.HumanID)
	if err != nil {
		t.Fatal(err)
	}
	if still.Games != 0 {
		t.Fatalf("human games after first match game: %d", still.Games)
	}

	store.mu.Lock()
	sess.Winner = bg.White.String()
	sess.Points = 1
	sess.GameOver = true
	store.endGameLocked(sess)
	store.mu.Unlock()

	if !sess.MatchOver || sess.ScoreWhite != 7 {
		t.Fatalf("match should be over 7-0, got over=%v %d-%d", sess.MatchOver, sess.ScoreWhite, sess.ScoreBlack)
	}
	hist, err := database.ListHumanRatingHistory(10)
	if err != nil {
		t.Fatal(err)
	}
	if len(hist) != 1 || hist[0].GameID != sess.ID || hist[0].Result != "win" {
		t.Fatalf("want one match history row, got %+v", hist)
	}
	after, err := database.GetRating(rating.HumanID)
	if err != nil {
		t.Fatal(err)
	}
	if after.Games != 1 || after.Wins != 1 {
		t.Fatalf("one match on the ladder, got games=%d wins=%d", after.Games, after.Wins)
	}
	if after.Rating != want.R || after.RD != want.RD {
		t.Fatalf("rating %.6f/%.6f want period %.6f/%.6f (single last game would be %.6f)",
			after.Rating, after.RD, want.R, want.RD, oneGame.R)
	}
	if after.Rating == oneGame.R {
		t.Fatal("Crawford 1-pointer was rated as the whole period")
	}

	got, err := database.GetMatch(sess.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Length != 7 || got.ScoreWhite != 7 || got.ScoreBlack != 0 || got.Status != "finished" || got.Winner != 1 {
		t.Fatalf("match row %+v", got)
	}
	games, _, err := database.ListGames(db.HistoryQuery{MatchID: sess.ID, Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(games) != 1 || games[0].Match == nil || games[0].Match.ID != sess.ID || games[0].Match.Length != 7 {
		t.Fatalf("history match %+v", games)
	}
}
