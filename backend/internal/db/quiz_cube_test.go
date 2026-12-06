package db_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
)

const moneyTakeXGID = "XGID=----EE-------------ee-----:0:0:1:00:0:0:1:0:10"

func TestAddQuizCubePosition(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pip.db")
	database := openQuizDB(t, path)
	defer database.Close()

	got, err := database.RandomQuizCubePosition()
	if err != nil || got != nil {
		t.Fatalf("empty bank %+v err %v, want nil", got, err)
	}

	if err := database.AddQuizCubePosition(moneyTakeXGID, db.CubePromptDouble); err != nil {
		t.Fatal(err)
	}
	if err := database.AddQuizCubePosition(moneyTakeXGID, db.CubePromptDouble); err != nil {
		t.Fatal(err)
	}
	if err := database.AddQuizCubePosition(moneyTakeXGID, db.CubePromptTake); err != nil {
		t.Fatal(err)
	}

	byID, err := database.QuizCubePositionByID(1)
	if err != nil || byID == nil || byID.XGID != moneyTakeXGID || byID.Prompt != db.CubePromptDouble || !byID.Active {
		t.Fatalf("by id %+v err %v", byID, err)
	}
	active, err := database.ActiveQuizCubePosition(moneyTakeXGID, db.CubePromptTake)
	if err != nil || active == nil || active.Prompt != db.CubePromptTake {
		t.Fatalf("active take %+v err %v", active, err)
	}

	seen := map[string]int{}
	for i := 0; i < 12; i++ {
		got, err = database.RandomQuizCubePosition()
		if err != nil || got == nil || got.XGID != moneyTakeXGID {
			t.Fatalf("draw %d %+v err %v", i, got, err)
		}
		seen[got.Prompt]++
	}
	if len(seen) == 0 {
		t.Fatal("random drew nothing")
	}

	cases := []struct {
		name    string
		xgid    string
		prompt  string
		wantErr string
	}{
		{name: "bad prompt", xgid: moneyTakeXGID, prompt: "beaver", wantErr: "invalid cube prompt"},
		{name: "rolled", xgid: "XGID=----EE-------------ee-----:0:0:1:31:0:0:1:0:10", prompt: db.CubePromptDouble, wantErr: "pre-roll"},
		{name: "bad xgid", xgid: "not-an-xgid", prompt: db.CubePromptDouble, wantErr: "invalid quiz cube position"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := database.AddQuizCubePosition(tc.xgid, tc.prompt)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("err %v, want substring %q", err, tc.wantErr)
			}
		})
	}

	b, err := bg.ParseXGID(moneyTakeXGID)
	if err != nil {
		t.Fatal(err)
	}
	if bg.EvaluateCube(&b).Action != bg.ActionDoubleTake {
		t.Fatalf("fixture is not a money take")
	}
}
