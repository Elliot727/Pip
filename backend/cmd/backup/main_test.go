package main

import (
	"bytes"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/gamelog"
	_ "modernc.org/sqlite"
)

func TestBackupRestoreDumpCompare(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "pip.db")
	seedPipDB(t, src)
	want := logicalDump(t, src)

	outDir := filepath.Join(dir, "backups")
	fixed := time.Date(2026, 12, 9, 8, 1, 2, 0, time.Local)
	origNow := now
	now = func() time.Time { return fixed }
	defer func() { now = origNow }()

	var stdout, stderr bytes.Buffer
	code := run([]string{"-db", src, "-out", outDir, "-keep", "10"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("backup exit %d stderr %s", code, stderr.String())
	}
	backupPath := filepath.Join(outDir, "pip-20261209-080102.db")
	if _, err := os.Stat(backupPath); err != nil {
		t.Fatalf("missing backup %s stdout %s", backupPath, stdout.String())
	}

	dest := filepath.Join(dir, "restored.db")
	stderr.Reset()
	stdout.Reset()
	code = run([]string{"-restore", backupPath, "-db", dest}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("restore exit %d stderr %s", code, stderr.String())
	}
	got := logicalDump(t, dest)
	if got != want {
		t.Fatalf("dump mismatch\nwant:\n%s\ngot:\n%s", want, got)
	}
}

func TestBackupConcurrentWriter(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "pip.db")
	seedPipDB(t, src)

	writer, err := sql.Open("sqlite", src+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)")
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	if _, err := writer.Exec(`CREATE TABLE IF NOT EXISTS backup_probe (n INTEGER)`); err != nil {
		t.Fatal(err)
	}

	stop := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		n := 0
		for {
			select {
			case <-stop:
				return
			default:
			}
			n++
			if _, err := writer.Exec(`INSERT INTO backup_probe (n) VALUES (?)`, n); err != nil {
				t.Errorf("writer: %v", err)
				return
			}
		}
	}()

	var stdout, stderr bytes.Buffer
	code := run([]string{"-db", src, "-out", filepath.Join(dir, "backups"), "-keep", "3"}, &stdout, &stderr)
	close(stop)
	wg.Wait()
	if code != 0 {
		t.Fatalf("backup with writer exit %d stderr %s", code, stderr.String())
	}
}

func TestKeepRotationOnlyPipBackups(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "pip.db")
	seedPipDB(t, src)
	outDir := filepath.Join(dir, "backups")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}
	keepMe := filepath.Join(outDir, "notes.txt")
	other := filepath.Join(outDir, "pip-not-a-backup.db")
	old1 := filepath.Join(outDir, "pip-20200101-000000.db")
	old2 := filepath.Join(outDir, "pip-20200102-000000.db")
	old3 := filepath.Join(outDir, "pip-20200103-000000.db")
	for _, p := range []string{keepMe, other, old1, old2, old3} {
		if err := os.WriteFile(p, []byte("leave"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	fixed := time.Date(2026, 6, 1, 12, 0, 0, 0, time.Local)
	origNow := now
	now = func() time.Time { return fixed }
	defer func() { now = origNow }()

	var stdout, stderr bytes.Buffer
	code := run([]string{"-db", src, "-out", outDir, "-keep", "2"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("backup exit %d stderr %s", code, stderr.String())
	}

	mustExist(t, keepMe, other, old3, filepath.Join(outDir, "pip-20260601-120000.db"))
	mustNotExist(t, old1, old2)
}

func TestRestoreCorruptLeavesTarget(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "pip.db")
	seedPipDB(t, src)
	want := logicalDump(t, src)

	bad := filepath.Join(dir, "corrupt.db")
	if err := os.WriteFile(bad, []byte("this is not a sqlite database"), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	code := run([]string{"-restore", bad, "-db", src}, &stdout, &stderr)
	if code == 0 {
		t.Fatal("restore of corrupt file succeeded")
	}
	if !strings.Contains(stderr.String(), "integrity_check") && !strings.Contains(strings.ToLower(stderr.String()), "not a") && !strings.Contains(strings.ToLower(stderr.String()), "file is not a database") {
		t.Fatalf("expected integrity error, got %q", stderr.String())
	}
	if _, err := os.Stat(src + ".before-restore"); !os.IsNotExist(err) {
		t.Fatalf("corrupt restore wrote before-restore: %v", err)
	}
	got := logicalDump(t, src)
	if got != want {
		t.Fatalf("target changed after refused restore")
	}
}

func TestRestoreRefusesLockedTarget(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "pip.db")
	seedPipDB(t, src)
	outDir := filepath.Join(dir, "backups")
	origNow := now
	now = func() time.Time { return time.Date(2026, 1, 2, 3, 4, 5, 0, time.Local) }
	defer func() { now = origNow }()

	var stdout, stderr bytes.Buffer
	if code := run([]string{"-db", src, "-out", outDir, "-keep", "5"}, &stdout, &stderr); code != 0 {
		t.Fatalf("backup exit %d stderr %s", code, stderr.String())
	}
	backupPath := filepath.Join(outDir, "pip-20260102-030405.db")
	want := logicalDump(t, src)

	lock, err := sql.Open("sqlite", src+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)")
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	if _, err := lock.Exec("BEGIN EXCLUSIVE"); err != nil {
		t.Fatal(err)
	}

	stdout.Reset()
	stderr.Reset()
	code := run([]string{"-restore", backupPath, "-db", src}, &stdout, &stderr)
	_, _ = lock.Exec("ROLLBACK")
	if code == 0 {
		t.Fatal("restore of locked db succeeded")
	}
	if !strings.Contains(stderr.String(), "stop the server first") {
		t.Fatalf("want stop the server first, got %q", stderr.String())
	}
	got := logicalDump(t, src)
	if got != want {
		t.Fatalf("locked restore mutated target")
	}
}

func TestResolveDBPath(t *testing.T) {
	t.Setenv("PIP_DB", "/tmp/from-env.db")
	if got := resolveDBPath(""); got != "/tmp/from-env.db" {
		t.Fatalf("env path %q", got)
	}
	if got := resolveDBPath("/explicit.db"); got != "/explicit.db" {
		t.Fatalf("flag path %q", got)
	}
}

func seedPipDB(t *testing.T, path string) {
	t.Helper()
	database, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()

	h := gamelog.Header{
		Version:  gamelog.VersionV4,
		First:    gamelog.SideWhite,
		BotLevel: 2,
		OpenW:    3,
		OpenB:    1,
	}
	events := []gamelog.Event{{Kind: gamelog.KindEnd, Winner: gamelog.SideBlack}}
	if err := database.UpsertGame("game-backup", time.Unix(1_700_000_000, 0).UTC(), "Basic", h, events, "finished", gamelog.SideBlack, 0.25, "", ""); err != nil {
		t.Fatal(err)
	}

	b := bg.NewStartingBoard()
	b.Turn = bg.White
	b.SetDice(3, 1)
	xgid := bg.EncodeXGID(&b)
	if err := database.AddCuratedQuizPosition(xgid, [2]int{3, 1}, "core"); err != nil {
		t.Fatal(err)
	}
	if err := database.SetRatingAt("human", 1620.5, 210.25, 0.06, 1_700_000_100); err != nil {
		t.Fatal(err)
	}
}

func logicalDump(t *testing.T, path string) string {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", path+"?mode=ro&_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()

	rows, err := sqlDB.Query(`
SELECT name FROM sqlite_master
WHERE type='table' AND (name NOT LIKE 'sqlite_%' OR name='sqlite_sequence')
ORDER BY name`)
	if err != nil {
		t.Fatal(err)
	}
	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			rows.Close()
			t.Fatal(err)
		}
		tables = append(tables, name)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		t.Fatal(err)
	}
	rows.Close()

	var b strings.Builder
	for _, table := range tables {
		cols, err := tableColumns(sqlDB, table)
		if err != nil {
			t.Fatal(err)
		}
		quoted := make([]string, len(cols))
		for i, c := range cols {
			quoted[i] = "quote(" + c + ")"
		}
		q := "SELECT " + strings.Join(quoted, " || char(9) || ") + " FROM " + table + " ORDER BY " + strings.Join(cols, ", ")
		data, err := sqlDB.Query(q)
		if err != nil {
			t.Fatal(err)
		}
		b.WriteString("TABLE ")
		b.WriteString(table)
		b.WriteByte('\n')
		for data.Next() {
			var line string
			if err := data.Scan(&line); err != nil {
				data.Close()
				t.Fatal(err)
			}
			b.WriteString(line)
			b.WriteByte('\n')
		}
		if err := data.Err(); err != nil {
			data.Close()
			t.Fatal(err)
		}
		data.Close()
	}
	return b.String()
}

func tableColumns(sqlDB *sql.DB, table string) ([]string, error) {
	rows, err := sqlDB.Query("PRAGMA table_info(" + table + ")")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var cols []string
	for rows.Next() {
		var cid, notnull, pk int
		var name, typ string
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &typ, &notnull, &dflt, &pk); err != nil {
			return nil, err
		}
		cols = append(cols, name)
	}
	return cols, rows.Err()
}

func mustExist(t *testing.T, paths ...string) {
	t.Helper()
	for _, p := range paths {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("missing %s: %v", p, err)
		}
	}
}

func mustNotExist(t *testing.T, paths ...string) {
	t.Helper()
	for _, p := range paths {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Fatalf("still present %s: %v", p, err)
		}
	}
}
