// backup dumps Pip's PostgreSQL database to a timestamped SQL file, or restores one.
//
//	backup [-url DATABASE_URL] [-out dir] [-keep 10]
//	backup -restore file [-url DATABASE_URL]
//
// Default URL is DATABASE_URL. Default backup dir is ~/.pip/backups/.
// Files are named pip-YYYYMMDD-HHMMSS.sql.
package main

import (
	"database/sql"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Elliot727/pip-backend/internal/db"
)

var now = time.Now

var backupNameRe = regexp.MustCompile(`^pip-\d{8}-\d{6}\.sql$`)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("backup", flag.ContinueOnError)
	fs.SetOutput(stderr)
	pgURL := fs.String("url", "", "PostgreSQL URL (default DATABASE_URL)")
	outDir := fs.String("out", "", "backup directory (default: ~/.pip/backups)")
	keep := fs.Int("keep", 10, "Pip backup files to keep in -out")
	restorePath := fs.String("restore", "", "backup file to restore into -url")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 0 {
		_, _ = fmt.Fprintf(stderr, "usage: backup [-url DATABASE_URL] [-out dir] [-keep N]\n       backup -restore file [-url DATABASE_URL]\n")
		return 2
	}

	url := *pgURL
	if url == "" {
		url = os.Getenv("DATABASE_URL")
	}
	if url == "" {
		_, _ = fmt.Fprintln(stderr, "DATABASE_URL is required (or pass -url)")
		return 2
	}

	if *restorePath != "" {
		if err := restoreDB(*restorePath, url); err != nil {
			_, _ = fmt.Fprintf(stderr, "restore: %v\n", err)
			return 1
		}
		_, _ = fmt.Fprintf(stdout, "restored %s -> PostgreSQL\n", *restorePath)
		return 0
	}

	dir := *outDir
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "backup: %v\n", err)
			return 1
		}
		dir = filepath.Join(home, ".pip", "backups")
	}
	outPath, err := backupDB(url, dir, *keep)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "backup: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "backed up PostgreSQL -> %s\n", outPath)
	return 0
}

func backupDB(url, outDir string, keep int) (string, error) {
	if keep < 1 {
		return "", fmt.Errorf("-keep must be >= 1")
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return "", err
	}
	name := now().UTC().Format("pip-20060102-150405.sql")
	outPath := filepath.Join(outDir, name)
	if _, err := os.Stat(outPath); err == nil {
		return "", fmt.Errorf("already exists: %s", outPath)
	} else if !os.IsNotExist(err) {
		return "", err
	}
	database, err := db.Open(url)
	if err != nil {
		return "", err
	}
	defer func() { _ = database.Close() }()
	f, err := os.Create(outPath)
	if err != nil {
		return "", err
	}
	if err := writeDump(database, f); err != nil {
		_ = f.Close()
		_ = os.Remove(outPath)
		return "", err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(outPath)
		return "", err
	}
	if err := rotateKeep(outDir, keep); err != nil {
		return "", err
	}
	return outPath, nil
}

func writeDump(database *db.DB, w io.Writer) error {
	if _, err := io.WriteString(w, "-- pip-backup-v1\n"); err != nil {
		return err
	}
	quoted := make([]string, len(db.DataTables))
	for i, t := range db.DataTables {
		quoted[i] = db.QuoteTable(t)
	}
	if _, err := fmt.Fprintf(w, "TRUNCATE %s RESTART IDENTITY CASCADE;\n", strings.Join(quoted, ", ")); err != nil {
		return err
	}
	for _, t := range db.DataTables {
		if err := dumpTable(database, t, w); err != nil {
			return err
		}
	}
	for _, t := range db.SerialTables {
		var max sql.NullInt64
		if err := database.QueryRow(`SELECT MAX(id) FROM ` + db.QuoteTable(t)).Scan(&max); err != nil {
			return err
		}
		if max.Valid {
			if _, err := fmt.Fprintf(w, "SELECT setval(pg_get_serial_sequence('%s','id'), %d, true);\n", t, max.Int64); err != nil {
				return err
			}
		}
	}
	return nil
}

func dumpTable(database *db.DB, table string, w io.Writer) error {
	cols, err := columnNames(database, table)
	if err != nil {
		return err
	}
	rows, err := database.SQL().Query(`SELECT ` + strings.Join(cols, ", ") + ` FROM ` + db.QuoteTable(table))
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return err
		}
		lits := make([]string, len(vals))
		for i, v := range vals {
			lits[i] = sqlLiteral(v)
		}
		if _, err := fmt.Fprintf(w, "INSERT INTO %s (%s) VALUES (%s);\n", db.QuoteTable(table), strings.Join(cols, ", "), strings.Join(lits, ", ")); err != nil {
			return err
		}
	}
	return rows.Err()
}

func columnNames(database *db.DB, table string) ([]string, error) {
	rows, err := database.SQL().Query(`SELECT column_name FROM information_schema.columns WHERE table_schema='public' AND table_name=$1 ORDER BY ordinal_position`, table)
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

func sqlLiteral(v any) string {
	if v == nil {
		return "NULL"
	}
	switch x := v.(type) {
	case []byte:
		return `decode('` + hex.EncodeToString(x) + `','hex')`
	case string:
		return "'" + strings.ReplaceAll(x, "'", "''") + "'"
	case int64:
		return strconv.FormatInt(x, 10)
	case int32:
		return strconv.FormatInt(int64(x), 10)
	case float64:
		return strconv.FormatFloat(x, 'g', -1, 64)
	case bool:
		if x {
			return "TRUE"
		}
		return "FALSE"
	default:
		return "'" + strings.ReplaceAll(fmt.Sprint(x), "'", "''") + "'"
	}
}

func restoreDB(path, url string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if !strings.HasPrefix(string(raw), "-- pip-backup-v1") {
		return fmt.Errorf("not a Pip PostgreSQL backup")
	}
	database, err := db.Open(url)
	if err != nil {
		return err
	}
	defer func() { _ = database.Close() }()
	tx, err := database.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	for _, stmt := range splitSQL(string(raw)) {
		if _, err := tx.Exec(stmt); err != nil {
			return fmt.Errorf("%s: %w", stmt, err)
		}
	}
	return tx.Commit()
}

func splitSQL(raw string) []string {
	var out []string
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "--") {
			continue
		}
		line = strings.TrimSuffix(line, ";")
		if line != "" {
			out = append(out, line)
		}
	}
	return out
}

func rotateKeep(dir string, keep int) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if backupNameRe.MatchString(e.Name()) {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	if len(names) <= keep {
		return nil
	}
	for _, name := range names[:len(names)-keep] {
		if err := os.Remove(filepath.Join(dir, name)); err != nil {
			return err
		}
	}
	return nil
}
