package gamelog

import "testing"

func TestRoundTrip(t *testing.T) {
	h := Header{Version: VersionV2, First: SideWhite, BotLevel: 2, OpenW: 6, OpenB: 3}
	events := []Event{
		{Kind: KindTurn, Side: SideWhite, D1: 6, D2: 3, Plays: []Play{{24, 18}, {13, 10}}, EquityBeforeMilli: 25, EquityMilli: 12, DeltaMilli: -13, Decision: true},
		{Kind: KindPass, Side: SideBlack, D1: 1, D2: 2},
		{Kind: KindTurn, Side: SideBlack, D1: 5, D2: 5, Plays: []Play{{1, 6}, {6, 11}, {12, 17}, {17, 22}}, EquityMilli: -40},
		{Kind: KindEnd, Winner: SideWhite, EquityMilli: 1000},
	}
	raw, err := Encode(h, events)
	if err != nil {
		t.Fatal(err)
	}
	log, err := Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	if log.Header.OpenW != 6 || log.Header.OpenB != 3 {
		t.Fatalf("header %+v", log.Header)
	}
	if len(log.Events) != 4 {
		t.Fatalf("events %d", len(log.Events))
	}
	if log.Events[0].Plays[0].From != 24 || log.Events[2].D1 != 5 {
		t.Fatalf("events %+v", log.Events)
	}
	if log.Events[0].DeltaMilli != -13 || !log.Events[0].Decision {
		t.Fatalf("analysis fields %+v", log.Events[0])
	}
	if log.Events[3].Winner != SideWhite {
		t.Fatal("end")
	}
}

func TestVersion1StillDecodes(t *testing.T) {
	h := Header{Version: VersionV1, First: SideWhite, BotLevel: 2, OpenW: 4, OpenB: 2}
	raw, err := Encode(h, []Event{{
		Kind: KindTurn, Side: SideWhite, D1: 4, D2: 2,
		Plays: []Play{{From: 8, To: 4}, {From: 6, To: 4}}, EquityMilli: 15,
	}})
	if err != nil {
		t.Fatal(err)
	}
	log, err := Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	if log.Header.Version != VersionV1 || len(log.Events) != 1 || log.Events[0].EquityMilli != 15 {
		t.Fatalf("legacy log %+v", log)
	}
}

func TestV3AnalysisRoundTrip(t *testing.T) {
	h := Header{Version: VersionV3, First: SideWhite, OpenW: 5, OpenB: 2, Analysis: 1}
	events := []Event{{Kind: KindTurn, Side: SideWhite, D1: 5, D2: 2, Decision: true,
		Plays: []Play{{From: 13, To: 8}, {From: 8, To: 6}}, EquityMilli: 120,
		BestEquityMilli: 150, PlayedEquityMilli: 120, LossMilli: 30, LuckMilli: 12,
		Candidates: []Candidate{
			{Plays: []Play{{From: 13, To: 8}, {From: 6, To: 4}}, EquityMilli: 150},
			{Plays: []Play{{From: 13, To: 8}, {From: 8, To: 6}}, EquityMilli: 120, LossMilli: 30},
		}}}
	b, err := Encode(h, events)
	if err != nil {
		t.Fatal(err)
	}
	log, err := Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	got := log.Events[0]
	if log.Header.Analysis != 1 || got.LossMilli != 30 || got.LuckMilli != 12 || len(got.Candidates) != 2 || got.Candidates[1].LossMilli != 30 {
		t.Fatalf("analysis did not round trip: %#v", got)
	}
}

func TestV4WGBRoundTrip(t *testing.T) {
	h := Header{Version: VersionV4, First: SideWhite, OpenW: 3, OpenB: 1, Analysis: 1}
	events := []Event{{Kind: KindTurn, Side: SideWhite, D1: 3, D2: 1, Decision: true,
		Plays: []Play{{From: 8, To: 5}, {From: 6, To: 5}}, EquityMilli: 40,
		BestEquityMilli: 40, PlayedEquityMilli: 40, LossMilli: 0, LuckMilli: 5,
		WinMilli: 520, GammonMilli: 140, BgMilli: 12, LoseGammonMilli: 130, LoseBgMilli: 11,
		Candidates: []Candidate{
			{Plays: []Play{{From: 8, To: 5}, {From: 6, To: 5}}, EquityMilli: 40, WinMilli: 520, GammonMilli: 140, BgMilli: 12, LoseGammonMilli: 130, LoseBgMilli: 11},
		}}}
	b, err := Encode(h, events)
	if err != nil {
		t.Fatal(err)
	}
	log, err := Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	got := log.Events[0]
	if log.Header.Version != VersionV4 || got.WinMilli != 520 || got.GammonMilli != 140 || got.BgMilli != 12 ||
		got.LoseGammonMilli != 130 || got.Candidates[0].WinMilli != 520 {
		t.Fatalf("v4 W/G/BG did not round trip: %#v", got)
	}
}
