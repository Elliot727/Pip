package bg

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// Update: go test -short ./internal/bg/ -run GenLegalFixtures -update
var updateLegalFixtures = flag.Bool("update", false, "write frontend/src/lib/testdata/legal_moves.json")

type legalFixtureBoard struct {
	Points   []int `json:"points"`
	BarWhite int   `json:"barWhite"`
	BarBlack int   `json:"barBlack"`
	OffWhite int   `json:"offWhite"`
	OffBlack int   `json:"offBlack"`
}

type legalFixturePlay struct {
	From int `json:"from"`
	To   int `json:"to"`
}

type legalFixtureCase struct {
	Board legalFixtureBoard    `json:"board"`
	Side  string               `json:"side"`
	Dice  [2]int               `json:"dice"`
	Moves [][]legalFixturePlay `json:"moves"`
}

type legalFixtureFile struct {
	Cases []legalFixtureCase `json:"cases"`
}

func TestGenLegalFixtures(t *testing.T) {
	if !*updateLegalFixtures {
		t.Skip("pass -update to write frontend/src/lib/testdata/legal_moves.json")
	}

	cases := collectLegalFixtureCases()
	if len(cases) < 400 {
		t.Fatalf("need >=400 cases, got %d", len(cases))
	}

	raw, err := marshalLegalFixtures(legalFixtureFile{Cases: cases})
	if err != nil {
		t.Fatal(err)
	}
	out := legalFixturePath()
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(out, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("wrote %d cases to %s", len(cases), out)
}

func collectLegalFixtureCases() []legalFixtureCase {
	seen := map[string]bool{}
	var cases []legalFixtureCase
	add := func(b Board, side Color, d1, d2 int8) {
		b.Turn = side
		b.SetDice(d1, d2)
		key := fixtureKey(b, side, d1, d2)
		if seen[key] {
			return
		}
		seen[key] = true
		cases = append(cases, snapshotLegalCase(b, side, d1, d2))
	}

	// Required shapes (every roll), then a deterministic post-opening grid.
	// Skip doubles on the second ply: opening 66 move lists are huge.
	specials := []struct {
		b    Board
		side Color
	}{
		{barBlockedBoard(), White},
		{bearOffOvershootBoard(), White},
		{blackBearOffOvershootBoard(), Black},
		{oneDieOnlyBoard(), White},
		{oneCheckerLeftBoard(), White},
		{noLegalMoveBoard(), White},
		{hitAndBarBoard(), Black},
		{closedBoardPass(), White},
	}
	for _, s := range specials {
		for d1 := int8(1); d1 <= 6; d1++ {
			for d2 := d1; d2 <= 6; d2++ {
				add(s.b, s.side, d1, d2)
			}
		}
	}

	start := NewStartingBoard()
	for d1 := int8(1); d1 <= 6; d1++ {
		for d2 := d1; d2 <= 6; d2++ {
			add(start, White, d1, d2)
			add(start, Black, d1, d2)
		}
	}
	for d1 := int8(1); d1 <= 6; d1++ {
		for d2 := d1; d2 <= 6; d2++ {
			b := NewStartingBoard()
			b.Turn = White
			b.SetDice(d1, d2)
			moves := b.LegalMoves()
			if len(moves) == 0 || len(moves[0].Plays) == 0 {
				continue
			}
			next := b.Clone()
			next.ApplyMoveForced(moves[0])
			for e1 := int8(1); e1 <= 6; e1++ {
				for e2 := e1; e2 <= 6; e2++ {
					if e1 == e2 {
						continue
					}
					add(next, Black, e1, e2)
				}
			}
		}
	}
	return cases
}

func snapshotLegalCase(b Board, side Color, d1, d2 int8) legalFixtureCase {
	pts := make([]int, 25)
	for i := 0; i < 25; i++ {
		pts[i] = int(b.Points[i])
	}
	legal := b.LegalMoves()
	moves := make([][]legalFixturePlay, 0, len(legal))
	for _, m := range legal {
		plays := make([]legalFixturePlay, 0, len(m.Plays))
		for _, p := range m.Plays {
			plays = append(plays, legalFixturePlay{From: int(p.From), To: int(p.To)})
		}
		moves = append(moves, plays)
	}
	return legalFixtureCase{
		Board: legalFixtureBoard{
			Points:   pts,
			BarWhite: int(b.BarWhite),
			BarBlack: int(b.BarBlack),
			OffWhite: int(b.OffWhite),
			OffBlack: int(b.OffBlack),
		},
		Side:  side.String(),
		Dice:  [2]int{int(d1), int(d2)},
		Moves: moves,
	}
}

func fixtureKey(b Board, side Color, d1, d2 int8) string {
	buf := make([]byte, 0, 40)
	for i := 1; i <= 24; i++ {
		buf = append(buf, byte(b.Points[i]+15))
	}
	buf = append(buf,
		byte(b.BarWhite), byte(b.BarBlack),
		byte(b.OffWhite), byte(b.OffBlack),
		byte(side), byte(d1), byte(d2),
	)
	return string(buf)
}

func marshalLegalFixtures(doc legalFixtureFile) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(doc); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func legalFixturePath() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		panic("runtime.Caller")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", ".."))
	return filepath.Join(root, "frontend", "src", "lib", "testdata", "legal_moves.json")
}

func barBlockedBoard() Board {
	var b Board
	b.BarWhite = 1
	b.OffWhite = 14
	b.Points[24] = -2
	b.Points[18] = -2
	b.OffBlack = 11
	return b
}

func bearOffOvershootBoard() Board {
	var b Board
	b.Points[5] = 8
	b.Points[4] = 7
	b.Points[24] = -2
	b.OffBlack = 13
	return b
}

func blackBearOffOvershootBoard() Board {
	var b Board
	b.Points[23] = -6
	b.Points[24] = -6
	b.OffBlack = 3
	b.Points[6] = 2
	b.OffWhite = 13
	return b
}

func oneDieOnlyBoard() Board {
	var b Board
	b.Points[4] = 1
	b.OffWhite = 14
	b.Points[3] = -2
	b.OffBlack = 13
	return b
}

func oneCheckerLeftBoard() Board {
	var b Board
	b.Points[6] = 1
	b.OffWhite = 14
	b.Points[19] = -1
	b.OffBlack = 14
	return b
}

func noLegalMoveBoard() Board {
	var b Board
	b.BarWhite = 1
	b.OffWhite = 14
	for p := 19; p <= 24; p++ {
		b.Points[p] = -2
	}
	b.OffBlack = 3
	return b
}

func hitAndBarBoard() Board {
	var b Board
	b.Points[6] = 1
	b.Points[1] = -1
	b.OffWhite = 14
	b.OffBlack = 14
	return b
}

func closedBoardPass() Board {
	return noLegalMoveBoard()
}
