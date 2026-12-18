package db

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type testTB interface {
	Helper()
	Fatal(args ...any)
	Cleanup(fn func())
	Errorf(format string, args ...any)
}

const (
	// DefaultTestURL is used when DATABASE_URL is unset in tests.
	DefaultTestURL = "postgres://pip:pip@127.0.0.1:5432/pip?sslmode=disable"

	testTemplateName = "pip_test_template"
	testLockKey      = 259001
)

var identRe = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

var (
	templateOnce sync.Once
	templateErr  error
)

func testAdminURL() string {
	if v := strings.TrimSpace(os.Getenv("DATABASE_URL")); v != "" {
		return v
	}
	return DefaultTestURL
}

func withDatabase(dsn, name string) (string, error) {
	u, err := url.Parse(dsn)
	if err != nil {
		return "", err
	}
	if u.Scheme == "" {
		return "", fmt.Errorf("DATABASE_URL must be a postgres:// URL")
	}
	u.Path = "/" + name
	return u.String(), nil
}

func adminDSN(dsn string) (string, error) {
	return withDatabase(dsn, "postgres")
}

func openAdmin() (*sql.DB, error) {
	dsn, err := adminDSN(testAdminURL())
	if err != nil {
		return nil, err
	}
	sqlDB, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}
	if err := sqlDB.Ping(); err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("%w\nPostgreSQL is required for tests. Start it with: docker compose up -d postgres\nDATABASE_URL default: %s", err, DefaultTestURL)
	}
	return sqlDB, nil
}

func quoteIdent(name string) string {
	if !identRe.MatchString(name) {
		panic("unsafe database name " + name)
	}
	return name
}

func uniqueDBName() (string, error) {
	var b [6]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return "pip_t_" + hex.EncodeToString(b[:]), nil
}

func terminateDB(admin *sql.DB, name string) {
	_, _ = admin.Exec(`SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname = $1 AND pid <> pg_backend_pid()`, name)
}

func dropDB(admin *sql.DB, name string) error {
	terminateDB(admin, name)
	_, err := admin.Exec(`DROP DATABASE IF EXISTS ` + quoteIdent(name))
	return err
}

func ensureTestTemplate() error {
	templateOnce.Do(func() {
		admin, err := openAdmin()
		if err != nil {
			templateErr = err
			return
		}
		defer func() { _ = admin.Close() }()
		if _, err := admin.Exec(fmt.Sprintf(`SELECT pg_advisory_lock(%d)`, testLockKey)); err != nil {
			templateErr = err
			return
		}
		defer func() { _, _ = admin.Exec(fmt.Sprintf(`SELECT pg_advisory_unlock(%d)`, testLockKey)) }()

		var exists bool
		if err := admin.QueryRow(`SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname = $1)`, testTemplateName).Scan(&exists); err != nil {
			templateErr = err
			return
		}
		if exists {
			url, err := withDatabase(testAdminURL(), testTemplateName)
			if err != nil {
				templateErr = err
				return
			}
			d, err := Open(url)
			if err == nil {
				ver, vErr := d.UserVersion()
				_ = d.Close()
				if vErr == nil && ver == CurrentVersion {
					terminateDB(admin, testTemplateName)
					return
				}
			}
			if err := dropDB(admin, testTemplateName); err != nil {
				templateErr = err
				return
			}
		}
		if _, err := admin.Exec(`CREATE DATABASE ` + quoteIdent(testTemplateName)); err != nil {
			templateErr = err
			return
		}
		url, err := withDatabase(testAdminURL(), testTemplateName)
		if err != nil {
			templateErr = err
			return
		}
		d, err := Open(url)
		if err != nil {
			_ = dropDB(admin, testTemplateName)
			templateErr = err
			return
		}
		_ = d.Close()
		terminateDB(admin, testTemplateName)
	})
	return templateErr
}

// OpenTest opens a disposable PostgreSQL database cloned from a migrated
// template and drops it with t.Cleanup.
func OpenTest(t testTB) *DB {
	t.Helper()
	if err := ensureTestTemplate(); err != nil {
		t.Fatal(err)
	}
	admin, err := openAdmin()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = admin.Close() }()

	name, err := uniqueDBName()
	if err != nil {
		t.Fatal(err)
	}
	_, err = admin.Exec(`CREATE DATABASE ` + quoteIdent(name) + ` TEMPLATE ` + quoteIdent(testTemplateName))
	if err != nil {
		t.Fatal(err)
	}
	url, err := withDatabase(testAdminURL(), name)
	if err != nil {
		_ = dropDB(admin, name)
		t.Fatal(err)
	}
	database, err := Open(url)
	if err != nil {
		_ = dropDB(admin, name)
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = database.Close()
		admin, err := openAdmin()
		if err != nil {
			t.Errorf("cleanup admin: %v", err)
			return
		}
		defer func() { _ = admin.Close() }()
		if err := dropDB(admin, name); err != nil {
			t.Errorf("drop test database %s: %v", name, err)
		}
	})
	return database
}

// CreateEmptyURL creates an unmigrated PostgreSQL database and returns its URL.
// t.Cleanup drops it.
func CreateEmptyURL(t testTB) string {
	t.Helper()
	admin, err := openAdmin()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = admin.Close() }()
	name, err := uniqueDBName()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(`CREATE DATABASE ` + quoteIdent(name)); err != nil {
		t.Fatal(err)
	}
	url, err := withDatabase(testAdminURL(), name)
	if err != nil {
		_ = dropDB(admin, name)
		t.Fatal(err)
	}
	t.Cleanup(func() {
		admin, err := openAdmin()
		if err != nil {
			t.Errorf("cleanup admin: %v", err)
			return
		}
		defer func() { _ = admin.Close() }()
		if err := dropDB(admin, name); err != nil {
			t.Errorf("drop test database %s: %v", name, err)
		}
	})
	return url
}
