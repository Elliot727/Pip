package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/testutil"
)

func TestImportJSONLInsertsGoodRow(t *testing.T) {
	database := testutil.OpenDB(t)

	xgid := whiteXGID(t, 3, 1)
	line := `{"xgid":"` + xgid + `","dice":[3,1],"family":"holding","source":"gnu","best":"8/5 6/5"}`
	got, err := importJSONL(strings.NewReader(line+"\n"), "good.jsonl", database, importOpts{})
	if err != nil {
		t.Fatal(err)
	}
	if got.Inserted != 1 || got.Skipped != 0 {
		t.Fatalf("result %+v, want inserted 1", got)
	}
	pos, err := database.ActiveQuizPosition(xgid, [2]int{3, 1})
	if err != nil || pos == nil || pos.Tier != "core" {
		t.Fatalf("row %+v err %v", pos, err)
	}

	again, err := importJSONL(strings.NewReader(`{"xgid":"`+xgid+`","dice":"3-1","source":"xg"}`+"\n"), "dup.jsonl", database, importOpts{})
	if err != nil {
		t.Fatal(err)
	}
	if again.Inserted != 0 || again.Skipped != 1 {
		t.Fatalf("duplicate %+v, want skipped 1", again)
	}

	tagged, err := importJSONL(strings.NewReader(`{"xgid":"`+xgid+`","dice":[3,1],"family":"opening","source":"book","tier":"core"}`+"\n"), "tag.jsonl", database, importOpts{})
	if err != nil {
		t.Fatal(err)
	}
	if tagged.Inserted != 0 || tagged.Skipped != 1 {
		t.Fatalf("tag %+v, want skipped insert", tagged)
	}
	pos, err = database.ActiveQuizPosition(xgid, [2]int{3, 1})
	if err != nil || pos == nil || pos.Family != db.QuizFamilyOpening || pos.Tier != "core" {
		t.Fatalf("tagged %+v err %v", pos, err)
	}
}

func TestImportJSONLRejectsIllegalXGID(t *testing.T) {
	database := testutil.OpenDB(t)

	_, err := importJSONL(strings.NewReader(`{"xgid":"not-an-xgid","dice":[3,1],"source":"gnu"}`+"\n"), "bad.jsonl", database, importOpts{})
	if err == nil || !strings.Contains(err.Error(), "illegal XGID") {
		t.Fatalf("err %v, want illegal XGID", err)
	}
	xgid := whiteXGID(t, 3, 1)
	_, err = importJSONL(strings.NewReader(`{"xgid":"`+xgid+`","dice":[3,1],"family":"theme","source":"gnu"}`+"\n"), "fam.jsonl", database, importOpts{})
	if err == nil || !strings.Contains(err.Error(), "invalid quiz family") {
		t.Fatalf("err %v, want invalid quiz family", err)
	}
	if n := quizRowCount(t, database); n != 0 {
		t.Fatalf("rows %d after reject, want 0", n)
	}
}

func TestImportJSONLReportsAllErrorsAndWritesNothing(t *testing.T) {
	database := testutil.OpenDB(t)

	good := jsonLine(whiteXGID(t, 3, 1), [2]int{3, 1}, "holding", "gnu", "core", "8/5 6/5")
	other := jsonLine(whiteXGID(t, 6, 5), [2]int{6, 5}, "race", "book", "advanced", "")
	body := strings.Join([]string{
		good,
		`{"xgid":"not-an-xgid","dice":[3,1],"source":"gnu"}`,
		other,
		`# comment`,
		`{"xgid":"` + whiteXGID(t, 4, 2) + `","dice":[4,2],"family":"theme","source":"gnu"}`,
	}, "\n") + "\n"

	before := quizRowCount(t, database)
	got, err := importJSONL(strings.NewReader(body), "mixed.jsonl", database, importOpts{})
	if err == nil {
		t.Fatal("want errors")
	}
	if len(got.Errors) != 2 {
		t.Fatalf("errors %+v, want 2", got.Errors)
	}
	if got.Errors[0].Line != 2 || !strings.Contains(got.Errors[0].Message, "illegal XGID") {
		t.Fatalf("line 2 %+v", got.Errors[0])
	}
	if got.Errors[1].Line != 5 || !strings.Contains(got.Errors[1].Message, "invalid quiz family") {
		t.Fatalf("line 5 %+v", got.Errors[1])
	}
	if !strings.Contains(err.Error(), "mixed.jsonl:2:") || !strings.Contains(err.Error(), "mixed.jsonl:5:") {
		t.Fatalf("err %v, want both line numbers", err)
	}
	if n := quizRowCount(t, database); n != before {
		t.Fatalf("rows %d before %d, want unchanged", n, before)
	}
	if got.Inserted != 0 {
		t.Fatalf("inserted %d, want 0", got.Inserted)
	}
}

func TestImportJSONLCheckWritesNothing(t *testing.T) {
	database := testutil.OpenDB(t)

	line := jsonLine(whiteXGID(t, 3, 1), [2]int{3, 1}, "holding", "gnu", "core", "8/5 6/5")
	got, err := importJSONL(strings.NewReader(line+"\n"), "check.jsonl", database, importOpts{check: true})
	if err != nil {
		t.Fatal(err)
	}
	if got.Rows != 1 || got.New != 1 || got.Inserted != 0 || got.Duplicates != 0 {
		t.Fatalf("check %+v", got)
	}
	if n := quizRowCount(t, database); n != 0 {
		t.Fatalf("rows %d after check, want 0", n)
	}

	var buf bytes.Buffer
	if err := writeReport(&buf, got, false, true); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "no writes") || !strings.Contains(out, "holding=1") || !strings.Contains(out, "core=1") {
		t.Fatalf("summary %q", out)
	}
}

func TestImportJSONLBestLossWarningAndStrict(t *testing.T) {
	database := testutil.OpenDB(t)

	xgid := whiteXGID(t, 3, 1)
	line := jsonLine(xgid, [2]int{3, 1}, "opening", "gnu", "core", "13/10 24/23")

	got, err := importJSONL(strings.NewReader(line+"\n"), "warn.jsonl", database, importOpts{})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Warnings) != 1 || got.Inserted != 1 {
		t.Fatalf("warning import %+v", got)
	}
	if got.Warnings[0].Loss == nil || *got.Warnings[0].Loss <= 0 {
		t.Fatalf("want positive loss %+v", got.Warnings[0])
	}
	if !strings.Contains(got.Warnings[0].Message, "13/10 24/23") || !strings.Contains(got.Warnings[0].Message, "loss=") {
		t.Fatalf("warning %q", got.Warnings[0].Message)
	}

	strict, err := importJSONL(strings.NewReader(line+"\n"), "strict.jsonl", database, importOpts{strict: true})
	if err == nil || len(strict.Errors) != 1 {
		t.Fatalf("strict %+v err %v, want error", strict, err)
	}
	if strict.Errors[0].Loss == nil || *strict.Errors[0].Loss <= 0 {
		t.Fatalf("strict loss %+v", strict.Errors[0])
	}
	if !strings.Contains(strict.Errors[0].Message, "loss=") {
		t.Fatalf("strict message %q", strict.Errors[0].Message)
	}
	if strict.Inserted != 0 {
		t.Fatalf("strict inserted %d", strict.Inserted)
	}
}

func TestImportJSONLJSONReport(t *testing.T) {
	xgid := whiteXGID(t, 3, 1)
	line := jsonLine(xgid, [2]int{3, 1}, "holding", "gnu", "core", "13/10 24/23")
	got, err := importJSONL(strings.NewReader(line+"\n"), "out.jsonl", nil, importOpts{check: true})
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := writeReport(&buf, got, true, true); err != nil {
		t.Fatal(err)
	}
	var parsed importReport
	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatalf("json %s err %v", buf.String(), err)
	}
	if parsed.Rows != 1 || parsed.New != 1 || parsed.Inserted != 0 || len(parsed.Warnings) != 1 {
		t.Fatalf("parsed %+v", parsed)
	}
	if parsed.ByFamily["holding"] != 1 || parsed.ByTier["core"] != 1 {
		t.Fatalf("counts %+v %+v", parsed.ByFamily, parsed.ByTier)
	}
}

func TestImportJSONLRejectsNoRealChoice(t *testing.T) {
	database := testutil.OpenDB(t)

	line := jsonLine(forcedWhiteXGID(t), [2]int{1, 2}, "", "gnu", "core", "")
	got, err := importJSONL(strings.NewReader(line+"\n"), "forced.jsonl", database, importOpts{})
	if err == nil || !strings.Contains(err.Error(), "no real choice") {
		t.Fatalf("err %v, want no real choice", err)
	}
	if quizRowCount(t, database) != 0 || got.Inserted != 0 {
		t.Fatalf("wrote forced position %+v", got)
	}
}

func TestRunUsageExit(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run(nil, &stdout, &stderr); code != 2 {
		t.Fatalf("code %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "usage: importquiz") {
		t.Fatalf("stderr %q", stderr.String())
	}
	if code := run([]string{"-bogus", "x.jsonl"}, &stdout, &stderr); code != 2 {
		t.Fatalf("unknown flag code %d", code)
	}
}

func TestRunCheckJSON(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "pip.db")
	file := filepath.Join(dir, "pos.jsonl")
	line := jsonLine(whiteXGID(t, 3, 1), [2]int{3, 1}, "holding", "gnu", "advanced", "8/5 6/5")
	if err := os.WriteFile(file, []byte(line+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := run([]string{"-db", dbPath, "-check", "-json", file}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("code %d stderr %s", code, stderr.String())
	}
	var parsed importReport
	if err := json.Unmarshal(stdout.Bytes(), &parsed); err != nil {
		t.Fatalf("json %s err %v", stdout.String(), err)
	}
	if parsed.Rows != 1 || parsed.New != 1 || parsed.Inserted != 0 || parsed.ByTier["advanced"] != 1 {
		t.Fatalf("parsed %+v", parsed)
	}
	database, err := db.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	if n := quizRowCount(t, database); n != 0 {
		t.Fatalf("rows %d after -check", n)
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

func jsonLine(xgid string, dice [2]int, family, source, tier, best string) string {
	raw := importRow{
		XGID:   xgid,
		Family: family,
		Source: source,
		Tier:   tier,
	}
	raw.Dice, _ = json.Marshal(dice)
	if best != "" {
		raw.Best, _ = json.Marshal(best)
	}
	b, _ := json.Marshal(raw)
	return string(b)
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

func forcedWhiteXGID(t *testing.T) string {
	t.Helper()
	var b bg.Board
	b.Turn = bg.White
	b.CubeValue = 1
	b.Points[1] = 1
	b.OffWhite = 14
	b.OffBlack = 15
	b.SetDice(1, 2)
	return bg.EncodeXGID(&b)
}

func quizRowCount(t *testing.T, database *db.DB) int {
	t.Helper()
	n, err := database.CountQuizPositions()
	if err != nil {
		t.Fatal(err)
	}
	return n
}
