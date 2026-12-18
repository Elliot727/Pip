// importpg copies a Pip SQLite database into PostgreSQL.
//
//	importpg [-db path] [-url DATABASE_URL] [-dry-run] [-force] [-backup-dir dir]
//
// The SQLite file is opened read-only and never modified. A timestamped
// VACUUM INTO copy is made before anything is read. PIP_DB still locates
// the source file (default ~/.pip/pip.db).
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

var now = time.Now

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("importpg", flag.ContinueOnError)
	fs.SetOutput(stderr)
	dbPath := fs.String("db", "", "SQLite path (default PIP_DB or ~/.pip/pip.db)")
	pgURL := fs.String("url", "", "PostgreSQL URL (default DATABASE_URL)")
	dryRun := fs.Bool("dry-run", false, "report what would be copied without writing PostgreSQL")
	force := fs.Bool("force", false, "overwrite conflicting PostgreSQL rows with SQLite values")
	backupDir := fs.String("backup-dir", "", "directory for the timestamped SQLite copy (default ~/.pip/backups)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 0 {
		_, _ = fmt.Fprintln(stderr, "usage: importpg [-db path] [-url DATABASE_URL] [-dry-run] [-force] [-backup-dir dir]")
		return 2
	}

	src := sqlitePath(*dbPath)
	url := *pgURL
	if url == "" {
		url = os.Getenv("DATABASE_URL")
	}
	if !*dryRun && url == "" {
		_, _ = fmt.Fprintln(stderr, "DATABASE_URL is required (or pass -url)")
		return 2
	}

	cfg := importConfig{
		SQLitePath: src,
		Postgres:   url,
		DryRun:     *dryRun,
		Force:      *force,
		BackupDir:  *backupDir,
	}
	rep, err := importSQLite(cfg, stdout)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "importpg: %v\n", err)
		return 1
	}
	if !rep.Pass {
		return 1
	}
	return 0
}

func sqlitePath(flag string) string {
	if flag != "" {
		return flag
	}
	if v := os.Getenv("PIP_DB"); v != "" {
		return v
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "pip.db"
	}
	return filepath.Join(home, ".pip", "pip.db")
}
