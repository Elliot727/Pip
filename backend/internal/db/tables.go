package db

import "strings"

// DataTables is every user-data table copied by the SQLite importer and backup.
// schema_version is omitted; PostgreSQL migrations own it.
var DataTables = []string{
	"match",
	"game",
	"rating",
	"pair_stats",
	"rating_match",
	"rating_history",
	"quiz_attempt",
	"quiz_position",
	"quiz_cube_position",
	"quiz_history",
	"account",
	"session",
	"local_import",
}

// SerialTables have IDENTITY id columns that must be advanced past imported max(id).
var SerialTables = []string{
	"rating_match",
	"rating_history",
	"quiz_attempt",
	"quiz_position",
	"quiz_cube_position",
	"quiz_history",
}

// QuoteTable quotes SQL identifiers that are reserved (match).
func QuoteTable(name string) string {
	if name == "match" || name == "session" {
		return `"` + name + `"`
	}
	return name
}

// TruncateData removes every user-data row and reseeds ladder ratings.
func (d *DB) TruncateData() error {
	quoted := make([]string, len(DataTables))
	for i, t := range DataTables {
		quoted[i] = QuoteTable(t)
	}
	if _, err := d.exec(`TRUNCATE ` + strings.Join(quoted, ", ") + ` RESTART IDENTITY CASCADE`); err != nil {
		return err
	}
	return d.ensurePlayers()
}
