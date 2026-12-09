// backup copies the Pip SQLite database with VACUUM INTO, or restores a copy.
//
//	backup [-db path] [-out dir] [-keep 10]
//	backup -restore file [-db path]
//
// Default DB path matches db.Open: PIP_DB, else ~/.pip/pip.db.
// Default backup dir is ~/.pip/backups/. Files are named pip-YYYYMMDD-HHMMSS.db.
package main

import (
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

var now = time.Now

var backupNameRe = regexp.MustCompile(`^pip-\d{8}-\d{6}\.db$`)

var errLocked = errors.New("stop the server first")

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("backup", flag.ContinueOnError)
	fs.SetOutput(stderr)
	dbPath := fs.String("db", "", "SQLite database path (default: PIP_DB or ~/.pip/pip.db)")
	outDir := fs.String("out", "", "backup directory (default: ~/.pip/backups)")
	keep := fs.Int("keep", 10, "Pip backup files to keep in -out")
	restorePath := fs.String("restore", "", "backup file to restore into -db")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 0 {
		fmt.Fprintf(stderr, "usage: backup [-db path] [-out dir] [-keep N]\n       backup -restore file [-db path]\n")
		return 2
	}

	target := resolveDBPath(*dbPath)
	if *restorePath != "" {
		if err := restoreDB(*restorePath, target); err != nil {
			if errors.Is(err, errLocked) {
				fmt.Fprintln(stderr, errLocked.Error())
			} else {
				fmt.Fprintf(stderr, "restore: %v\n", err)
			}
			return 1
		}
		fmt.Fprintf(stdout, "restored %s -> %s\n", *restorePath, target)
		return 0
	}

	dir := *outDir
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			fmt.Fprintf(stderr, "backup: %v\n", err)
			return 1
		}
		dir = filepath.Join(home, ".pip", "backups")
	}
	outPath, err := backupDB(target, dir, *keep)
	if err != nil {
		fmt.Fprintf(stderr, "backup: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "backed up %s -> %s\n", target, outPath)
	return 0
}

// resolveDBPath matches backend/internal/db.Open: empty flag uses PIP_DB, else ~/.pip/pip.db.
func resolveDBPath(flag string) string {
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

func backupDB(srcPath, outDir string, keep int) (string, error) {
	if keep < 1 {
		return "", fmt.Errorf("-keep must be >= 1")
	}
	if _, err := os.Stat(srcPath); err != nil {
		return "", fmt.Errorf("open db: %w", err)
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return "", err
	}
	name := now().Format("pip-20060102-150405.db")
	outPath := filepath.Join(outDir, name)
	if _, err := os.Stat(outPath); err == nil {
		return "", fmt.Errorf("already exists: %s", outPath)
	} else if !os.IsNotExist(err) {
		return "", err
	}
	if err := vacuumInto(srcPath, outPath); err != nil {
		_ = os.Remove(outPath)
		return "", err
	}
	if err := integrityCheck(outPath); err != nil {
		_ = os.Remove(outPath)
		return "", err
	}
	if err := rotateKeep(outDir, keep); err != nil {
		return "", err
	}
	return outPath, nil
}

func vacuumInto(src, dest string) error {
	absDest, err := filepath.Abs(dest)
	if err != nil {
		return err
	}
	sqlDB, err := openSQLite(src, "_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)")
	if err != nil {
		return err
	}
	defer sqlDB.Close()
	_, err = sqlDB.Exec("VACUUM INTO " + sqlQuote(filepath.ToSlash(absDest)))
	return err
}

func restoreDB(backupPath, destPath string) error {
	if err := integrityCheck(backupPath); err != nil {
		return err
	}
	if _, err := os.Stat(destPath); err == nil {
		if err := lockAndCheckpoint(destPath); err != nil {
			return err
		}
		before := destPath + ".before-restore"
		if err := copyFile(destPath, before); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	if dir := filepath.Dir(destPath); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	if err := copyFile(backupPath, destPath); err != nil {
		return err
	}
	_ = os.Remove(destPath + "-wal")
	_ = os.Remove(destPath + "-shm")
	return nil
}

func integrityCheck(path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}
	sqlDB, err := openSQLite("file:"+filepath.ToSlash(abs), "mode=ro&_pragma=busy_timeout(5000)")
	if err != nil {
		return err
	}
	defer sqlDB.Close()
	var result string
	if err := sqlDB.QueryRow("PRAGMA integrity_check").Scan(&result); err != nil {
		return err
	}
	if result != "ok" {
		return fmt.Errorf("integrity_check: %s", result)
	}
	return nil
}

func lockAndCheckpoint(path string) error {
	sqlDB, err := openSQLite(path, "_pragma=busy_timeout(0)&_pragma=locking_mode(EXCLUSIVE)")
	if err != nil {
		if isLocked(err) {
			return errLocked
		}
		return err
	}
	defer sqlDB.Close()
	if _, err := sqlDB.Exec("BEGIN EXCLUSIVE"); err != nil {
		if isLocked(err) {
			return errLocked
		}
		return err
	}
	if _, err := sqlDB.Exec("PRAGMA wal_checkpoint(TRUNCATE)"); err != nil {
		_, _ = sqlDB.Exec("ROLLBACK")
		if isLocked(err) {
			return errLocked
		}
		return err
	}
	_, err = sqlDB.Exec("COMMIT")
	return err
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

func openSQLite(path, query string) (*sql.DB, error) {
	dsn := path
	if query != "" {
		dsn = path + "?" + query
	}
	sqlDB, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(1)
	if err := sqlDB.Ping(); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	return sqlDB, nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp := dst + ".tmp"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := out.Sync(); err != nil {
		_ = out.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, dst)
}

func sqlQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

func isLocked(err error) bool {
	if err == nil {
		return false
	}
	s := strings.ToLower(err.Error())
	return strings.Contains(s, "locked") || strings.Contains(s, "busy")
}
