package mat

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
)

func testdata(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "api", "testdata", "imports", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestParseSample(t *testing.T) {
	f, err := Parse(testdata(t, "sample.mat"))
	if err != nil {
		t.Fatal(err)
	}
	if f.MatchLength != 1 || len(f.Games) != 2 {
		t.Fatalf("match %+v games %d", f.MatchLength, len(f.Games))
	}
	g := f.Games[0]
	if g.WhiteName != "White" || g.BlackName != "Black" {
		t.Fatalf("names %q %q", g.WhiteName, g.BlackName)
	}
	var kinds []int
	for _, p := range g.Plies {
		kinds = append(kinds, p.Kind)
	}
	if len(kinds) < 6 {
		t.Fatalf("plies %+v", g.Plies)
	}
	if kinds[0] != ActPlay || kinds[1] != ActPlay {
		t.Fatalf("opening kinds %v", kinds)
	}
	foundCube := false
	for _, p := range g.Plies {
		if p.Kind == ActDouble || p.Kind == ActTake {
			foundCube = true
		}
	}
	if !foundCube {
		t.Fatal("sample should include a skipped cube action")
	}
	first := g.Plies[0]
	if first.Side != bg.White || first.D1 != 3 || first.D2 != 1 {
		t.Fatalf("first %+v", first)
	}
	if len(first.Hops) != 2 || first.Hops[0] != (bg.Play{From: 8, To: 5}) {
		t.Fatalf("hops %+v", first.Hops)
	}
}

func TestParseMalformedStillParsesSyntax(t *testing.T) {
	f, err := Parse(testdata(t, "malformed.mat"))
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Games) != 1 || f.Games[0].Plies[0].Hops[0] != (bg.Play{From: 8, To: 2}) {
		t.Fatalf("got %+v", f.Games)
	}
}

func TestParseBlackHops(t *testing.T) {
	text := `
 1 point match

 Game 1
 White : 0                           Black : 0
  1) 31: 8/5 6/5                     42: 8/4 6/4
  2)  Wins 1 point
`
	f, err := Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	black := f.Games[0].Plies[1]
	if black.Side != bg.Black {
		t.Fatalf("side %v", black.Side)
	}
	want := []bg.Play{{From: 17, To: 21}, {From: 19, To: 21}}
	if len(black.Hops) != 2 || black.Hops[0] != want[0] || black.Hops[1] != want[1] {
		t.Fatalf("hops %+v want %+v", black.Hops, want)
	}
}

func TestParseCubeAndCannotMove(t *testing.T) {
	text := `
 1 point match

 Game 1
 A : 0                               B : 0
  1) 31: 8/5 6/5                     Doubles => 2
     Takes
  2) 11: Cannot Move                 65: 24/18 13/8
  3)                                 Wins 1 point
`
	f, err := Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	kinds := make([]int, 0, len(f.Games[0].Plies))
	for _, p := range f.Games[0].Plies {
		kinds = append(kinds, p.Kind)
	}
	if kinds[1] != ActDouble || kinds[2] != ActTake || kinds[3] != ActPass || kinds[5] != ActWin {
		t.Fatalf("kinds %v", kinds)
	}
	if f.Games[0].Plies[5].Side != bg.Black {
		t.Fatalf("win side %v", f.Games[0].Plies[5].Side)
	}
}

func TestParseRejectsGarbage(t *testing.T) {
	_, err := Parse("hello world")
	if err == nil || !strings.Contains(err.Error(), "line") {
		t.Fatalf("got %v", err)
	}
}

func TestParseEmpty(t *testing.T) {
	if _, err := Parse(""); err == nil || !strings.Contains(err.Error(), "no games") {
		t.Fatalf("got %v", err)
	}
}

func TestParseCompoundAndHit(t *testing.T) {
	f, err := Parse(`
 1 point match

 Game 1
 White : 0                           Black : 0
  1) 65: 24/18*/13                   31: 8/5 6/5
  2)  Wins 1 point
`)
	if err != nil {
		t.Fatal(err)
	}
	h := f.Games[0].Plies[0].Hops
	if len(h) != 2 || h[0] != (bg.Play{From: 24, To: 18}) || h[1] != (bg.Play{From: 18, To: 13}) {
		t.Fatalf("hops %+v", h)
	}
}

func TestParseDoublesMultiplier(t *testing.T) {
	f, err := Parse(`
 1 point match

 Game 1
 White : 0                           Black : 0
  1) 66: 13/7(2) 8/2 6/off           31: 8/5 6/5
  2)  Wins 1 point
`)
	if err != nil {
		t.Fatal(err)
	}
	h := f.Games[0].Plies[0].Hops
	if len(h) != 4 || h[0] != (bg.Play{From: 13, To: 7}) || h[1] != (bg.Play{From: 13, To: 7}) || h[3] != (bg.Play{From: 6, To: 0}) {
		t.Fatalf("hops %+v", h)
	}
}
