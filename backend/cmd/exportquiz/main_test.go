package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"io"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
	_ "modernc.org/sqlite"
)

type roundTripKey struct {
	XGID   string
	Dice   [2]int
	Family string
	Tier   string
	Source string
}

func TestExportRoundTrip(t *testing.T) {
	srcPath := filepath.Join(t.TempDir(), "src.db")
	src := openDB(t, srcPath)
	defer src.Close()

	want := map[roundTripKey]struct{}{}
	families := []string{db.QuizFamilyOpening, db.QuizFamilyPrime, db.QuizFamilyHolding, ""}
	tiers := []string{"core", "advanced"}
	sources := []string{db.QuizSourceSeed, "gnu"}
	for i := 0; i < 24; i++ {
		dice := [2]int{3, 1}
		xgid := uniqueXGID(i, dice)
		family := families[i%len(families)]
		tier := tiers[i%len(tiers)]
		source := sources[i%len(sources)]
		inserted, err := src.ImportQuizPosition(xgid, dice, tier, family, source)
		if err != nil || !inserted {
			t.Fatalf("insert %d inserted=%v err %v", i, inserted, err)
		}
		want[roundTripKey{XGID: xgid, Dice: dice, Family: family, Tier: tier, Source: source}] = struct{}{}
	}

	var jsonl bytes.Buffer
	var summary bytes.Buffer
	if err := exportQuiz(src, &jsonl, &summary, db.QuizPositionFilter{}); err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(jsonl.String(), "\n"); n != 24 {
		t.Fatalf("lines %d, want 24", n)
	}
	if !strings.Contains(summary.String(), "exported 24 ranked quiz positions") {
		t.Fatalf("summary %q", summary.String())
	}
	if !strings.Contains(summary.String(), "tier core=12 advanced=12") {
		t.Fatalf("tier summary %q", summary.String())
	}
	if !strings.Contains(summary.String(), "opening=6") || !strings.Contains(summary.String(), "prime=6") || !strings.Contains(summary.String(), "holding=6") || !strings.Contains(summary.String(), "untagged=6") {
		t.Fatalf("family summary %q", summary.String())
	}

	dst := openDB(t, filepath.Join(t.TempDir(), "dst.db"))
	defer dst.Close()
	got := importJSONL(t, dst, jsonl.String())
	if len(got) != len(want) {
		t.Fatalf("imported %d, want %d", len(got), len(want))
	}
	for key := range want {
		if _, ok := got[key]; !ok {
			t.Fatalf("missing %+v", key)
		}
	}
}

func TestExportFiltersAndInactive(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pip.db")
	database := openDB(t, path)
	defer database.Close()

	opening := uniqueXGID(0, [2]int{3, 1})
	prime := uniqueXGID(1, [2]int{3, 1})
	retired := uniqueXGID(2, [2]int{3, 1})
	if _, err := database.ImportQuizPosition(opening, [2]int{3, 1}, "core", db.QuizFamilyOpening, "book"); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ImportQuizPosition(prime, [2]int{3, 1}, "advanced", db.QuizFamilyPrime, "gnu"); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ImportQuizPosition(retired, [2]int{3, 1}, "core", db.QuizFamilyOpening, "book"); err != nil {
		t.Fatal(err)
	}
	setActive(t, path, retired, 0)

	var jsonl bytes.Buffer
	var summary bytes.Buffer
	if err := exportQuiz(database, &jsonl, &summary, db.QuizPositionFilter{Family: db.QuizFamilyOpening}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(summary.String(), "skipped 1 inactive") {
		t.Fatalf("summary %q", summary.String())
	}
	got := parseJSONL(t, jsonl.String())
	if len(got) != 1 || got[0].XGID != opening {
		t.Fatalf("family filter %+v", got)
	}

	jsonl.Reset()
	summary.Reset()
	if err := exportQuiz(database, &jsonl, &summary, db.QuizPositionFilter{Tier: "advanced"}); err != nil {
		t.Fatal(err)
	}
	got = parseJSONL(t, jsonl.String())
	if len(got) != 1 || got[0].XGID != prime {
		t.Fatalf("tier filter %+v", got)
	}

	jsonl.Reset()
	if err := exportQuiz(database, &jsonl, io.Discard, db.QuizPositionFilter{Source: "gnu"}); err != nil {
		t.Fatal(err)
	}
	got = parseJSONL(t, jsonl.String())
	if len(got) != 1 || got[0].XGID != prime {
		t.Fatalf("source filter %+v", got)
	}

	jsonl.Reset()
	summary.Reset()
	if err := exportQuiz(database, &jsonl, &summary, db.QuizPositionFilter{IncludeInactive: true}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(summary.String(), "skipped") {
		t.Fatalf("include-inactive summary %q", summary.String())
	}
	got = parseJSONL(t, jsonl.String())
	if len(got) != 3 {
		t.Fatalf("include-inactive %d rows, want 3", len(got))
	}
	ids := map[string]bool{}
	for _, row := range got {
		ids[row.XGID] = true
		if extra := extraKeys(t, row.raw); extra != "" {
			t.Fatalf("extra JSON fields %s", extra)
		}
	}
	if !ids[opening] || !ids[prime] || !ids[retired] {
		t.Fatalf("include-inactive missing ids %+v", ids)
	}

	if err := exportQuiz(database, io.Discard, io.Discard, db.QuizPositionFilter{Family: "theme"}); err == nil || !strings.Contains(err.Error(), "invalid quiz family") {
		t.Fatalf("err %v, want invalid quiz family", err)
	}
}

func TestExportReproducible(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pip.db")
	database := openDB(t, path)
	defer database.Close()
	for i := 0; i < 1000; i++ {
		dice := [2]int{3, 1}
		if _, err := database.ImportQuizPosition(uniqueXGID(i, dice), dice, "core", "", db.QuizSourceSeed); err != nil {
			t.Fatal(err)
		}
	}
	var first, second bytes.Buffer
	if err := exportQuiz(database, &first, io.Discard, db.QuizPositionFilter{}); err != nil {
		t.Fatal(err)
	}
	if err := exportQuiz(database, &second, io.Discard, db.QuizPositionFilter{}); err != nil {
		t.Fatal(err)
	}
	if first.Len() != second.Len() || !bytes.Equal(first.Bytes(), second.Bytes()) {
		t.Fatalf("exports differ: %d vs %d bytes", first.Len(), second.Len())
	}
	if n := strings.Count(first.String(), "\n"); n != 1000 {
		t.Fatalf("lines %d, want 1000", n)
	}
}

func openDB(t *testing.T, path string) *db.DB {
	t.Helper()
	database, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	return database
}

func uniqueXGID(score int, dice [2]int) string {
	b := bg.NewStartingBoard()
	b.Turn = bg.White
	b.SetDice(int8(dice[0]), int8(dice[1]))
	b.ScoreWhite = score
	return bg.EncodeXGID(&b)
}

func importJSONL(t *testing.T, database *db.DB, raw string) map[roundTripKey]struct{} {
	t.Helper()
	out := map[roundTripKey]struct{}{}
	for _, row := range parseJSONL(t, raw) {
		inserted, err := database.ImportQuizPosition(row.XGID, row.Dice, row.Tier, row.Family, row.Source)
		if err != nil || !inserted {
			t.Fatalf("import %+v inserted=%v err %v", row, inserted, err)
		}
		out[roundTripKey{XGID: row.XGID, Dice: row.Dice, Family: row.Family, Tier: row.Tier, Source: row.Source}] = struct{}{}
	}
	return out
}

type parsedLine struct {
	jsonlRow
	raw []byte
}

func parseJSONL(t *testing.T, raw string) []parsedLine {
	t.Helper()
	var out []parsedLine
	for _, line := range strings.Split(strings.TrimSuffix(raw, "\n"), "\n") {
		if line == "" {
			continue
		}
		var row jsonlRow
		if err := json.Unmarshal([]byte(line), &row); err != nil {
			t.Fatalf("line %q: %v", line, err)
		}
		out = append(out, parsedLine{jsonlRow: row, raw: []byte(line)})
	}
	return out
}

func extraKeys(t *testing.T, raw []byte) string {
	t.Helper()
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil {
		t.Fatal(err)
	}
	allowed := map[string]bool{"xgid": true, "dice": true, "family": true, "source": true, "tier": true}
	var extra []string
	for k := range obj {
		if !allowed[k] {
			extra = append(extra, k)
		}
	}
	return strings.Join(extra, ",")
}

func setActive(t *testing.T, path, xgid string, active int) {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	res, err := sqlDB.Exec(`UPDATE quiz_position SET active=? WHERE xgid=?`, active, xgid)
	if err != nil {
		t.Fatal(err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("updated %d rows for %s", n, xgid)
	}
}
