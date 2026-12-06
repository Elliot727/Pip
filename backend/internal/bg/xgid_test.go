package bg

import "testing"

func TestXGIDRoundTripStarting(t *testing.T) {
	b := NewStartingBoard()
	b.Turn = White
	b.SetDice(3, 1)
	id := EncodeXGID(&b)
	if id == "" || id[:5] != "XGID=" {
		t.Fatalf("encode: %q", id)
	}
	got, err := ParseXGID(id)
	if err != nil {
		t.Fatal(err)
	}
	for p := 1; p <= 24; p++ {
		if got.Points[p] != b.Points[p] {
			t.Fatalf("point %d: got %d want %d (id=%s)", p, got.Points[p], b.Points[p], id)
		}
	}
	if got.Turn != White || got.Dice[0] != 3 || got.Dice[1] != 1 {
		t.Fatalf("turn/dice %+v", got)
	}
	if got.Count(White) != 15 || got.Count(Black) != 15 {
		t.Fatalf("counts")
	}
}

func TestXGIDParseNoDice(t *testing.T) {
	// dice 00
	b := NewStartingBoard()
	b.Turn = Black
	id := EncodeXGID(&b)
	// force 00
	parts := splitXGID(id)
	parts[4] = "00"
	id2 := "XGID=" + joinXGID(parts)
	got, err := ParseXGID(id2)
	if err != nil {
		t.Fatal(err)
	}
	if got.Turn != Black {
		t.Fatal("turn")
	}
}

func splitXGID(id string) []string {
	s := id
	if len(s) > 5 && s[:5] == "XGID=" {
		s = s[5:]
	}
	return splitColon(s)
}

func splitColon(s string) []string {
	var out []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == ':' {
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	out = append(out, s[start:])
	return out
}

func joinXGID(parts []string) string {
	out := parts[0]
	for i := 1; i < len(parts); i++ {
		out += ":" + parts[i]
	}
	return out
}

func TestXGIDMatchRoundTrip(t *testing.T) {
	const opening = "-b----E-C---eE---c-e----B-"
	tests := []struct {
		name string
		id   string
		want Board
	}{
		{
			name: "money jacoby bit stays 1 and is not crawford",
			id:   "XGID=" + opening + ":0:0:1:00:0:0:1:0:10",
			want: func() Board {
				b := NewStartingBoard()
				b.Turn = White
				b.Rules = 1
				return b
			}(),
		},
		{
			name: "crawford 6-2 in a 7",
			id:   "XGID=" + opening + ":1:1:-1:00:6:2:1:7:10",
			want: func() Board {
				b := NewStartingBoard()
				b.Turn = Black
				b.CubeValue = 2
				b.CubeOwner = CubeWhite
				b.ScoreWhite = 6
				b.ScoreBlack = 2
				b.Crawford = true
				b.MatchLength = 7
				b.Rules = 0
				return b
			}(),
		},
		{
			name: "post-crawford encodes rules 0",
			id:   "XGID=" + opening + ":0:0:1:52:6:3:0:7:10",
			want: func() Board {
				b := NewStartingBoard()
				b.Turn = White
				b.SetDice(5, 2)
				b.ScoreWhite = 6
				b.ScoreBlack = 3
				b.MatchLength = 7
				b.Rules = 0
				return b
			}(),
		},
		{
			name: "beavers bit round-trips on a money game",
			id:   "XGID=" + opening + ":0:0:1:00:0:0:3:0:10",
			want: func() Board {
				b := NewStartingBoard()
				b.Turn = White
				b.Rules = 3
				return b
			}(),
		},
		{
			name: "met max 25",
			id:   "XGID=" + opening + ":0:0:1:00:0:0:0:25:10",
			want: func() Board {
				b := NewStartingBoard()
				b.Turn = White
				b.MatchLength = 25
				b.Rules = 0
				return b
			}(),
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseXGID(tc.id)
			if err != nil {
				t.Fatal(err)
			}
			if got.CubeValue != tc.want.CubeValue || got.CubeOwner != tc.want.CubeOwner || got.Turn != tc.want.Turn {
				t.Fatalf("cube/turn got %d %s %s", got.CubeValue, got.CubeOwner, got.Turn)
			}
			if got.Dice != tc.want.Dice {
				t.Fatalf("dice %v, want %v", got.Dice, tc.want.Dice)
			}
			if got.ScoreWhite != tc.want.ScoreWhite || got.ScoreBlack != tc.want.ScoreBlack ||
				got.MatchLength != tc.want.MatchLength || got.Crawford != tc.want.Crawford || got.Rules != tc.want.Rules {
				t.Fatalf("match got white %d black %d len %d crawford %v rules %d",
					got.ScoreWhite, got.ScoreBlack, got.MatchLength, got.Crawford, got.Rules)
			}
			if again := EncodeXGID(&got); again != tc.id {
				t.Fatalf("round-trip\n got %s\nwant %s", again, tc.id)
			}
			// Encoding the fields we asked for, not a mutated parse, matches too.
			if fresh := EncodeXGID(&tc.want); fresh != tc.id {
				t.Fatalf("encode\n got %s\nwant %s", fresh, tc.id)
			}
		})
	}
}

func TestXGIDCrawfordFlag(t *testing.T) {
	const opening = "-b----E-C---eE---c-e----B-"
	tests := []struct {
		name         string
		id           string
		wantErr      bool
		wantCrawford bool
	}{
		{
			name:         "valid crawford",
			id:           "XGID=" + opening + ":0:0:1:00:0:0:1:1:10",
			wantCrawford: true,
		},
		{
			name:    "neither side 1-away",
			id:      "XGID=" + opening + ":0:0:1:00:4:2:1:7:10",
			wantErr: true,
		},
		{
			// Rules 1 with match length 0 is the Jacoby bit, not a Crawford flag.
			name: "money game with the flag set",
			id:   "XGID=" + opening + ":0:0:1:00:0:0:1:0:10",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseXGID(tc.id)
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected an error")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got.Crawford != tc.wantCrawford {
				t.Fatalf("crawford %v, want %v", got.Crawford, tc.wantCrawford)
			}
			if again := EncodeXGID(&got); again != tc.id {
				t.Fatalf("round-trip\n got %s\nwant %s", again, tc.id)
			}
		})
	}
}

func TestXGIDMatchRejects(t *testing.T) {
	const opening = "-b----E-C---eE---c-e----B-"
	tests := []string{
		"XGID=" + opening + ":0:0:1:00:0:0:2:7:10",  // crawford flag only 0 or 1
		"XGID=" + opening + ":0:0:1:00:4:2:1:7:10",  // crawford but neither side 1-away
		"XGID=" + opening + ":0:0:1:00:0:0:4:0:10",  // money rules stop at 3
		"XGID=" + opening + ":0:0:1:00:-1:0:0:7:10", // negative score
		"XGID=" + opening + ":0:0:1:00:0:0:0:-3:10", // negative length
		"XGID=" + opening + ":0:0:1:00:0:0:0:26:10", // MET is 25-away
		"XGID=" + opening + ":0:0:1:00:x:0:0:7:10",
	}
	for _, id := range tests {
		t.Run(id, func(t *testing.T) {
			if _, err := ParseXGID(id); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}
