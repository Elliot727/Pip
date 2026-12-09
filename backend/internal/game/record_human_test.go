package game

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/gamelog"
)

func TestPersistCopiesHumanSide(t *testing.T) {
	tests := []struct {
		name string
		sess *Session
		want uint8
	}{
		{
			name: "default white",
			sess: &Session{ID: "white", Created: time.Unix(1, 0).UTC(), Board: bg.NewStartingBoard()},
			want: gamelog.SideWhite,
		},
		{
			name: "played as black",
			sess: &Session{ID: "black", Created: time.Unix(2, 0).UTC(), Board: bg.NewStartingBoard(), Human: bg.Black},
			want: gamelog.SideBlack,
		},
		{
			name: "import stays unknown",
			sess: &Session{
				ID: "imp", Created: time.Unix(3, 0).UTC(), Board: bg.NewStartingBoard(),
				Human: bg.Black, Source: ImportSource,
			},
			want: 0,
		},
	}
	path := filepath.Join(t.TempDir(), "pip.db")
	database, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Errorf("close db: %v", err)
		}
	})
	store := NewStore(database)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := store.persist(tc.sess, "finished"); err != nil {
				t.Fatal(err)
			}
			got, err := database.GetGame(tc.sess.ID)
			if err != nil {
				t.Fatal(err)
			}
			if got.Log == nil || got.Log.Header.HumanSide != tc.want {
				t.Fatalf("HumanSide %v, want %d", got.Log, tc.want)
			}
			if tc.want == gamelog.SideBlack && got.HumanSide != "black" {
				t.Fatalf("summary HumanSide %q", got.HumanSide)
			}
			if tc.want == gamelog.SideWhite && got.HumanSide != "white" {
				t.Fatalf("summary HumanSide %q", got.HumanSide)
			}
			if tc.want == 0 && got.HumanSide != "" {
				t.Fatalf("legacy summary HumanSide %q", got.HumanSide)
			}
		})
	}
}
