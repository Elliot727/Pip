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

func TestV5DoubleTakeThenTurn(t *testing.T) {
	h := Header{
		Version: VersionV5, Flags: FlagMatch, First: SideWhite, BotLevel: 2,
		OpenW: 3, OpenB: 1, Analysis: 1, MatchLength: 7, ScoreWhite: 2, ScoreBlack: 1,
	}
	events := []Event{
		{Kind: KindDouble, Side: SideWhite, Cube: 1, Owner: 0},
		{Kind: KindTake, Side: SideBlack, Cube: 2, Owner: SideBlack},
		{Kind: KindTurn, Side: SideWhite, D1: 3, D2: 1, Decision: true,
			Plays: []Play{{From: 8, To: 5}, {From: 6, To: 5}}, EquityMilli: 40,
			BestEquityMilli: 40, PlayedEquityMilli: 40,
			WinMilli: 520, GammonMilli: 140, BgMilli: 12, LoseGammonMilli: 130, LoseBgMilli: 11,
			Candidates: []Candidate{
				{Plays: []Play{{From: 8, To: 5}, {From: 6, To: 5}}, EquityMilli: 40, WinMilli: 520, GammonMilli: 140, BgMilli: 12, LoseGammonMilli: 130, LoseBgMilli: 11},
			}},
		{Kind: KindEnd, Winner: SideWhite, EquityMilli: 200, Points: 2, Cube: 2, Owner: SideBlack},
	}
	raw, err := Encode(h, events)
	if err != nil {
		t.Fatal(err)
	}
	log, err := Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	if log.Header.Version != VersionV5 || log.Header.Flags != FlagMatch ||
		log.Header.MatchLength != 7 || log.Header.ScoreWhite != 2 || log.Header.ScoreBlack != 1 {
		t.Fatalf("header %+v", log.Header)
	}
	if len(log.Events) != 4 {
		t.Fatalf("events %d", len(log.Events))
	}
	d, take, turn, end := log.Events[0], log.Events[1], log.Events[2], log.Events[3]
	if d.Kind != KindDouble || d.Side != SideWhite || d.Cube != 1 || d.Owner != 0 {
		t.Fatalf("double %+v", d)
	}
	if take.Kind != KindTake || take.Side != SideBlack || take.Cube != 2 || take.Owner != SideBlack {
		t.Fatalf("take %+v", take)
	}
	if turn.Kind != KindTurn || turn.D1 != 3 || turn.Plays[0].From != 8 || turn.WinMilli != 520 {
		t.Fatalf("turn %+v", turn)
	}
	if end.Kind != KindEnd || end.Points != 2 || end.Cube != 2 || end.Owner != SideBlack {
		t.Fatalf("end %+v", end)
	}
}

func TestV5DropRoundTrip(t *testing.T) {
	h := Header{Version: VersionV5, First: SideWhite, OpenW: 6, OpenB: 5}
	events := []Event{
		{Kind: KindDouble, Side: SideBlack, Cube: 2, Owner: SideBlack},
		{Kind: KindDrop, Side: SideWhite, Cube: 2, Owner: SideBlack, Points: 2},
		{Kind: KindEnd, Winner: SideBlack, EquityMilli: -1000, Points: 2, Cube: 2, Owner: SideBlack},
	}
	raw, err := Encode(h, events)
	if err != nil {
		t.Fatal(err)
	}
	log, err := Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	drop := log.Events[1]
	if drop.Kind != KindDrop || drop.Side != SideWhite || drop.Cube != 2 || drop.Points != 2 {
		t.Fatalf("drop %+v", drop)
	}
}

func TestV4BlobStillDecodesAfterV5(t *testing.T) {
	h := Header{Version: VersionV4, First: SideWhite, OpenW: 3, OpenB: 1, Analysis: 1}
	raw, err := Encode(h, []Event{{
		Kind: KindTurn, Side: SideWhite, D1: 3, D2: 1,
		Plays: []Play{{From: 8, To: 5}, {From: 6, To: 5}}, EquityMilli: 15,
		WinMilli: 500, GammonMilli: 100, BgMilli: 10, LoseGammonMilli: 80, LoseBgMilli: 5,
	}})
	if err != nil {
		t.Fatal(err)
	}
	log, err := Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	if log.Header.Version != VersionV4 || log.Header.MatchLength != 0 ||
		len(log.Events) != 1 || log.Events[0].WinMilli != 500 {
		t.Fatalf("v4 %+v", log)
	}
}

func TestV6CubeGradeRoundTrip(t *testing.T) {
	h := Header{Version: VersionV6, First: SideWhite, OpenW: 3, OpenB: 1, Analysis: 1}
	events := []Event{
		{
			Kind: KindDouble, Side: SideWhite, Cube: 1, Owner: 0, Decision: true,
			BestAction: "no double", BestEquityMilli: 40, PlayedEquityMilli: -20, LossMilli: 60,
			NoDoubleMilli: 40, DoubleTakeMilli: -20, DoublePassMilli: 1000,
		},
		{Kind: KindNoDouble, Side: SideWhite, Cube: 1, Owner: 0, Decision: true, BestAction: "no double"},
		{Kind: KindTurn, Side: SideWhite, D1: 3, D2: 1, Plays: []Play{{From: 8, To: 5}}, EquityMilli: 12},
		{Kind: KindEnd, Winner: SideWhite, EquityMilli: 1000, Points: 1, Cube: 1, Owner: 0},
	}
	b, err := Encode(h, events)
	if err != nil {
		t.Fatal(err)
	}
	log, err := Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	got := log.Events[0]
	if log.Header.Version != VersionV6 || got.Kind != KindDouble || !got.Decision ||
		got.CubeAction != "double" || got.BestAction != "no double" ||
		got.LossMilli != 60 || got.NoDoubleMilli != 40 || got.DoublePassMilli != 1000 || got.Cube != 1 {
		t.Fatalf("v6 cube did not round trip: %#v", got)
	}
	if log.Events[1].Kind != KindNoDouble || log.Events[1].CubeAction != "no double" {
		t.Fatalf("no-double %+v", log.Events[1])
	}
}

func TestV5CubeStillDecodesAfterV6(t *testing.T) {
	h := Header{Version: VersionV5, First: SideWhite, OpenW: 6, OpenB: 5}
	raw, err := Encode(h, []Event{{Kind: KindDouble, Side: SideWhite, Cube: 1, Owner: 0}})
	if err != nil {
		t.Fatal(err)
	}
	log, err := Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	if log.Header.Version != VersionV5 || log.Events[0].Kind != KindDouble || log.Events[0].Cube != 1 {
		t.Fatalf("v5 %+v", log)
	}
}

func TestV4RejectsCubeKind(t *testing.T) {
	h := Header{Version: VersionV4, First: SideWhite, OpenW: 3, OpenB: 1}
	_, err := Encode(h, []Event{{Kind: KindDouble, Side: SideWhite, Decision: true}})
	if err == nil {
		t.Fatal("v4 should refuse a cube event")
	}
}

func TestHumanSideRoundTrip(t *testing.T) {
	for _, side := range []uint8{0, SideWhite, SideBlack} {
		h := Header{Version: VersionV6, First: SideWhite, OpenW: 3, OpenB: 1, HumanSide: side}
		raw, err := Encode(h, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(raw) < 16 {
			t.Fatalf("header %d bytes", len(raw))
		}
		if raw[14] != side {
			t.Fatalf("byte 14 = %d, want %d", raw[14], side)
		}
		log, err := Decode(raw)
		if err != nil {
			t.Fatal(err)
		}
		if log.Header.HumanSide != side {
			t.Fatalf("decoded HumanSide %d, want %d", log.Header.HumanSide, side)
		}
		var want uint8 = SideWhite
		if side == SideBlack {
			want = SideBlack
		}
		if log.Header.EffectiveHumanSide() != want {
			t.Fatalf("effective %d, want %d", log.Header.EffectiveHumanSide(), want)
		}
	}
}

func TestLegacyHeaderByte14IsZero(t *testing.T) {
	h := Header{Version: VersionV4, First: SideWhite, OpenW: 3, OpenB: 1, Analysis: 1}
	raw, err := Encode(h, []Event{{Kind: KindTurn, Side: SideWhite, D1: 3, D2: 1, Plays: []Play{{8, 5}}}})
	if err != nil {
		t.Fatal(err)
	}
	if raw[14] != 0 {
		t.Fatalf("legacy byte 14 = %d", raw[14])
	}
	log, err := Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	if log.Header.HumanSide != 0 || log.Header.EffectiveHumanSide() != SideWhite {
		t.Fatalf("legacy header %+v", log.Header)
	}
}
