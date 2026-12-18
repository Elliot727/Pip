package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/gamelog"
)

func TestBackupRestoreRoundTrip(t *testing.T) {
	src := db.OpenTest(t)
	seedGame(t, src)
	outDir := t.TempDir()
	fixed := time.Date(2026, 12, 18, 15, 4, 5, 0, time.UTC)
	orig := now
	now = func() time.Time { return fixed }
	defer func() { now = orig }()

	var stdout, stderr bytes.Buffer
	code := run([]string{"-url", src.URL(), "-out", outDir, "-keep", "10"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("backup exit %d stderr %s", code, stderr.String())
	}
	backupPath := filepath.Join(outDir, "pip-20261218-150405.sql")
	if _, err := os.Stat(backupPath); err != nil {
		t.Fatalf("missing backup %s stdout %s", backupPath, stdout.String())
	}

	dest := db.OpenTest(t)
	stdout.Reset()
	stderr.Reset()
	code = run([]string{"-restore", backupPath, "-url", dest.URL()}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("restore exit %d stderr %s", code, stderr.String())
	}
	g, err := dest.GetGame("g-backup")
	if err != nil {
		t.Fatal(err)
	}
	if g.Log.Header.Version != gamelog.VersionV6 {
		t.Fatalf("version %d", g.Log.Header.Version)
	}
	srcG, err := src.GetGame("g-backup")
	if err != nil {
		t.Fatal(err)
	}
	if srcG.BotName != g.BotName || srcG.Log.Header != g.Log.Header {
		t.Fatalf("restored game differs: %+v vs %+v", g, srcG)
	}
}

func TestBackupKeepRotation(t *testing.T) {
	src := db.OpenTest(t)
	outDir := t.TempDir()
	base := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	orig := now
	defer func() { now = orig }()
	for i := 0; i < 3; i++ {
		now = func(i int) func() time.Time {
			return func() time.Time { return base.Add(time.Duration(i) * time.Second) }
		}(i)
		var stdout, stderr bytes.Buffer
		if code := run([]string{"-url", src.URL(), "-out", outDir, "-keep", "2"}, &stdout, &stderr); code != 0 {
			t.Fatalf("backup %d: %s", i, stderr.String())
		}
	}
	entries, err := os.ReadDir(outDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 {
		t.Fatalf("kept %d files, want 2", len(entries))
	}
}

func TestRestoreRejectsGarbage(t *testing.T) {
	dest := db.OpenTest(t)
	bad := filepath.Join(t.TempDir(), "nope.sql")
	if err := os.WriteFile(bad, []byte("this is not a Pip backup"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := run([]string{"-restore", bad, "-url", dest.URL()}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("code %d", code)
	}
	if !strings.Contains(stderr.String(), "not a Pip PostgreSQL backup") {
		t.Fatalf("stderr %s", stderr.String())
	}
}

func TestBackupRequiresURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	var stdout, stderr bytes.Buffer
	if code := run(nil, &stdout, &stderr); code != 2 {
		t.Fatalf("code %d stderr %s", code, stderr.String())
	}
}

func seedGame(t *testing.T, database *db.DB) {
	t.Helper()
	blob, err := gamelog.Encode(gamelog.Header{
		Version:   gamelog.VersionV6,
		First:     gamelog.SideWhite,
		BotLevel:  uint8(bg.DiffBasic0),
		OpenW:     3,
		OpenB:     1,
		HumanSide: gamelog.SideWhite,
	}, []gamelog.Event{{Kind: gamelog.KindEnd, Winner: gamelog.SideWhite}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := database.Exec(`INSERT INTO game (id, created_at, ended_at, status, bot_name, bot_level, first_side, winner, open_w, open_b, ply_count, equity, format, moves, result, source)
VALUES ('g-backup', 1, 2, 'finished', '2. 0-Ply Basic', 2, 1, 1, 3, 1, 0, 0, 1, ?, '', '')`, blob); err != nil {
		t.Fatal(err)
	}
}
