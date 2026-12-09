package db_test

import (
	"testing"
	"time"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/gamelog"
	"github.com/Elliot727/pip-backend/internal/testutil"
)

func TestQuizHistoryIndexedOnPersist(t *testing.T) {
	database := testutil.OpenDB(t)

	opening := testutil.WithDice(testutil.StartBoard(), 3, 1)
	opening.Turn = bg.White
	events := []gamelog.Event{{
		Kind:      gamelog.KindTurn,
		Side:      gamelog.SideWhite,
		D1:        3,
		D2:        1,
		Decision:  true,
		LossMilli: 20,
		Plays:     []gamelog.Play{{From: 8, To: 5}, {From: 6, To: 5}},
	}}
	h := gamelog.Header{
		Version:  gamelog.VersionV4,
		Analysis: 1,
		First:    gamelog.SideWhite,
		BotLevel: uint8(bg.DiffBasic0),
		OpenW:    3,
		OpenB:    1,
	}
	if err := database.UpsertGame("blunder", time.Unix(1, 0).UTC(), bg.DiffBasic0.Label(), h, events, "finished", gamelog.SideWhite, 0, "", ""); err != nil {
		t.Fatal(err)
	}

	got, err := database.RandomQuizHistory("mine", "")
	if err != nil {
		t.Fatal(err)
	}
	if got == nil {
		t.Fatal("indexed persist returned no mine decision")
	}
	wantXGID := bg.EncodeXGID(&opening)
	if got.XGID != wantXGID || got.Dice != [2]int{3, 1} {
		t.Fatalf("got %+v, want opening 3-1", got)
	}

	bot, err := database.RandomQuizHistory("bot", "")
	if err != nil {
		t.Fatal(err)
	}
	if bot != nil {
		t.Fatalf("human blunder served as bot: %+v", bot)
	}

	tagged, err := database.RandomQuizHistory("mine", "MAKE A POINT")
	if err != nil {
		t.Fatal(err)
	}
	if tagged == nil {
		t.Fatal("tag filter missed the indexed opening 3-1")
	}
}
