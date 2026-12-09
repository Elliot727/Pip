package bg

import (
	"slices"
	"testing"
)

const fuzzXGIDOpening = "-b----E-C---eE---c-e----B-"

func FuzzParseXGID(f *testing.F) {
	f.Add(EncodeXGID(func() *Board {
		b := NewStartingBoard()
		b.Turn = White
		b.SetDice(3, 1)
		return &b
	}()))
	f.Add("XGID=" + fuzzXGIDOpening + ":0:0:1:00:0:0:1:0:10")
	f.Add("XGID=" + fuzzXGIDOpening + ":1:1:-1:00:6:2:1:7:10")
	f.Add("XGID=" + fuzzXGIDOpening + ":0:0:1:52:6:3:0:7:10")
	f.Add("XGID=" + fuzzXGIDOpening + ":0:0:1:00:0:0:3:0:10")
	f.Add("XGID=" + fuzzXGIDOpening + ":0:0:1:00:0:0:0:25:10")
	f.Add("XGID=" + fuzzXGIDOpening + ":0:0:1:00:0:0:1:1:10")
	f.Add(fuzzXGIDOpening + ":0:0:-1:00:0:0:1:0:10")
	f.Add("")
	f.Add("XGID=")
	f.Add("not an xgid")
	f.Add("XGID=" + fuzzXGIDOpening + ":0:0:1:00:4:2:1:7:10")
	f.Add("XGID=" + fuzzXGIDOpening + ":0:0:1:00:0:0:0:26:10")
	f.Fuzz(func(t *testing.T, s string) {
		if len(s) > 1<<16 {
			t.Skip()
		}
		b, err := ParseXGID(s)
		if err != nil {
			return
		}
		again, err := ParseXGID(EncodeXGID(&b))
		if err != nil {
			t.Fatalf("re-parse encoded: %v", err)
		}
		if !xgidBoardEqual(b, again) {
			t.Fatalf("round-trip board\n got %+v\nwant %+v", again, b)
		}
	})
}

func xgidBoardEqual(a, b Board) bool {
	return a.Points == b.Points &&
		a.BarWhite == b.BarWhite &&
		a.BarBlack == b.BarBlack &&
		a.OffWhite == b.OffWhite &&
		a.OffBlack == b.OffBlack &&
		a.Turn == b.Turn &&
		a.Dice == b.Dice &&
		a.CubeValue == b.CubeValue &&
		a.CubeOwner == b.CubeOwner &&
		a.MatchLength == b.MatchLength &&
		a.ScoreWhite == b.ScoreWhite &&
		a.ScoreBlack == b.ScoreBlack &&
		a.Crawford == b.Crawford &&
		a.Rules == b.Rules &&
		slices.Equal(a.Remaining, b.Remaining)
}
