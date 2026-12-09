package gamelog

import (
	"bytes"
	"testing"
)

func FuzzGamelogDecode(f *testing.F) {
	f.Add([]byte(nil))
	f.Add([]byte{})
	f.Add([]byte("PIP1"))
	f.Add([]byte("XXXX................"))
	f.Add(mustEncode(f, Header{Version: VersionV1, First: SideWhite, BotLevel: 2, OpenW: 4, OpenB: 2}, []Event{{
		Kind: KindTurn, Side: SideWhite, D1: 4, D2: 2,
		Plays: []Play{{From: 8, To: 4}, {From: 6, To: 4}}, EquityMilli: 15,
	}}))
	f.Add(mustEncode(f, Header{Version: VersionV2, First: SideWhite, BotLevel: 2, OpenW: 6, OpenB: 3}, []Event{
		{Kind: KindTurn, Side: SideWhite, D1: 6, D2: 3, Plays: []Play{{24, 18}, {13, 10}}, EquityBeforeMilli: 25, EquityMilli: 12, DeltaMilli: -13, Decision: true},
		{Kind: KindPass, Side: SideBlack, D1: 1, D2: 2},
		{Kind: KindTurn, Side: SideBlack, D1: 5, D2: 5, Plays: []Play{{1, 6}, {6, 11}, {12, 17}, {17, 22}}, EquityMilli: -40},
		{Kind: KindEnd, Winner: SideWhite, EquityMilli: 1000},
	}))
	f.Add(mustEncode(f, Header{Version: VersionV4, First: SideWhite, OpenW: 3, OpenB: 1, Analysis: 1}, []Event{{
		Kind: KindTurn, Side: SideWhite, D1: 3, D2: 1, Decision: true,
		Plays: []Play{{From: 8, To: 5}, {From: 6, To: 5}}, EquityMilli: 40,
		BestEquityMilli: 40, PlayedEquityMilli: 40, LossMilli: 0, LuckMilli: 5,
		WinMilli: 520, GammonMilli: 140, BgMilli: 12, LoseGammonMilli: 130, LoseBgMilli: 11,
		Candidates: []Candidate{
			{Plays: []Play{{From: 8, To: 5}, {From: 6, To: 5}}, EquityMilli: 40, WinMilli: 520, GammonMilli: 140, BgMilli: 12, LoseGammonMilli: 130, LoseBgMilli: 11},
		},
	}}))
	f.Add(mustEncode(f, Header{
		Version: VersionV5, Flags: FlagMatch, First: SideWhite, BotLevel: 2,
		OpenW: 3, OpenB: 1, Analysis: 1, MatchLength: 7, ScoreWhite: 2, ScoreBlack: 1,
	}, []Event{
		{Kind: KindDouble, Side: SideWhite, Cube: 1, Owner: 0},
		{Kind: KindTake, Side: SideBlack, Cube: 2, Owner: SideBlack},
		{Kind: KindTurn, Side: SideWhite, D1: 3, D2: 1, Decision: true,
			Plays: []Play{{From: 8, To: 5}, {From: 6, To: 5}}, EquityMilli: 40},
		{Kind: KindEnd, Winner: SideWhite, EquityMilli: 200, Points: 2, Cube: 2, Owner: SideBlack},
	}))
	f.Add(mustEncode(f, Header{Version: VersionV6, First: SideWhite, OpenW: 3, OpenB: 1, Analysis: 1}, []Event{
		{
			Kind: KindDouble, Side: SideWhite, Cube: 1, Owner: 0, Decision: true,
			BestAction: "no double", BestEquityMilli: 40, PlayedEquityMilli: -20, LossMilli: 60,
			NoDoubleMilli: 40, DoubleTakeMilli: -20, DoublePassMilli: 1000,
		},
		{Kind: KindNoDouble, Side: SideWhite, Cube: 1, Owner: 0, Decision: true, BestAction: "no double"},
		{Kind: KindTurn, Side: SideWhite, D1: 3, D2: 1, Plays: []Play{{From: 8, To: 5}}, EquityMilli: 12},
		{Kind: KindEnd, Winner: SideWhite, EquityMilli: 1000, Points: 1, Cube: 1, Owner: 0},
	}))
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 1<<16 {
			t.Skip()
		}
		got, err := Decode(data)
		if err != nil {
			return
		}
		enc, err := Encode(got.Header, got.Events)
		if err != nil {
			t.Fatalf("encode of decoded log: %v", err)
		}
		again, err := Decode(enc)
		if err != nil {
			t.Fatalf("re-decode: %v", err)
		}
		enc2, err := Encode(again.Header, again.Events)
		if err != nil {
			t.Fatalf("second encode: %v", err)
		}
		if !bytes.Equal(enc, enc2) {
			t.Fatalf("Encode(Decode(Encode(h, events))) is not stable")
		}
	})
}

func mustEncode(f *testing.F, h Header, events []Event) []byte {
	f.Helper()
	raw, err := Encode(h, events)
	if err != nil {
		f.Fatal(err)
	}
	return raw
}
