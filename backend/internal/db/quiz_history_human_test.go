package db

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/Elliot727/pip-backend/internal/gamelog"
)

func TestQuizHistoryMineUsesHumanSide(t *testing.T) {
	database, err := Open(filepath.Join(t.TempDir(), "pip.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Errorf("close: %v", err)
		}
	})

	h := gamelog.Header{
		Version:   gamelog.VersionV6,
		First:     gamelog.SideWhite,
		OpenW:     3,
		OpenB:     1,
		HumanSide: gamelog.SideBlack,
	}
	if err := database.UpsertGame("black-game", time.Unix(1, 0).UTC(), "Basic", h, nil, "finished", gamelog.SideBlack, 0, "", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := database.sql.Exec(`
INSERT INTO quiz_history (game_id, side, xgid, die_one, die_two, loss_milli, tags)
VALUES ('black-game', 1, 'white-blunder', 3, 1, 40, ''),
       ('black-game', 2, 'black-blunder', 2, 1, 80, '')`); err != nil {
		t.Fatal(err)
	}

	mine, err := database.RandomQuizHistory("mine", "")
	if err != nil {
		t.Fatal(err)
	}
	if mine == nil || mine.XGID != "black-blunder" || mine.Side != gamelog.SideBlack {
		t.Fatalf("mine %+v", mine)
	}
	bot, err := database.RandomQuizHistory("bot", "")
	if err != nil {
		t.Fatal(err)
	}
	if bot == nil || bot.XGID != "white-blunder" || bot.Side != gamelog.SideWhite {
		t.Fatalf("bot %+v", bot)
	}
}
