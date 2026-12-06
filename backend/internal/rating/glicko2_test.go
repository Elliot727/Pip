package rating

import (
	"math"
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
)

func TestGlicko2ExamplePaperish(t *testing.T) {
	// Sanity: stronger player beats weaker → rating up, RD down
	strong := Rating{R: 1600, RD: 100, Vol: 0.06}
	weak := Rating{R: 1400, RD: 100, Vol: 0.06}
	s2 := strong.UpdateOne(weak, 1)
	w2 := weak.UpdateOne(strong, 0)
	if s2.R <= strong.R {
		t.Fatalf("winner should gain rating: %.1f → %.1f", strong.R, s2.R)
	}
	if w2.R >= weak.R {
		t.Fatalf("loser should lose rating: %.1f → %.1f", weak.R, w2.R)
	}
	if s2.RD >= strong.RD {
		t.Fatalf("RD should shrink after a game: %.1f → %.1f", strong.RD, s2.RD)
	}
}

func TestIdleUpdateIncreasesRD(t *testing.T) {
	r := Rating{R: 2500, RD: 80, Vol: 0.06}
	next := r.Update(nil)
	if next.R != r.R {
		t.Fatalf("idle update must keep rating: %.1f → %.1f", r.R, next.R)
	}
	if next.Vol != r.Vol {
		t.Fatalf("idle update must keep volatility: %.4f → %.4f", r.Vol, next.Vol)
	}
	if next.RD <= r.RD {
		t.Fatalf("idle update must increase RD: %.1f → %.1f", r.RD, next.RD)
	}
	capped := Rating{R: 1500, RD: DefaultRD, Vol: 0.06}.Update(nil)
	if capped.RD > DefaultRD {
		t.Fatalf("RD cap %v, got %.1f", DefaultRD, capped.RD)
	}
}

func TestExpectedScoreSymmetric(t *testing.T) {
	a := Rating{R: 1500, RD: 50, Vol: 0.06}
	b := Rating{R: 1500, RD: 50, Vol: 0.06}
	e := ExpectedScore(a, b)
	if math.Abs(e-0.5) > 0.02 {
		t.Fatalf("equal ratings expected ~0.5 got %.3f", e)
	}
}

func TestBotIDs(t *testing.T) {
	if len(BotIDs()) != int(bg.DiffMax) {
		t.Fatalf("expected %d bots, got %d", bg.DiffMax, len(BotIDs()))
	}
}
