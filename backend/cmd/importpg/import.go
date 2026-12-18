package main

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/gamelog"
	_ "modernc.org/sqlite"
)

type importConfig struct {
	SQLitePath string
	Postgres   string
	DryRun     bool
	Force      bool
	BackupDir  string
}

type tableCount struct {
	Name     string `json:"name"`
	SQLite   int64  `json:"sqlite"`
	Postgres int64  `json:"postgres"`
}

type Report struct {
	BackupPath string           `json:"backup_path"`
	SourceHash string           `json:"source_hash"`
	DryRun     bool             `json:"dry_run"`
	Copied     []tableCount     `json:"copied"`
	Sequences  map[string]int64 `json:"sequences"`
	Verified   []string         `json:"verified"`
	Failed     []string         `json:"failed"`
	Pass       bool             `json:"pass"`
}

func importSQLite(cfg importConfig, stdout io.Writer) (*Report, error) {
	rep := &Report{DryRun: cfg.DryRun, Sequences: map[string]int64{}}
	if _, err := os.Stat(cfg.SQLitePath); err != nil {
		return nil, fmt.Errorf("sqlite %s: %w", cfg.SQLitePath, err)
	}
	beforeHash, err := fileSHA256(cfg.SQLitePath)
	if err != nil {
		return nil, err
	}
	rep.SourceHash = beforeHash

	backup, err := safetyBackup(cfg.SQLitePath, cfg.BackupDir)
	if err != nil {
		return nil, err
	}
	rep.BackupPath = backup
	_, _ = fmt.Fprintf(stdout, "backup: %s\n", backup)

	src, err := openSQLiteRO(cfg.SQLitePath)
	if err != nil {
		return nil, err
	}
	defer func() { _ = src.Close() }()

	srcCounts, err := countSQLite(src)
	if err != nil {
		return nil, fmt.Errorf("count sqlite: %w", err)
	}
	for _, t := range db.DataTables {
		_, _ = fmt.Fprintf(stdout, "sqlite %s: %d\n", t, srcCounts[t])
	}

	if cfg.DryRun {
		rep.Copied = countsToSlice(srcCounts, nil)
		rep.Pass = true
		_, _ = fmt.Fprintln(stdout, "dry-run: no PostgreSQL writes")
		if err := assertUnchanged(cfg.SQLitePath, beforeHash); err != nil {
			return nil, err
		}
		return rep, nil
	}

	dst, err := db.Open(cfg.Postgres)
	if err != nil {
		return nil, err
	}
	defer func() { _ = dst.Close() }()

	if conflicts := detectConflicts(src, dst); len(conflicts) > 0 && !cfg.Force {
		return nil, fmt.Errorf("target already holds conflicting data in %s; pass -force to overwrite", strings.Join(conflicts, ", "))
	}

	if err := copyAll(src, dst, cfg.Force, stdout); err != nil {
		return nil, err
	}
	if err := resetSequences(dst, stdout, rep); err != nil {
		return nil, err
	}

	dstCounts, err := countPostgres(dst)
	if err != nil {
		return nil, fmt.Errorf("count postgres: %w", err)
	}
	rep.Copied = countsToSlice(srcCounts, dstCounts)
	verify(src, dst, srcCounts, dstCounts, stdout, rep)
	if err := assertUnchanged(cfg.SQLitePath, beforeHash); err != nil {
		rep.Failed = append(rep.Failed, "source-unchanged: "+err.Error())
		rep.Pass = false
	}
	if len(rep.Failed) == 0 {
		rep.Pass = true
		_, _ = fmt.Fprintln(stdout, "PASS")
	} else {
		_, _ = fmt.Fprintln(stdout, "FAIL")
		for _, f := range rep.Failed {
			_, _ = fmt.Fprintf(stdout, "  - %s\n", f)
		}
	}
	return rep, nil
}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

func assertUnchanged(path, want string) error {
	got, err := fileSHA256(path)
	if err != nil {
		return err
	}
	if got != want {
		return fmt.Errorf("sqlite file changed during import")
	}
	return nil
}

func safetyBackup(src, dir string) (string, error) {
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(home, ".pip", "backups")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	stamp := now().UTC().Format("20060102-150405")
	dst := filepath.Join(dir, fmt.Sprintf("pip-%s.db", stamp))
	for n := 2; ; n++ {
		if _, err := os.Stat(dst); os.IsNotExist(err) {
			break
		} else if err != nil {
			return "", err
		}
		dst = filepath.Join(dir, fmt.Sprintf("pip-%s-%d.db", stamp, n))
	}

	ro, err := sql.Open("sqlite", src+"?mode=ro&_pragma=busy_timeout(5000)")
	if err != nil {
		return "", err
	}
	defer func() { _ = ro.Close() }()
	if _, err := ro.Exec(`VACUUM INTO ?`, dst); err != nil {
		return "", fmt.Errorf("safety backup: %w", err)
	}
	return dst, nil
}

func openSQLiteRO(path string) (*sql.DB, error) {
	src, err := sql.Open("sqlite", path+"?mode=ro&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	if _, err := src.Exec(`PRAGMA query_only=ON`); err != nil {
		_ = src.Close()
		return nil, err
	}
	return src, nil
}

func sqliteTableExists(src *sql.DB, name string) bool {
	var n int
	if err := src.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?`, name).Scan(&n); err != nil {
		return false
	}
	return n > 0
}

func countSQLite(src *sql.DB) (map[string]int64, error) {
	out := map[string]int64{}
	for _, t := range db.DataTables {
		if !sqliteTableExists(src, t) {
			out[t] = 0
			continue
		}
		var n int64
		if err := src.QueryRow(`SELECT COUNT(*) FROM ` + t).Scan(&n); err != nil {
			return nil, fmt.Errorf("%s: %w", t, err)
		}
		out[t] = n
	}
	return out, nil
}

func countPostgres(dst *db.DB) (map[string]int64, error) {
	out := map[string]int64{}
	for _, t := range db.DataTables {
		var n int64
		if err := dst.QueryRow(`SELECT COUNT(*) FROM ` + db.QuoteTable(t)).Scan(&n); err != nil {
			return nil, fmt.Errorf("%s: %w", t, err)
		}
		out[t] = n
	}
	return out, nil
}

func countsToSlice(src map[string]int64, dst map[string]int64) []tableCount {
	var out []tableCount
	for _, t := range db.DataTables {
		row := tableCount{Name: t, SQLite: src[t]}
		if dst != nil {
			row.Postgres = dst[t]
		}
		out = append(out, row)
	}
	return out
}

func detectConflicts(src *sql.DB, dst *db.DB) []string {
	var out []string
	for _, t := range db.DataTables {
		if !sqliteTableExists(src, t) {
			continue
		}
		n, err := countDiffering(src, dst, t)
		if err != nil || n == 0 {
			continue
		}
		out = append(out, fmt.Sprintf("%s (%d)", t, n))
	}
	return out
}

func countDiffering(src *sql.DB, dst *db.DB, table string) (int, error) {
	cols, err := sqliteColumns(src, table)
	if err != nil {
		return 0, err
	}
	pk := primaryKey(table)
	if len(pk) == 0 {
		return 0, nil
	}
	q := `SELECT ` + strings.Join(cols, ", ") + ` FROM ` + table
	rows, err := src.Query(q)
	if err != nil {
		return 0, err
	}
	defer func() { _ = rows.Close() }()
	pkIdx := map[string]int{}
	for i, c := range cols {
		pkIdx[c] = i
	}
	n := 0
	for rows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return n, err
		}
		where := make([]string, 0, len(pk))
		args := make([]any, 0, len(pk))
		for _, c := range pk {
			where = append(where, c+"=?")
			args = append(args, vals[pkIdx[c]])
		}
		dstCols := make([]any, len(cols))
		dstPtrs := make([]any, len(cols))
		for i := range dstCols {
			dstPtrs[i] = &dstCols[i]
		}
		err := dst.QueryRow(`SELECT `+strings.Join(cols, ", ")+` FROM `+db.QuoteTable(table)+` WHERE `+strings.Join(where, " AND "), args...).Scan(dstPtrs...)
		if err == sql.ErrNoRows {
			continue
		}
		if err != nil {
			// Destination may lack a column from an older sqlite file.
			continue
		}
		if table == "rating" && intFrom(dstCols[indexOf(cols, "games")]) == 0 {
			continue
		}
		if !rowsEqual(vals, dstCols) {
			n++
		}
	}
	return n, rows.Err()
}

func copyAll(src *sql.DB, dst *db.DB, force bool, stdout io.Writer) error {
	tx, err := dst.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	for _, t := range db.DataTables {
		if !sqliteTableExists(src, t) {
			_, _ = fmt.Fprintf(stdout, "skip %s (absent in sqlite)\n", t)
			continue
		}
		n, err := copyTable(src, tx, t, force)
		if err != nil {
			return fmt.Errorf("copy %s: %w", t, err)
		}
		_, _ = fmt.Fprintf(stdout, "copied %s: %d rows\n", t, n)
	}
	return tx.Commit()
}

func copyTable(src *sql.DB, tx *db.Tx, table string, force bool) (int64, error) {
	cols, err := sqliteColumns(src, table)
	if err != nil {
		return 0, err
	}
	pgCols, err := postgresColumns(tx, table)
	if err != nil {
		return 0, err
	}
	common := intersect(cols, pgCols)
	if len(common) == 0 {
		return 0, fmt.Errorf("no overlapping columns")
	}

	q := `SELECT ` + strings.Join(common, ", ") + ` FROM ` + table
	rows, err := src.Query(q)
	if err != nil {
		return 0, err
	}
	defer func() { _ = rows.Close() }()

	placeholders := make([]string, len(common))
	for i := range common {
		placeholders[i] = "?"
	}
	conflict := conflictClause(table, common, force)
	insertSQL := `INSERT INTO ` + db.QuoteTable(table) + ` (` + strings.Join(common, ", ") + `) VALUES (` + strings.Join(placeholders, ", ") + `)` + conflict

	var n int64
	for rows.Next() {
		vals := make([]any, len(common))
		ptrs := make([]any, len(common))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return n, err
		}
		if _, err := tx.Exec(insertSQL, vals...); err != nil {
			return n, err
		}
		n++
	}
	return n, rows.Err()
}

func sqliteColumns(src *sql.DB, table string) ([]string, error) {
	rows, err := src.Query(`PRAGMA table_info(` + table + `)`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			return nil, err
		}
		out = append(out, name)
	}
	return out, rows.Err()
}

func postgresColumns(tx *db.Tx, table string) ([]string, error) {
	rows, err := tx.Query(`SELECT column_name FROM information_schema.columns WHERE table_schema='public' AND table_name=? ORDER BY ordinal_position`, table)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		out = append(out, name)
	}
	return out, rows.Err()
}

func intersect(a, b []string) []string {
	have := map[string]bool{}
	for _, x := range b {
		have[x] = true
	}
	var out []string
	for _, x := range a {
		if have[x] {
			out = append(out, x)
		}
	}
	return out
}

func conflictClause(table string, cols []string, force bool) string {
	pk := primaryKey(table)
	if len(pk) == 0 {
		return ` ON CONFLICT DO NOTHING`
	}
	target := ` ON CONFLICT (` + strings.Join(pk, ", ") + `)`
	if !force && table != "rating" {
		return target + ` DO NOTHING`
	}
	var sets []string
	pkSet := map[string]bool{}
	for _, c := range pk {
		pkSet[c] = true
	}
	for _, c := range cols {
		if pkSet[c] {
			continue
		}
		sets = append(sets, c+` = EXCLUDED.`+c)
	}
	if len(sets) == 0 {
		return target + ` DO NOTHING`
	}
	clause := target + ` DO UPDATE SET ` + strings.Join(sets, ", ")
	if !force && table == "rating" {
		clause += ` WHERE rating.games = 0`
	}
	return clause
}

func primaryKey(table string) []string {
	switch table {
	case "match":
		return []string{"id"}
	case "game":
		return []string{"id"}
	case "rating":
		return []string{"id"}
	case "pair_stats":
		return []string{"player_a", "player_b"}
	case "rating_match", "rating_history", "quiz_attempt", "quiz_position", "quiz_cube_position", "quiz_history":
		return []string{"id"}
	default:
		return nil
	}
}

func resetSequences(dst *db.DB, stdout io.Writer, rep *Report) error {
	for _, t := range db.SerialTables {
		var max sql.NullInt64
		if err := dst.QueryRow(`SELECT MAX(id) FROM ` + db.QuoteTable(t)).Scan(&max); err != nil {
			return err
		}
		var next int64
		var q string
		if max.Valid {
			next = max.Int64
			q = fmt.Sprintf(`SELECT setval(pg_get_serial_sequence('%s','id'), %d, true)`, t, next)
		} else {
			next = 1
			q = fmt.Sprintf(`SELECT setval(pg_get_serial_sequence('%s','id'), 1, false)`, t)
		}
		if _, err := dst.Exec(q); err != nil {
			return fmt.Errorf("setval %s: %w", t, err)
		}
		rep.Sequences[t] = next
		_, _ = fmt.Fprintf(stdout, "sequence %s -> %d\n", t, next)
	}
	return nil
}

func verify(src *sql.DB, dst *db.DB, srcCounts, dstCounts map[string]int64, stdout io.Writer, rep *Report) {
	ok := func(name string) {
		rep.Verified = append(rep.Verified, name)
		_, _ = fmt.Fprintf(stdout, "ok %s\n", name)
	}
	fail := func(name, msg string) {
		rep.Failed = append(rep.Failed, name+": "+msg)
		_, _ = fmt.Fprintf(stdout, "fail %s: %s\n", name, msg)
	}

	for _, t := range db.DataTables {
		if srcCounts[t] != dstCounts[t] {
			if t == "rating" && dstCounts[t] >= srcCounts[t] {
				ok("row-count " + t)
				continue
			}
			fail("row-count "+t, fmt.Sprintf("sqlite=%d postgres=%d", srcCounts[t], dstCounts[t]))
			continue
		}
		ok("row-count " + t)
	}

	if err := checkForeignKeys(dst); err != nil {
		fail("fk", err.Error())
	} else {
		ok("fk")
	}

	if err := decodeGamelogs(dst); err != nil {
		fail("gamelog-decode", err.Error())
	} else {
		ok("gamelog-decode")
	}

	if err := integritySpotCheck(src, dst); err != nil {
		fail("integrity", err.Error())
	} else {
		ok("integrity")
	}
}

func checkForeignKeys(dst *db.DB) error {
	checks := []struct {
		name string
		q    string
	}{
		{"game.match_id", `SELECT COUNT(*) FROM game g WHERE g.match_id IS NOT NULL AND g.match_id <> '' AND NOT EXISTS (SELECT 1 FROM "match" m WHERE m.id = g.match_id)`},
		{"quiz_history.game_id", `SELECT COUNT(*) FROM quiz_history h WHERE NOT EXISTS (SELECT 1 FROM game g WHERE g.id = h.game_id)`},
	}
	for _, c := range checks {
		var n int64
		if err := dst.QueryRow(c.q).Scan(&n); err != nil {
			return fmt.Errorf("%s: %w", c.name, err)
		}
		if n != 0 {
			return fmt.Errorf("%s: %d dangling rows", c.name, n)
		}
	}
	return nil
}

func decodeGamelogs(dst *db.DB) error {
	rows, err := dst.SQL().Query(`SELECT id, moves FROM game WHERE moves IS NOT NULL`)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var id string
		var blob []byte
		if err := rows.Scan(&id, &blob); err != nil {
			return err
		}
		if len(blob) == 0 {
			continue
		}
		if _, err := gamelog.Decode(blob); err != nil {
			return fmt.Errorf("game %s: %w", id, err)
		}
	}
	return rows.Err()
}

func integritySpotCheck(src *sql.DB, dst *db.DB) error {
	if !sqliteTableExists(src, "game") {
		return nil
	}
	srcRows, err := src.Query(`SELECT id, moves FROM game ORDER BY id`)
	if err != nil {
		return err
	}
	defer func() { _ = srcRows.Close() }()
	want := map[string][]byte{}
	for srcRows.Next() {
		var id string
		var blob []byte
		if err := srcRows.Scan(&id, &blob); err != nil {
			return err
		}
		want[id] = blob
	}
	if err := srcRows.Err(); err != nil {
		return err
	}
	dstRows, err := dst.SQL().Query(`SELECT id, moves FROM game ORDER BY id`)
	if err != nil {
		return err
	}
	defer func() { _ = dstRows.Close() }()
	got := map[string][]byte{}
	for dstRows.Next() {
		var id string
		var blob []byte
		if err := dstRows.Scan(&id, &blob); err != nil {
			return err
		}
		got[id] = blob
	}
	if err := dstRows.Err(); err != nil {
		return err
	}
	if len(want) != len(got) {
		return fmt.Errorf("game count sqlite=%d postgres=%d", len(want), len(got))
	}
	for id, blob := range want {
		if !bytes.Equal(got[id], blob) {
			return fmt.Errorf("game %s moves differ", id)
		}
		if len(blob) == 0 {
			continue
		}
		srcLog, err := gamelog.Decode(blob)
		if err != nil {
			return fmt.Errorf("sqlite game %s: %w", id, err)
		}
		dstLog, err := gamelog.Decode(got[id])
		if err != nil {
			return fmt.Errorf("postgres game %s: %w", id, err)
		}
		if srcLog.Header != dstLog.Header {
			return fmt.Errorf("game %s header differs", id)
		}
		if len(srcLog.Events) != len(dstLog.Events) {
			return fmt.Errorf("game %s event count sqlite=%d postgres=%d", id, len(srcLog.Events), len(dstLog.Events))
		}
	}
	return nil
}

func indexOf(cols []string, name string) int {
	for i, c := range cols {
		if c == name {
			return i
		}
	}
	return -1
}

func intFrom(v any) int64 {
	switch x := v.(type) {
	case int64:
		return x
	case int32:
		return int64(x)
	case int:
		return int64(x)
	case []byte:
		var n int64
		_, _ = fmt.Sscan(string(x), &n)
		return n
	default:
		return 0
	}
}

func rowsEqual(a, b []any) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !valEqual(a[i], b[i]) {
			return false
		}
	}
	return true
}

func valEqual(a, b any) bool {
	ab, aOK := asBytes(a)
	bb, bOK := asBytes(b)
	if aOK || bOK {
		return aOK && bOK && bytes.Equal(ab, bb)
	}
	return fmt.Sprint(a) == fmt.Sprint(b)
}

func asBytes(v any) ([]byte, bool) {
	switch x := v.(type) {
	case []byte:
		return x, true
	case string:
		return []byte(x), true
	default:
		return nil, false
	}
}
