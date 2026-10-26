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
