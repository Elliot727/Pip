package game

import (
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/gamelog"
)

func TestDoubleTakeIsLoggedAndRoundTrips(t *testing.T) {
	store := NewStore(nil)
	board := bg.NewStartingBoard()
	board.Turn = bg.White
	sess, err := store.LoadXGID(bg.EncodeXGID(&board), bg.DiffRandom, bg.White, bg.StyleStandard)
	if err != nil {
		t.Fatal(err)
	}
	if sess.LogHeader.Version != gamelog.VersionV6 {
		t.Fatalf("new log version %d", sess.LogHeader.Version)
	}

	sess, err = store.Double(sess.ID)
	if err != nil {
		t.Fatal(err)
	}
	if sess.Board.CubeValue != 2 || sess.Board.CubeOwner != bg.CubeBlack {
		t.Fatalf("expected a take, cube %d %s", sess.Board.CubeValue, sess.Board.CubeOwner)
	}
	if len(sess.LogEvents) < 2 {
		t.Fatalf("events %+v", sess.LogEvents)
	}
	d, take := sess.LogEvents[0], sess.LogEvents[1]
	if d.Kind != gamelog.KindDouble || d.Side != gamelog.SideWhite || d.Cube != 1 || d.Owner != 0 {
		t.Fatalf("double %+v", d)
	}
	if take.Kind != gamelog.KindTake || take.Side != gamelog.SideBlack || take.Cube != 2 || take.Owner != gamelog.SideBlack {
		t.Fatalf("take %+v", take)
	}

	turn := gamelog.Event{
		Kind: gamelog.KindTurn, Side: gamelog.SideWhite, D1: 3, D2: 1,
		Plays: []gamelog.Play{{From: 8, To: 5}, {From: 6, To: 5}}, EquityMilli: 40,
	}
	raw, err := gamelog.Encode(sess.LogHeader, append(append([]gamelog.Event{}, sess.LogEvents...), turn))
	if err != nil {
		t.Fatal(err)
	}
	log, err := gamelog.Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	if log.Header.Version != gamelog.VersionV6 || len(log.Events) != 3 ||
		log.Events[0].Kind != gamelog.KindDouble || log.Events[1].Kind != gamelog.KindTake ||
		log.Events[2].Kind != gamelog.KindTurn || log.Events[2].Plays[0].From != 8 {
		t.Fatalf("round-trip %+v", log)
	}
}

func TestMatchLogHeaderFlags(t *testing.T) {
	store := NewStore(nil)
	sess, err := store.Start(bg.DiffRandom, nil, 7, bg.White, bg.StyleStandard)
	if err != nil {
		t.Fatal(err)
	}
	h := sess.LogHeader
	if h.Version != gamelog.VersionV6 || h.Flags != gamelog.FlagMatch || h.MatchLength != 7 ||
		h.ScoreWhite != 0 || h.ScoreBlack != 0 {
		t.Fatalf("match header %+v", h)
	}
}
