package db_test

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/rating"
	_ "modernc.org/sqlite"
)

func TestAddCuratedQuizPosition(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pip.db")
	database := openQuizDB(t, path)
	defer database.Close()
	xgid := quizXGID(bg.White, bg.CubeCentre, [2]int{3, 1})
	cases := []struct {
		name    string
		xgid    string
		dice    [2]int
		tier    string
		wantErr string
	}{
		{name: "insert", xgid: xgid, dice: [2]int{3, 1}, tier: "core"},
		{name: "duplicate ignored", xgid: xgid, dice: [2]int{3, 1}, tier: "advanced"},
		{name: "bad tier", xgid: xgid, dice: [2]int{4, 2}, tier: "expert", wantErr: "invalid quiz tier"},
		{name: "die zero", xgid: xgid, dice: [2]int{0, 1}, tier: "core", wantErr: "invalid quiz position"},
		{name: "die high", xgid: xgid, dice: [2]int{1, 7}, tier: "core", wantErr: "invalid quiz position"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := database.AddCuratedQuizPosition(tc.xgid, tc.dice, tc.tier)
			if tc.wantErr == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("err %v, want substring %q", err, tc.wantErr)
			}
		})
	}
	if n := quizCount(t, path); n != 1 {
		t.Fatalf("rows %d, want 1", n)
	}
	if got := quizTier(t, path, xgid); got != "core" {
		t.Fatalf("tier %q, want core after a duplicate advanced insert", got)
	}
	if got := quizTurns(t, path)[xgid]; got != 1 {
		t.Fatalf("turn %d, want 1", got)
	}
	if got := quizSource(t, path, xgid); got != db.QuizSourceSeed {
		t.Fatalf("source %q, want %s", got, db.QuizSourceSeed)
	}
}

func TestImportQuizPosition(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pip.db")
	database := openQuizDB(t, path)
	defer database.Close()
	xgid := quizXGID(bg.White, bg.CubeCentre, [2]int{5, 2})

	inserted, err := database.ImportQuizPosition(xgid, [2]int{5, 2}, "advanced", "holding", "gnu")
	if err != nil || !inserted {
		t.Fatalf("insert inserted=%v err %v", inserted, err)
	}
	if got := quizSource(t, path, xgid); got != "gnu" {
		t.Fatalf("source %q, want gnu", got)
	}
	if got := quizFamily(t, path, xgid); got != "holding" {
		t.Fatalf("family %q, want holding", got)
	}
	if got := quizTier(t, path, xgid); got != "advanced" {
		t.Fatalf("tier %q, want advanced", got)
	}

	again, err := database.ImportQuizPosition(xgid, [2]int{5, 2}, "core", "prime", "xg")
	if err != nil || again {
		t.Fatalf("duplicate inserted=%v err %v, want skipped insert", again, err)
	}
	if got := quizSource(t, path, xgid); got != "gnu" {
		t.Fatalf("source after duplicate %q, want gnu", got)
	}
	if got := quizFamily(t, path, xgid); got != db.QuizFamilyPrime {
		t.Fatalf("family after duplicate %q, want import to tag the row", got)
	}
	if got := quizTier(t, path, xgid); got != "core" {
		t.Fatalf("tier after duplicate %q, want core", got)
	}

	_, err = database.ImportQuizPosition(xgid, [2]int{5, 2}, "core", "theme", "gnu")
	if err == nil || !strings.Contains(err.Error(), "invalid quiz family") {
		t.Fatalf("err %v, want invalid quiz family", err)
	}

	_, err = database.ImportQuizPosition(xgid, [2]int{4, 3}, "core", "", "")
	if err == nil || !strings.Contains(err.Error(), "invalid quiz source") {
		t.Fatalf("err %v, want invalid quiz source", err)
	}
	_, err = database.ImportQuizPosition("not-an-xgid", [2]int{3, 1}, "core", "", "gnu")
	if err == nil || !strings.Contains(err.Error(), "invalid quiz position") {
		t.Fatalf("err %v, want invalid quiz position", err)
	}
}

func TestRandomQuizPosition(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pip.db")
	database := openQuizDB(t, path)
	defer database.Close()

	got, err := database.RandomQuizPosition("", "")
	if err != nil || got != nil {
		t.Fatalf("empty bank %+v err %v, want nil", got, err)
	}

	whiteCube := quizXGID(bg.White, bg.CubeBlack, [2]int{3, 1})
	black := quizXGID(bg.Black, bg.CubeCentre, [2]int{4, 2})
	inactive := quizXGID(bg.White, bg.CubeCentre, [2]int{6, 5})
	if !strings.Contains(whiteCube, ":-1:") || !strings.Contains(black, ":-1:") {
		t.Fatalf("fixtures must contain :-1: so the old cube-owner match would hide them\nwhite %s\nblack %s", whiteCube, black)
	}
	decoded, err := bg.DecodeXGID(whiteCube)
	if err != nil || decoded.Turn != bg.White || decoded.CubeOwner != bg.CubeBlack {
		t.Fatalf("white cube fixture turn %s owner %s err %v", decoded.Turn, decoded.CubeOwner, err)
	}
	rows := []struct {
		xgid string
		dice [2]int
		tier string
	}{
		{xgid: inactive, dice: [2]int{6, 5}, tier: "core"},
		{xgid: black, dice: [2]int{4, 2}, tier: "core"},
		{xgid: whiteCube, dice: [2]int{3, 1}, tier: "advanced"},
	}
	for _, row := range rows {
		if err := database.AddCuratedQuizPosition(row.xgid, row.dice, row.tier); err != nil {
			t.Fatal(err)
		}
	}
	setQuizActive(t, path, inactive, 0)

	for i := 0; i < 8; i++ {
		got, err = database.RandomQuizPosition("", "")
		if err != nil || got == nil || got.XGID != whiteCube || !got.Active || got.Dice != [2]int{3, 1} {
			t.Fatalf("draw %d %+v err %v, want the active white cube-owner -1 row", i, got, err)
		}
	}
}

func TestRandomQuizPositionTier(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pip.db")
	database := openQuizDB(t, path)
	defer database.Close()

	core := quizXGID(bg.White, bg.CubeCentre, [2]int{3, 1})
	advanced := quizXGID(bg.White, bg.CubeBlack, [2]int{6, 5})
	if err := database.AddCuratedQuizPosition(core, [2]int{3, 1}, "core"); err != nil {
		t.Fatal(err)
	}
	if err := database.AddCuratedQuizPosition(advanced, [2]int{6, 5}, "advanced"); err != nil {
		t.Fatal(err)
	}

	got, err := database.RandomQuizPosition("core", "")
	if err != nil || got == nil || got.XGID != core || got.Tier != "core" {
		t.Fatalf("core %+v err %v", got, err)
	}
	got, err = database.RandomQuizPosition("advanced", "")
	if err != nil || got == nil || got.XGID != advanced || got.Tier != "advanced" {
		t.Fatalf("advanced %+v err %v", got, err)
	}
	got, err = database.RandomQuizPosition("expert", "")
	if err != nil || got != nil {
		t.Fatalf("unknown tier %+v err %v, want nil", got, err)
	}
}

func TestRandomQuizPositionFamily(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pip.db")
	database := openQuizDB(t, path)
	defer database.Close()

	opening := quizXGID(bg.White, bg.CubeCentre, [2]int{3, 1})
	holding := quizXGID(bg.White, bg.CubeCentre, [2]int{6, 5})
	prime := quizXGID(bg.White, bg.CubeCentre, [2]int{4, 2})
	if err := database.AddCuratedQuizPosition(opening, [2]int{3, 1}, "core"); err != nil {
		t.Fatal(err)
	}
	if err := database.AddCuratedQuizPosition(prime, [2]int{4, 2}, "core"); err != nil {
		t.Fatal(err)
	}
	if err := database.SetQuizPositionFamily(prime, [2]int{4, 2}, "prime"); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ImportQuizPosition(holding, [2]int{6, 5}, "advanced", db.QuizFamilyHolding, "gnu"); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ImportQuizPosition(opening, [2]int{3, 1}, "core", db.QuizFamilyOpening, "book"); err != nil {
		t.Fatal(err)
	}
	if got := quizFamily(t, path, opening); got != db.QuizFamilyOpening {
		t.Fatalf("opening family %q, want import to tag a seedquiz row", got)
	}
	if got := quizSource(t, path, opening); got != db.QuizSourceSeed {
		t.Fatalf("opening source %q, want seedquiz after a tag-in-place", got)
	}

	got, err := database.RandomQuizPosition("", db.QuizFamilyHolding)
	if err != nil || got == nil || got.XGID != holding || got.Family != db.QuizFamilyHolding || got.Tier != "advanced" {
		t.Fatalf("holding %+v err %v", got, err)
	}
	got, err = database.RandomQuizPosition("core", db.QuizFamilyOpening)
	if err != nil || got == nil || got.XGID != opening {
		t.Fatalf("opening %+v err %v", got, err)
	}
	got, err = database.RandomQuizPosition("", "prime")
	if err != nil || got == nil || got.XGID != prime {
		t.Fatalf("prime %+v err %v", got, err)
	}
	got, err = database.RandomQuizPosition("advanced", db.QuizFamilyOpening)
	if err != nil || got != nil {
		t.Fatalf("core opening as advanced %+v err %v, want nil", got, err)
	}
	got, err = database.RandomQuizPosition("", "backgame")
	if err != nil || got != nil {
		t.Fatalf("empty backgame %+v err %v, want nil", got, err)
	}
	got, err = database.RandomQuizPosition("", "")
	if err != nil || got == nil {
		t.Fatalf("all packs %+v err %v", got, err)
	}
	if _, err := database.RandomQuizPosition("", "theme"); err == nil || !strings.Contains(err.Error(), "invalid quiz family") {
		t.Fatalf("bad family err %v", err)
	}
}

func TestDeleteNonWhiteQuizPositions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pip.db")
	database := openQuizDB(t, path)
	defer database.Close()

	white := quizXGID(bg.White, bg.CubeCentre, [2]int{5, 2})
	whiteCube := quizXGID(bg.White, bg.CubeBlack, [2]int{3, 1})
	black := quizXGID(bg.Black, bg.CubeCentre, [2]int{4, 2})
	if !strings.Contains(whiteCube, ":-1:") || !strings.Contains(black, ":-1:") {
		t.Fatal("fixtures must contain :-1:")
	}
	for _, row := range []struct {
		xgid string
		dice [2]int
	}{
		{white, [2]int{5, 2}},
		{whiteCube, [2]int{3, 1}},
		{black, [2]int{4, 2}},
	} {
		if err := database.AddCuratedQuizPosition(row.xgid, row.dice, "core"); err != nil {
			t.Fatal(err)
		}
	}
	if err := database.DeleteNonWhiteQuizPositions(); err != nil {
		t.Fatal(err)
	}
	got := quizTurns(t, path)
	if _, ok := got[black]; ok {
		t.Fatal("black-to-move row was kept")
	}
	if got[white] != 1 || got[whiteCube] != 1 {
		t.Fatalf("turns %+v, want both white rows kept", got)
	}
	if n := quizCount(t, path); n != 2 {
		t.Fatalf("rows %d, want 2", n)
	}
}

func TestQuizTurnColumnMigration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pip.db")
	whiteCube := quizXGID(bg.White, bg.CubeBlack, [2]int{3, 1})
	black := quizXGID(bg.Black, bg.CubeCentre, [2]int{4, 2})
	if !strings.Contains(whiteCube, ":-1:") || !strings.Contains(black, ":-1:") {
		t.Fatal("fixtures must contain :-1:")
	}
	seedLegacyQuizPositions(t, path, whiteCube, black)

	database := openQuizDB(t, path)
	turns := quizTurns(t, path)
	if turns[whiteCube] != 1 || turns[black] != -1 {
		t.Fatalf("backfill %+v, want white 1 and black -1", turns)
	}
	got, err := database.RandomQuizPosition("", "")
	if err != nil || got == nil || got.XGID != whiteCube {
		t.Fatalf("random %+v err %v, want the white cube-owner -1 row", got, err)
	}
	if err := database.Close(); err != nil {
		t.Fatal(err)
	}

	database = openQuizDB(t, path)
	defer database.Close()
	if again := quizTurns(t, path); again[whiteCube] != 1 || again[black] != -1 {
		t.Fatalf("second open %+v", again)
	}
	if err := database.DeleteNonWhiteQuizPositions(); err != nil {
		t.Fatal(err)
	}
	left := quizTurns(t, path)
	if _, ok := left[black]; ok || left[whiteCube] != 1 {
		t.Fatalf("after delete %+v", left)
	}
}

func TestQuizSourceColumnMigration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pip.db")
	xgid := quizXGID(bg.White, bg.CubeCentre, [2]int{3, 1})
	seedLegacyQuizPositions(t, path, xgid)
	database := openQuizDB(t, path)
	defer database.Close()
	if got := quizSource(t, path, xgid); got != db.QuizSourceSeed {
		t.Fatalf("source %q, want %s after migrate", got, db.QuizSourceSeed)
	}
	if got := quizFamily(t, path, xgid); got != "" {
		t.Fatalf("family %q, want empty", got)
	}
}

func quizXGID(turn bg.Color, owner bg.CubeOwner, dice [2]int) string {
	b := bg.NewStartingBoard()
	b.Turn = turn
	if owner != bg.CubeCentre {
		b.CubeValue = 2
		b.CubeOwner = owner
	}
	b.SetDice(int8(dice[0]), int8(dice[1]))
	return bg.EncodeXGID(&b)
}

func seedLegacyQuizPositions(t *testing.T, path string, xgids ...string) {
	t.Helper()
	sqlDB := openRawQuiz(t, path)
	defer sqlDB.Close()
	_, err := sqlDB.Exec(`
CREATE TABLE quiz_position (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  xgid TEXT NOT NULL,
  die_one INTEGER NOT NULL,
  die_two INTEGER NOT NULL,
  tier TEXT NOT NULL DEFAULT 'core',
  active INTEGER NOT NULL DEFAULT 1,
  created_at INTEGER NOT NULL DEFAULT (unixepoch()),
  UNIQUE (xgid, die_one, die_two)
)`)
	if err != nil {
		t.Fatal(err)
	}
	for _, xgid := range xgids {
		if _, err := sqlDB.Exec(`INSERT INTO quiz_position (xgid, die_one, die_two, tier) VALUES (?, 3, 1, 'core')`, xgid); err != nil {
			t.Fatal(err)
		}
	}
}

func setQuizActive(t *testing.T, path, xgid string, active int) {
	t.Helper()
	sqlDB := openRawQuiz(t, path)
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

func quizCount(t *testing.T, path string) int {
	t.Helper()
	sqlDB := openRawQuiz(t, path)
	defer sqlDB.Close()
	var n int
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM quiz_position`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func quizSource(t *testing.T, path, xgid string) string {
	t.Helper()
	sqlDB := openRawQuiz(t, path)
	defer sqlDB.Close()
	var source string
	if err := sqlDB.QueryRow(`SELECT source FROM quiz_position WHERE xgid=?`, xgid).Scan(&source); err != nil {
		t.Fatal(err)
	}
	return source
}

func quizFamily(t *testing.T, path, xgid string) string {
	t.Helper()
	sqlDB := openRawQuiz(t, path)
	defer sqlDB.Close()
	var family string
	if err := sqlDB.QueryRow(`SELECT family FROM quiz_position WHERE xgid=?`, xgid).Scan(&family); err != nil {
		t.Fatal(err)
	}
	return family
}

func quizTier(t *testing.T, path, xgid string) string {
	t.Helper()
	sqlDB := openRawQuiz(t, path)
	defer sqlDB.Close()
	var tier string
	if err := sqlDB.QueryRow(`SELECT tier FROM quiz_position WHERE xgid=?`, xgid).Scan(&tier); err != nil {
		t.Fatal(err)
	}
	return tier
}

func quizTurns(t *testing.T, path string) map[string]int {
	t.Helper()
	sqlDB := openRawQuiz(t, path)
	defer sqlDB.Close()
	rows, err := sqlDB.Query(`SELECT xgid, turn FROM quiz_position`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var xgid string
		var turn int
		if err := rows.Scan(&xgid, &turn); err != nil {
			t.Fatal(err)
		}
		out[xgid] = turn
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

func openRawQuiz(t *testing.T, path string) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	return sqlDB
}

func TestListQuizPositions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pip.db")
	database := openQuizDB(t, path)
	defer database.Close()

	got, err := database.ListQuizPositions(db.QuizPositionFilter{})
	if err != nil || len(got) != 0 {
		t.Fatalf("empty %+v err %v", got, err)
	}

	opening := quizXGID(bg.White, bg.CubeCentre, [2]int{3, 1})
	prime := quizXGID(bg.White, bg.CubeCentre, [2]int{6, 5})
	holding := quizXGID(bg.White, bg.CubeBlack, [2]int{4, 2})
	inactive := quizXGID(bg.White, bg.CubeCentre, [2]int{5, 3})
	rows := []struct {
		xgid, tier, family, source string
		dice                       [2]int
	}{
		{opening, "core", db.QuizFamilyOpening, "book", [2]int{3, 1}},
		{prime, "advanced", db.QuizFamilyPrime, "gnu", [2]int{6, 5}},
		{holding, "core", db.QuizFamilyHolding, db.QuizSourceSeed, [2]int{4, 2}},
		{inactive, "advanced", db.QuizFamilyOpening, "gnu", [2]int{5, 3}},
	}
	for _, row := range rows {
		if _, err := database.ImportQuizPosition(row.xgid, row.dice, row.tier, row.family, row.source); err != nil {
			t.Fatal(err)
		}
	}
	setQuizActive(t, path, inactive, 0)

	active, err := database.ListQuizPositions(db.QuizPositionFilter{})
	if err != nil {
		t.Fatal(err)
	}
	if len(active) != 3 {
		t.Fatalf("active %d, want 3", len(active))
	}
	if active[0].XGID != opening || active[1].XGID != prime || active[2].XGID != holding {
		t.Fatalf("order %+v", active)
	}
	if active[0].Source != "book" || active[1].Family != db.QuizFamilyPrime || !active[0].Active {
		t.Fatalf("fields %+v", active)
	}

	all, err := database.ListQuizPositions(db.QuizPositionFilter{IncludeInactive: true})
	if err != nil || len(all) != 4 || all[3].XGID != inactive || all[3].Active {
		t.Fatalf("include-inactive %+v err %v", all, err)
	}

	openingOnly, err := database.ListQuizPositions(db.QuizPositionFilter{Family: db.QuizFamilyOpening})
	if err != nil || len(openingOnly) != 1 || openingOnly[0].XGID != opening {
		t.Fatalf("family %+v err %v", openingOnly, err)
	}
	openingAll, err := database.ListQuizPositions(db.QuizPositionFilter{Family: db.QuizFamilyOpening, IncludeInactive: true})
	if err != nil || len(openingAll) != 2 {
		t.Fatalf("family+inactive %+v err %v", openingAll, err)
	}

	bySource, err := database.ListQuizPositions(db.QuizPositionFilter{Source: "gnu"})
	if err != nil || len(bySource) != 1 || bySource[0].XGID != prime {
		t.Fatalf("source %+v err %v", bySource, err)
	}
	byTier, err := database.ListQuizPositions(db.QuizPositionFilter{Tier: "advanced"})
	if err != nil || len(byTier) != 1 || byTier[0].XGID != prime {
		t.Fatalf("tier %+v err %v", byTier, err)
	}

	_, err = database.ListQuizPositions(db.QuizPositionFilter{Family: "theme"})
	if err == nil || !strings.Contains(err.Error(), "invalid quiz family") {
		t.Fatalf("err %v, want invalid quiz family", err)
	}
	_, err = database.ListQuizPositions(db.QuizPositionFilter{Tier: "expert"})
	if err == nil || !strings.Contains(err.Error(), "invalid quiz tier") {
		t.Fatalf("err %v, want invalid quiz tier", err)
	}
}

func TestImportQuizPositions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pip.db")
	database := openQuizDB(t, path)
	defer database.Close()

	opening := quizXGID(bg.White, bg.CubeCentre, [2]int{3, 1})
	prime := quizXGID(bg.White, bg.CubeCentre, [2]int{6, 5})
	inserted, skipped, err := database.ImportQuizPositions([]db.QuizImportRow{
		{XGID: opening, Dice: [2]int{3, 1}, Tier: "core", Family: db.QuizFamilyOpening, Source: "gnu"},
		{XGID: prime, Dice: [2]int{6, 5}, Tier: "advanced", Family: db.QuizFamilyPrime, Source: "book"},
	})
	if err != nil || inserted != 2 || skipped != 0 {
		t.Fatalf("insert inserted=%d skipped=%d err %v", inserted, skipped, err)
	}
	n, err := database.CountQuizPositions()
	if err != nil || n != 2 {
		t.Fatalf("count %d err %v, want 2", n, err)
	}
	exists, err := database.QuizPositionExists(opening, [2]int{3, 1})
	if err != nil || !exists {
		t.Fatalf("exists opening %v err %v", exists, err)
	}

	again, skipped, err := database.ImportQuizPositions([]db.QuizImportRow{
		{XGID: opening, Dice: [2]int{3, 1}, Tier: "core", Family: db.QuizFamilyHolding, Source: "xg"},
	})
	if err != nil || again != 0 || skipped != 1 {
		t.Fatalf("duplicate inserted=%d skipped=%d err %v", again, skipped, err)
	}
	if got := quizFamily(t, path, opening); got != db.QuizFamilyHolding {
		t.Fatalf("family %q, want holding after tag-in-place", got)
	}

	before, err := database.CountQuizPositions()
	if err != nil {
		t.Fatal(err)
	}
	extra := quizXGID(bg.White, bg.CubeBlack, [2]int{4, 2})
	_, _, err = database.ImportQuizPositions([]db.QuizImportRow{
		{XGID: extra, Dice: [2]int{4, 2}, Tier: "core", Family: db.QuizFamilyRace, Source: "gnu"},
		{XGID: extra, Dice: [2]int{5, 3}, Tier: "expert", Family: "", Source: "gnu"},
	})
	if err == nil || !strings.Contains(err.Error(), "invalid quiz tier") {
		t.Fatalf("err %v, want invalid quiz tier", err)
	}
	after, err := database.CountQuizPositions()
	if err != nil || after != before {
		t.Fatalf("rows %d before %d, want rollback", after, before)
	}
	exists, err = database.QuizPositionExists(extra, [2]int{4, 2})
	if err != nil || exists {
		t.Fatalf("rolled-back row still present exists=%v err %v", exists, err)
	}
}

func TestRecordQuizAnswerSkipsRepeat(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pip.db")
	database := openQuizDB(t, path)
	defer database.Close()

	xgid := quizXGID(bg.White, bg.CubeCentre, [2]int{3, 1})
	applyCalls := 0
	apply := func(before float64) (float64, float64, error) {
		applyCalls++
		return before + 1, 1, nil
	}
	ans := db.QuizAnswer{
		PlayerID: rating.HumanID,
		XGID:     xgid,
		Dice:     "3,1",
		Move:     "8/5 6/5",
		Loss:     0,
		Choices:  2,
	}

	before, after, change, rated, err := database.RecordQuizAnswer(ans, apply)
	if err != nil || !rated || change != 1 || after != before+1 || applyCalls != 1 {
		t.Fatalf("first before=%v after=%v change=%v rated=%v apply=%d err %v", before, after, change, rated, applyCalls, err)
	}
	if n, err := database.CountQuizAttempts(rating.HumanID); err != nil || n != 1 {
		t.Fatalf("attempts %d err %v, want 1", n, err)
	}

	ans.Move = "13/10 24/23"
	before2, after2, change2, rated2, err := database.RecordQuizAnswer(ans, apply)
	if err != nil || rated2 || change2 != 0 || after2 != after || before2 != after || applyCalls != 1 {
		t.Fatalf("repeat before=%v after=%v change=%v rated=%v apply=%d err %v", before2, after2, change2, rated2, applyCalls, err)
	}
	if n, err := database.CountQuizAttempts(rating.HumanID); err != nil || n != 1 {
		t.Fatalf("repeat attempts %d err %v, want 1", n, err)
	}
	stored, err := database.QuizRating(rating.HumanID)
	if err != nil || stored != after {
		t.Fatalf("stored %v err %v, want %v", stored, err, after)
	}

	other := quizXGID(bg.White, bg.CubeBlack, [2]int{4, 2})
	ans.XGID = other
	ans.Dice = "4,2"
	ans.Move = "8/4 6/4"
	_, after3, change3, rated3, err := database.RecordQuizAnswer(ans, apply)
	if err != nil || !rated3 || change3 != 1 || after3 != after+1 || applyCalls != 2 {
		t.Fatalf("other after=%v change=%v rated=%v apply=%d err %v", after3, change3, rated3, applyCalls, err)
	}
	if n, err := database.CountQuizAttempts(rating.HumanID); err != nil || n != 2 {
		t.Fatalf("other attempts %d err %v, want 2", n, err)
	}
}
