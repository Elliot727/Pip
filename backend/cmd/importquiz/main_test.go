package main

import (
	"strings"
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/testutil"
)

func TestImportJSONLInsertsGoodRow(t *testing.T) {
	database := testutil.OpenDB(t)

	xgid := whiteXGID(t, 3, 1)
	line := `{"xgid":"` + xgid + `","dice":[3,1],"family":"holding","source":"gnu","best":"13/10 24/23"}`
	got, err := importJSONL(strings.NewReader(line+"\n"), database)
	if err != nil {
		t.Fatal(err)
	}
	if got.inserted != 1 || got.skipped != 0 {
		t.Fatalf("result %+v, want inserted 1", got)
	}
	pos, err := database.ActiveQuizPosition(xgid, [2]int{3, 1})
	if err != nil || pos == nil || pos.Tier != "core" {
		t.Fatalf("row %+v err %v", pos, err)
	}

	again, err := importJSONL(strings.NewReader(`{"xgid":"`+xgid+`","dice":"3-1","source":"xg"}`+"\n"), database)
	if err != nil {
		t.Fatal(err)
	}
	if again.inserted != 0 || again.skipped != 1 {
		t.Fatalf("duplicate %+v, want skipped 1", again)
	}

	tagged, err := importJSONL(strings.NewReader(`{"xgid":"`+xgid+`","dice":[3,1],"family":"opening","source":"book","tier":"core"}`+"\n"), database)
	if err != nil {
		t.Fatal(err)
	}
	if tagged.inserted != 0 || tagged.skipped != 1 {
		t.Fatalf("tag %+v, want skipped insert", tagged)
	}
	pos, err = database.ActiveQuizPosition(xgid, [2]int{3, 1})
	if err != nil || pos == nil || pos.Family != db.QuizFamilyOpening || pos.Tier != "core" {
		t.Fatalf("tagged %+v err %v", pos, err)
	}
}

func TestImportJSONLRejectsIllegalXGID(t *testing.T) {
	database := testutil.OpenDB(t)

	_, err := importJSONL(strings.NewReader(`{"xgid":"not-an-xgid","dice":[3,1],"source":"gnu"}`+"\n"), database)
	if err == nil || !strings.Contains(err.Error(), "illegal XGID") {
		t.Fatalf("err %v, want illegal XGID", err)
	}
	xgid := whiteXGID(t, 3, 1)
	_, err = importJSONL(strings.NewReader(`{"xgid":"`+xgid+`","dice":[3,1],"family":"theme","source":"gnu"}`+"\n"), database)
	if err == nil || !strings.Contains(err.Error(), "invalid quiz family") {
		t.Fatalf("err %v, want invalid quiz family", err)
	}
	got, err := database.RandomQuizPosition("", "")
	if err != nil {
		t.Fatal(err)
	}
	if got != nil {
		t.Fatalf("rows after reject, want 0: %+v", got)
	}
}

func TestParseImportLine(t *testing.T) {
	xgid := whiteXGID(t, 6, 5)
	row, err := parseImportLine(`{"xgid":"` + xgid + `","dice":[6,5],"family":"prime","source":"book","tier":"advanced"}`)
	if err != nil {
		t.Fatal(err)
	}
	if row.Dice != [2]int{6, 5} || row.Family != "prime" || row.Source != "book" || row.Tier != "advanced" {
		t.Fatalf("%+v", row)
	}
	if err := validateImport(row); err != nil {
		t.Fatal(err)
	}

	row, err = parseImportLine(`{"xgid":"` + blackXGID(t, 3, 1) + `","dice":[3,1],"source":"gnu"}`)
	if err != nil {
		t.Fatal(err)
	}
	if err := validateImport(row); err == nil || !strings.Contains(err.Error(), "White to move") {
		t.Fatalf("err %v, want White to move", err)
	}
}

func whiteXGID(t *testing.T, d1, d2 int) string {
	t.Helper()
	b := testutil.WithDice(testutil.StartBoard(), d1, d2)
	b.Turn = bg.White
	return bg.EncodeXGID(&b)
}

func blackXGID(t *testing.T, d1, d2 int) string {
	t.Helper()
	b := testutil.WithDice(testutil.StartBoard(), d1, d2)
	b.Turn = bg.Black
	return bg.EncodeXGID(&b)
}
