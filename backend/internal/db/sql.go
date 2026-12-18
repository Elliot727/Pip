package db

import (
	"database/sql"
	"strconv"
	"strings"
)

func rewrite(query string) string {
	if !strings.Contains(query, "?") {
		return query
	}
	var b strings.Builder
	b.Grow(len(query) + 8)
	n := 0
	inSingle := false
	inDouble := false
	for i := 0; i < len(query); i++ {
		c := query[i]
		if inSingle {
			b.WriteByte(c)
			if c == '\'' {
				if i+1 < len(query) && query[i+1] == '\'' {
					b.WriteByte(query[i+1])
					i++
					continue
				}
				inSingle = false
			}
			continue
		}
		if inDouble {
			b.WriteByte(c)
			if c == '"' {
				inDouble = false
			}
			continue
		}
		switch c {
		case '\'':
			inSingle = true
			b.WriteByte(c)
		case '"':
			inDouble = true
			b.WriteByte(c)
		case '?':
			n++
			b.WriteByte('$')
			b.WriteString(strconv.Itoa(n))
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

func (d *DB) execStatements(stmts ...string) error {
	for _, stmt := range stmts {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}
		if _, err := d.sql.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}

func (d *DB) exec(query string, args ...any) (sql.Result, error) {
	return d.sql.Exec(rewrite(query), args...)
}

func (d *DB) query(query string, args ...any) (*sql.Rows, error) {
	return d.sql.Query(rewrite(query), args...)
}

func (d *DB) queryRow(query string, args ...any) *sql.Row {
	return d.sql.QueryRow(rewrite(query), args...)
}

func (d *DB) begin() (*Tx, error) {
	raw, err := d.sql.Begin()
	if err != nil {
		return nil, err
	}
	return &Tx{Tx: raw}, nil
}

// Begin starts a transaction that rewrites ? placeholders.
func (d *DB) Begin() (*Tx, error) {
	return d.begin()
}

// Tx is a database/sql transaction that rewrites ? placeholders for PostgreSQL.
type Tx struct {
	*sql.Tx
}

func (t *Tx) Exec(query string, args ...any) (sql.Result, error) {
	return t.Tx.Exec(rewrite(query), args...)
}

func (t *Tx) Query(query string, args ...any) (*sql.Rows, error) {
	return t.Tx.Query(rewrite(query), args...)
}

func (t *Tx) QueryRow(query string, args ...any) *sql.Row {
	return t.Tx.QueryRow(rewrite(query), args...)
}

func (t *Tx) Prepare(query string) (*sql.Stmt, error) {
	return t.Tx.Prepare(rewrite(query))
}

// Exec runs query with ? placeholders rewritten for PostgreSQL.
func (d *DB) Exec(query string, args ...any) (sql.Result, error) {
	return d.exec(query, args...)
}

// QueryRow runs query with ? placeholders rewritten for PostgreSQL.
func (d *DB) QueryRow(query string, args ...any) *sql.Row {
	return d.queryRow(query, args...)
}

// SQL returns the underlying pool. Callers must use $1 placeholders.
func (d *DB) SQL() *sql.DB {
	return d.sql
}
