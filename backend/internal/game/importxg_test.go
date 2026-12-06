package game

import (
	"strings"
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
)

func opening31Dump() string {
	before := bg.NewStartingBoard()
	before.Turn = bg.White
	before.SetDice(3, 1)
	after := before.Clone()
	if err := after.ApplyMove(bg.Move{Plays: []bg.Play{{From: 8, To: 5}, {From: 6, To: 5}}}); err != nil {
		panic(err)
	}
	after.Turn = bg.Black
	after.Dice = [2]int8{}
	after.Remaining = nil
	return bg.EncodeXGID(&before) + "\n" + bg.EncodeXGID(&after) + "\n"
}

func TestExtractXGIDs(t *testing.T) {
	ids, err := ExtractXGIDs("# Extreme Gammon text dump\n" + opening31Dump())
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 2 {
		t.Fatalf("got %d ids %v", len(ids), ids)
	}
	if !strings.HasPrefix(ids[0], "XGID=") || !strings.Contains(ids[0], ":31:") {
		t.Fatalf("first %s", ids[0])
	}
}

func TestExtractXGIDsRejectsBinary(t *testing.T) {
	if _, err := ExtractXGIDs("XG\x00compressed"); err == nil || !strings.Contains(err.Error(), "binary") {
		t.Fatalf("got %v", err)
	}
}

func TestExtractXGIDsMissing(t *testing.T) {
	if _, err := ExtractXGIDs("not a match file"); err == nil || !strings.Contains(err.Error(), "no XGID") {
		t.Fatalf("got %v", err)
	}
}

func TestExtractXGIDsBareLine(t *testing.T) {
	raw := opening31Dump()
	bare := strings.ReplaceAll(raw, "XGID=", "")
	ids, err := ExtractXGIDs(bare)
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 2 {
		t.Fatalf("got %d", len(ids))
	}
}

func TestImportXGSkipsCubeOnly(t *testing.T) {
	before := bg.NewStartingBoard()
	before.Turn = bg.White
	before.Dice = [2]int8{}
	cube := before.Clone()
	cube.CubeValue = 2
	cube.CubeOwner = bg.CubeWhite
	play := before.Clone()
	play.SetDice(3, 1)
	after := play.Clone()
	if err := after.ApplyMove(bg.Move{Plays: []bg.Play{{From: 8, To: 5}, {From: 6, To: 5}}}); err != nil {
		t.Fatal(err)
	}
	after.Turn = bg.Black
	after.Dice = [2]int8{}
	after.Remaining = nil
	dump := strings.Join([]string{
		bg.EncodeXGID(&before),
		bg.EncodeXGID(&cube),
		bg.EncodeXGID(&play),
		bg.EncodeXGID(&after),
	}, "\n")
	ids, err := ExtractXGIDs(dump)
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 4 {
		t.Fatalf("got %d", len(ids))
	}
	sess := &Session{}
	plays := 0
	boards := make([]bg.Board, len(ids))
	for i, id := range ids {
		b, err := bg.ParseXGID(id)
		if err != nil {
			t.Fatal(err)
		}
		boards[i] = b
	}
	for i := 0; i < len(boards)-1; i++ {
		n, err := sess.importTransition(boards[i], boards[i+1], i+1)
		if err != nil {
			t.Fatal(err)
		}
		plays += n
	}
	if plays != 1 {
		t.Fatalf("plays %d", plays)
	}
}
