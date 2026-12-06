package rating

import (
	"path/filepath"
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
)

func TestApplyPeriodBatchesGames(t *testing.T) {
	database, err := db.Open(filepath.Join(t.TempDir(), "pip.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Errorf("close db: %v", err)
		}
	})

	human, err := database.GetRating(HumanID)
	if err != nil {
		t.Fatal(err)
	}
	botID := BotID(bg.DiffBasic0)
	bot, err := database.GetRating(botID)
	if err != nil {
		t.Fatal(err)
	}
	wR := Rating{R: human.Rating, RD: human.RD, Vol: human.Volatility}
	bR := Rating{R: bot.Rating, RD: bot.RD, Vol: bot.Volatility}
	batch := wR.Update([]Result{{Opp: bR, S: 1}, {Opp: bR, S: 1}})
	seq := wR.UpdateOne(bR, 1)
	seqBot := bR.UpdateOne(wR, 0)
	seq = seq.UpdateOne(seqBot, 1)
	if batch.R == seq.R {
		t.Fatal("batch period and two sequential games should differ")
	}

	if err := ApplyPeriod(database, HumanID, botID, []string{"white", "white"}, "human", true); err != nil {
		t.Fatal(err)
	}
	after, err := database.GetRating(HumanID)
	if err != nil {
		t.Fatal(err)
	}
	if after.Rating != batch.R || after.RD != batch.RD || after.Volatility != batch.Vol {
		t.Fatalf("period %+v want R=%.6f RD=%.6f vol=%.6f", after, batch.R, batch.RD, batch.Vol)
	}
	if after.Rating == seq.R {
		t.Fatalf("stored sequential UpdateOne %.6f, want period %.6f", after.Rating, batch.R)
	}
	if after.Games != 1 || after.Wins != 1 || after.Losses != 0 {
		t.Fatalf("match counted once, got games=%d wins=%d losses=%d", after.Games, after.Wins, after.Losses)
	}
	pairs, err := database.ListPairStats(false)
	if err != nil {
		t.Fatal(err)
	}
	if len(pairs) != 1 || pairs[0].Games != 1 || pairs[0].AWins+pairs[0].BWins != 1 {
		t.Fatalf("pair stats %+v", pairs)
	}
}

func TestApplyMatchEqualsSingleGamePeriod(t *testing.T) {
	database, err := db.Open(filepath.Join(t.TempDir(), "pip.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Errorf("close db: %v", err)
		}
	})
	botID := BotID(bg.DiffRandom)
	if err := ApplyMatch(database, HumanID, botID, "black", "human", true); err != nil {
		t.Fatal(err)
	}
	got, err := database.GetRating(HumanID)
	if err != nil {
		t.Fatal(err)
	}

	other, err := db.Open(filepath.Join(t.TempDir(), "other.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := other.Close(); err != nil {
			t.Errorf("close other: %v", err)
		}
	})
	if err := ApplyPeriod(other, HumanID, botID, []string{"black"}, "human", true); err != nil {
		t.Fatal(err)
	}
	want, err := other.GetRating(HumanID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Rating != want.Rating || got.RD != want.RD || got.Games != 1 || got.Losses != 1 {
		t.Fatalf("ApplyMatch %+v want %+v", got, want)
	}
}

func TestApplyPeriodRejectsEmpty(t *testing.T) {
	database, err := db.Open(filepath.Join(t.TempDir(), "pip.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Errorf("close db: %v", err)
		}
	})
	if err := ApplyPeriod(database, HumanID, BotID(bg.DiffBasic0), nil, "human", false); err == nil {
		t.Fatal("expected error")
	}
}
