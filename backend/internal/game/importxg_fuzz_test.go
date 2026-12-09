package game

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
)

func FuzzImportXG(f *testing.F) {
	dump, err := os.ReadFile(filepath.Join("..", "api", "testdata", "xg", "opening-31.txt"))
	if err != nil {
		f.Fatal(err)
	}
	f.Add(string(dump))
	f.Add(opening31Dump())
	f.Add(opening31Dump()[:len(opening31Dump())/2])
	f.Add("")
	f.Add("not a match file")
	f.Add("XG\x00compressed")
	f.Add("XGID=-b----E-C---eE---c-e----B-:0:0:1:31:0:0:1:0:10\n")
	f.Fuzz(func(t *testing.T, text string) {
		if len(text) > 1<<16 {
			t.Skip()
		}
		ids, err := ExtractXGIDs(text)
		if err != nil {
			return
		}
		for _, id := range ids {
			_, _ = bg.ParseXGID(id)
		}
	})
}
