package rating

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
)

func TestLadderCalibratedCoversEveryRung(t *testing.T) {
	ids := bg.DifficultyIDs()
	if len(ids) != 14 {
		t.Fatalf("ladder ids %d, want 14", len(ids))
	}
	if len(embeddedLadder.Bots) != len(ids) {
		t.Fatalf("calibrated bots %d, want %d ladder ids", len(embeddedLadder.Bots), len(ids))
	}
	var prev float64
	for i, id := range ids {
		if _, ok := embeddedLadder.Bots[id]; !ok {
			t.Fatalf("ladder_calibrated.json missing %q", id)
		}
		got := SeedRating(BotID(mustDiff(t, id)))
		// Narrow/standard/wide are beam width, not eval. The only strength
		// split is 0-ply basic vs aggressive (IDEA.md); ratings must still
		// be non-decreasing along bot_levels.go.
		if i > 0 && got.R < prev {
			t.Errorf("%s rating %.1f < previous %.1f", id, got.R, prev)
		}
		prev = got.R
	}
}

func TestWritePriorsRoundTrip(t *testing.T) {
	database := db.OpenTest(t)
	t.Cleanup(func() { _ = database.Close() })

	path := filepath.Join(t.TempDir(), "priors.json")
	if err := ExportLadderPriors(database, path, "cubeless money, n=150"); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	got, err := ParseLadderPriors(raw)
	if err != nil {
		t.Fatal(err)
	}
	players, err := database.ListRatings()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range players {
		if p.Kind != "bot" {
			continue
		}
		d, ok := DiffFromBotID(p.ID)
		if !ok {
			t.Fatalf("bot id %s", p.ID)
		}
		row, ok := got.Bots[d.String()]
		if !ok {
			t.Fatalf("exported JSON missing %s", d.String())
		}
		if row.Rating != p.Rating || row.RD != p.RD || row.Vol != p.Volatility || row.Games != p.Games {
			t.Fatalf("%s json %+v db rating=%v rd=%v vol=%v games=%d",
				d.String(), row, p.Rating, p.RD, p.Volatility, p.Games)
		}
	}
}

func TestFreshDBUsesCalibratedPriors(t *testing.T) {
	database := db.OpenTest(t)
	t.Cleanup(func() { _ = database.Close() })

	for _, id := range bg.DifficultyIDs() {
		want := SeedRating(BotID(mustDiff(t, id)))
		got, err := database.GetRating(BotID(mustDiff(t, id)))
		if err != nil {
			t.Fatal(err)
		}
		if got.Rating != want.R || got.RD != want.RD || got.Volatility != want.Vol {
			t.Fatalf("%s db %+v, want r=%.1f rd=%.1f vol=%.2f", id, got, want.R, want.RD, want.Vol)
		}
	}
}

func TestExistingDBKeepsRatings(t *testing.T) {
	database := db.OpenTest(t)
	t.Cleanup(func() { _ = database.Close() })
	if err := database.SetRating(BotID(bg.DiffBasic0), 1111.1, 12.5, 0.05, true); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Exec(`UPDATE rating SET games=9, wins=4, losses=5, updated_at=1700000000 WHERE id=?`, BotID(bg.DiffBasic0)); err != nil {
		t.Fatal(err)
	}

	got, err := database.GetRating(BotID(bg.DiffBasic0))
	if err != nil {
		t.Fatal(err)
	}
	if got.Rating != 1111.1 || got.RD != 12.5 || got.Volatility != 0.05 || got.Games != 9 {
		t.Fatalf("existing row changed: %+v", got)
	}
}

func mustDiff(t *testing.T, id string) bg.Difficulty {
	t.Helper()
	d, err := bg.ParseDifficulty(id)
	if err != nil {
		t.Fatal(err)
	}
	return d
}
