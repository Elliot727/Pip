package db

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/Elliot727/pip-backend/internal/gamelog"
)

func TestHistoryResultFilterUsesHumanSide(t *testing.T) {
	database, err := Open(filepath.Join(t.TempDir(), "pip.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Errorf("close: %v", err)
		}
	})

	whiteWin := gamelog.Header{Version: gamelog.VersionV6, First: gamelog.SideWhite, OpenW: 3, OpenB: 1, HumanSide: gamelog.SideWhite}
	blackWin := gamelog.Header{Version: gamelog.VersionV6, First: gamelog.SideWhite, OpenW: 3, OpenB: 1, HumanSide: gamelog.SideBlack}
	legacy := gamelog.Header{Version: gamelog.VersionV4, First: gamelog.SideWhite, OpenW: 3, OpenB: 1}
	end := func(w uint8) []gamelog.Event {
		return []gamelog.Event{{Kind: gamelog.KindEnd, Winner: w}}
	}
	if err := database.UpsertGame("w-win", time.Unix(1, 0).UTC(), "Basic", whiteWin, end(gamelog.SideWhite), "finished", gamelog.SideWhite, 0, "", ""); err != nil {
		t.Fatal(err)
	}
	if err := database.UpsertGame("b-win", time.Unix(2, 0).UTC(), "Basic", blackWin, end(gamelog.SideBlack), "finished", gamelog.SideBlack, 0, "", ""); err != nil {
		t.Fatal(err)
	}
	if err := database.UpsertGame("b-loss", time.Unix(3, 0).UTC(), "Basic", blackWin, end(gamelog.SideWhite), "finished", gamelog.SideWhite, 0, "", ""); err != nil {
		t.Fatal(err)
	}
	if err := database.UpsertGame("legacy-win", time.Unix(4, 0).UTC(), "Basic", legacy, end(gamelog.SideWhite), "finished", gamelog.SideWhite, 0, "", ""); err != nil {
		t.Fatal(err)
	}

	wins, _, err := database.ListGames(HistoryQuery{Result: "win", Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if !idsHave(wins, "w-win", "b-win", "legacy-win") || idsHave(wins, "b-loss") {
		t.Fatalf("wins %+v", idsOf(wins))
	}
	losses, _, err := database.ListGames(HistoryQuery{Result: "loss", Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if !idsHave(losses, "b-loss") || idsHave(losses, "w-win", "b-win", "legacy-win") {
		t.Fatalf("losses %+v", idsOf(losses))
	}
}

func idsOf(games []GameSummary) []string {
	out := make([]string, len(games))
	for i, g := range games {
		out[i] = g.ID
	}
	return out
}

func idsHave(games []GameSummary, ids ...string) bool {
	have := map[string]bool{}
	for _, g := range games {
		have[g.ID] = true
	}
	for _, id := range ids {
		if !have[id] {
			return false
		}
	}
	return true
}
