package db

import (
	"testing"

	"github.com/Elliot727/pip-backend/internal/gamelog"
)

func TestCountsFromEventsIncludesCube(t *testing.T) {
	events := []gamelog.Event{
		{Kind: gamelog.KindTurn, Side: gamelog.SideWhite, Decision: true, LossMilli: 0},
		{Kind: gamelog.KindTurn, Side: gamelog.SideBlack, Decision: true, LossMilli: 90},
		{Kind: gamelog.KindDouble, Side: gamelog.SideWhite, Decision: true, LossMilli: 50},
		{Kind: gamelog.KindTake, Side: gamelog.SideBlack, Decision: false, LossMilli: 200},
		{Kind: gamelog.KindNoDouble, Side: gamelog.SideWhite, Decision: true, LossMilli: 15},
	}
	got := countsFromEvents(events, gamelog.SideWhite)
	want := GradeCounts{Top: 1, Good: 1, Error: 1}
	if got != want {
		t.Fatalf("counts %+v, want %+v", got, want)
	}
}

func TestCountsFromEventsBlackHuman(t *testing.T) {
	events := []gamelog.Event{
		{Kind: gamelog.KindTurn, Side: gamelog.SideWhite, Decision: true, LossMilli: 0},
		{Kind: gamelog.KindTurn, Side: gamelog.SideBlack, Decision: true, LossMilli: 90},
		{Kind: gamelog.KindDouble, Side: gamelog.SideWhite, Decision: true, LossMilli: 50},
		{Kind: gamelog.KindTake, Side: gamelog.SideBlack, Decision: true, LossMilli: 15},
	}
	got := countsFromEvents(events, gamelog.SideBlack)
	want := GradeCounts{Blunder: 1, Good: 1}
	if got != want {
		t.Fatalf("counts %+v, want %+v", got, want)
	}
	legacy := countsFromEvents(events, 0)
	white := countsFromEvents(events, gamelog.SideWhite)
	if legacy != white {
		t.Fatalf("unknown human %+v, white %+v", legacy, white)
	}
}
