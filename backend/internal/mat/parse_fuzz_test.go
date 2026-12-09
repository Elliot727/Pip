package mat

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
)

func FuzzMatParse(f *testing.F) {
	for _, name := range []string{"sample.mat", "malformed.mat"} {
		b, err := os.ReadFile(filepath.Join("..", "api", "testdata", "imports", name))
		if err != nil {
			f.Fatal(err)
		}
		f.Add(string(b))
	}
	f.Add(`
 1 point match

 Game 1
 White : 0                           Black : 0
  1) 31: 8/5 6/5                     42: 8/4 6/4
  2)  Wins 1 point
`)
	f.Add(`
 1 point match

 Game 1
 A : 0                               B : 0
  1) 31: 8/5 6/5                     Doubles => 2
     Takes
  2) 11: Cannot Move                 65: 24/18 13/8
  3)                                 Wins 1 point
`)
	f.Add("")
	f.Add("hello world")
	f.Add("Game 1\n  1) 31: 8/5 6/5\n")
	f.Add("binary\x00mat")
	f.Fuzz(func(t *testing.T, text string) {
		if len(text) > 1<<16 {
			t.Skip()
		}
		file, err := Parse(text)
		if err != nil {
			return
		}
		_ = replayMat(file)
	})
}

func replayMat(file *File) error {
	for _, g := range file.Games {
		b := bg.NewStartingBoard()
		for _, ply := range g.Plies {
			switch ply.Kind {
			case ActPlay:
				b.Turn = ply.Side
				b.SetDice(ply.D1, ply.D2)
				if err := b.ApplyMove(bg.Move{Plays: ply.Hops}); err != nil {
					return err
				}
				b.Turn = b.Turn.Opp()
			case ActPass:
				b.Turn = ply.Side.Opp()
			}
		}
	}
	return nil
}
