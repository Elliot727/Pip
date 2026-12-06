package game

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Elliot727/pip-backend/internal/mat"
)

func TestReplayMATSample(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "api", "testdata", "imports", "sample.mat"))
	if err != nil {
		t.Fatal(err)
	}
	file, err := mat.Parse(string(raw))
	if err != nil {
		t.Fatal(err)
	}
	sess, err := replayMAT(file.Games[0])
	if err != nil {
		t.Fatal(err)
	}
	if sess.Source != ImportSource {
		t.Fatalf("source %q", sess.Source)
	}
	if sess.Winner != "white" {
		t.Fatalf("winner %q", sess.Winner)
	}
	if sess.LogHeader.BotLevel != 0 {
		t.Fatalf("bot level %d", sess.LogHeader.BotLevel)
	}
	graded := 0
	for _, e := range sess.LogEvents {
		if e.Decision && e.Side == 1 && len(e.Candidates) > 0 {
			graded++
		}
	}
	if graded == 0 {
		t.Fatalf("no graded white decisions: %+v", sess.LogEvents)
	}
}

func TestReplayMATIllegal(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "api", "testdata", "imports", "malformed.mat"))
	if err != nil {
		t.Fatal(err)
	}
	file, err := mat.Parse(string(raw))
	if err != nil {
		t.Fatal(err)
	}
	_, err = replayMAT(file.Games[0])
	if err == nil || !strings.Contains(err.Error(), "game 1 move 1") {
		t.Fatalf("got %v", err)
	}
}

func TestReplayMATSkipsCube(t *testing.T) {
	file, err := mat.Parse(`
 1 point match

 Game 1
 White : 0                           Black : 0
  1) 31: 8/5 6/5                     42: 8/4 6/4
  2) Doubles => 2                    Takes
  3) 61: 13/7 8/7                    65: 13/7 13/8
  4)  Wins 1 point
`)
	if err != nil {
		t.Fatal(err)
	}
	sess, err := replayMAT(file.Games[0])
	if err != nil {
		t.Fatal(err)
	}
	if sess.Board.CubeValue != 1 {
		t.Fatalf("cube %d, want 1 (skipped)", sess.Board.CubeValue)
	}
}
