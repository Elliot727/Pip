package db

import "testing"

func TestRewritePlaceholders(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{`SELECT 1`, `SELECT 1`},
		{`SELECT * FROM game WHERE id=?`, `SELECT * FROM game WHERE id=$1`},
		{`INSERT INTO t (a, b) VALUES (?, ?)`, `INSERT INTO t (a, b) VALUES ($1, $2)`},
		{`SELECT '?'`, `SELECT '?'`},
		{`SELECT "col?" FROM t WHERE id=?`, `SELECT "col?" FROM t WHERE id=$1`},
		{`SELECT 'it''s ?' WHERE x=?`, `SELECT 'it''s ?' WHERE x=$1`},
		{`UPDATE "match" SET status=? WHERE id=?`, `UPDATE "match" SET status=$1 WHERE id=$2`},
	}
	for _, tc := range tests {
		if got := rewrite(tc.in); got != tc.want {
			t.Fatalf("rewrite(%q)=%q, want %q", tc.in, got, tc.want)
		}
	}
}
