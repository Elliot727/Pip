package game

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/gamelog"
	"github.com/Elliot727/pip-backend/internal/mat"
)

func testdataMAT(t *testing.T, name string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "api", "testdata", "imports", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func replayFixture(t *testing.T, name string) *Session {
	t.Helper()
	file, err := mat.Parse(testdataMAT(t, name))
	if err != nil {
		t.Fatal(err)
	}
	sess, err := replayMAT(file.Games[0], file.MatchLength, false)
	if err != nil {
		t.Fatal(err)
	}
	return sess
}

func TestReplayMATSample(t *testing.T) {
	sess := replayFixture(t, "sample.mat")
	if sess.Source != ImportSource {
		t.Fatalf("source %q", sess.Source)
	}
	if sess.Winner != "white" {
		t.Fatalf("winner %q", sess.Winner)
	}
	if sess.LogHeader.BotLevel != 0 {
		t.Fatalf("bot level %d", sess.LogHeader.BotLevel)
	}
	if sess.MatchLength != 7 || sess.ScoreWhite != 0 || sess.ScoreBlack != 0 || sess.Crawford {
		t.Fatalf("match len=%d score=%d-%d crawford=%v", sess.MatchLength, sess.ScoreWhite, sess.ScoreBlack, sess.Crawford)
	}
	if sess.Board.CubeValue != 2 || sess.Board.CubeOwner != bg.CubeBlack {
		t.Fatalf("cube %d %s", sess.Board.CubeValue, sess.Board.CubeOwner)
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
	file, err := mat.Parse(testdataMAT(t, "malformed.mat"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = replayMAT(file.Games[0], file.MatchLength, false)
	if err == nil || !strings.Contains(err.Error(), "game 1 move 1") {
		t.Fatalf("got %v", err)
	}
}

func TestReplayMATCubeTake(t *testing.T) {
	sess := replayFixture(t, "sample.mat")
	var dbl, take gamelog.Event
	for _, e := range sess.LogEvents {
		if e.Kind == gamelog.KindDouble {
			dbl = e
		}
		if e.Kind == gamelog.KindTake {
			take = e
		}
	}
	if dbl.Kind != gamelog.KindDouble || dbl.Side != gamelog.SideWhite || !dbl.Decision ||
		dbl.CubeAction != "double" || dbl.BestAction == "" || dbl.Cube != 1 {
		t.Fatalf("double %+v", dbl)
	}
	if take.Kind != gamelog.KindTake || take.Side != gamelog.SideBlack || take.Decision ||
		take.CubeAction != "take" || take.Cube != 2 || take.Owner != gamelog.SideBlack {
		t.Fatalf("take %+v", take)
	}
	if sess.Points != 2 {
		t.Fatalf("points %d", sess.Points)
	}
}

func TestReplayMATCubeDrop(t *testing.T) {
	sess := replayFixture(t, "cube-drop.mat")
	if sess.Winner != "white" {
		t.Fatalf("winner %q", sess.Winner)
	}
	if sess.Points != 1 {
		t.Fatalf("drop stake %d", sess.Points)
	}
	if sess.Board.CubeValue != 1 || sess.Board.CubeOwner != bg.CubeCentre {
		t.Fatalf("cube after drop %d %s", sess.Board.CubeValue, sess.Board.CubeOwner)
	}
	var dbl, drop gamelog.Event
	for _, e := range sess.LogEvents {
		if e.Kind == gamelog.KindDouble {
			dbl = e
		}
		if e.Kind == gamelog.KindDrop {
			drop = e
		}
	}
	if !dbl.Decision || dbl.CubeAction != "double" || dbl.BestAction == "" {
		t.Fatalf("double %+v", dbl)
	}
	if drop.Kind != gamelog.KindDrop || drop.Side != gamelog.SideBlack || drop.Decision ||
		drop.CubeAction != "drop" || drop.Points != 1 {
		t.Fatalf("drop %+v", drop)
	}
}

func TestReplayMATBeaverRejected(t *testing.T) {
	file, err := mat.Parse(testdataMAT(t, "cube-beaver.mat"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = replayMAT(file.Games[0], file.MatchLength, false)
	if err == nil || !strings.Contains(err.Error(), "game 1 move 2") || !strings.Contains(err.Error(), "beaver") {
		t.Fatalf("got %v", err)
	}
}

func TestReplayMATCrawfordDoubleRejected(t *testing.T) {
	file, err := mat.Parse(testdataMAT(t, "cube-crawford.mat"))
	if err != nil {
		t.Fatal(err)
	}
	if !bg.CrawfordNow(file.MatchLength, file.Games[0].WhiteScore, file.Games[0].BlackScore, false) {
		t.Fatal("fixture should be Crawford")
	}
	_, err = replayMAT(file.Games[0], file.MatchLength, false)
	if err == nil || !strings.Contains(err.Error(), "game 1 move 2") || !strings.Contains(err.Error(), "Crawford") {
		t.Fatalf("got %v", err)
	}
}

func TestReplayMATPostCrawfordAllowsCube(t *testing.T) {
	file, err := mat.Parse(`
 7 point match

 Game 1
 White : 6                           Black : 1
  1) 31: 8/5 6/5                     42: 8/4 6/4
  2) Doubles => 2                    Takes
  3) 61: 13/7 8/7                    65: 13/7 13/8
  4)  Wins 2 points
`)
	if err != nil {
		t.Fatal(err)
	}
	sess, err := replayMAT(file.Games[0], file.MatchLength, true)
	if err != nil {
		t.Fatal(err)
	}
	if sess.Crawford || !sess.PostCrawford {
		t.Fatalf("crawford=%v post=%v", sess.Crawford, sess.PostCrawford)
	}
	if sess.Board.CubeValue != 2 {
		t.Fatalf("cube %d", sess.Board.CubeValue)
	}
}
