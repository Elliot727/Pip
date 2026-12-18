// fixturedb fills a PostgreSQL database with Pip's normal migrations
// and deterministic sample data for local runs and agent swarms.
//
//	DATABASE_URL=postgres://pip:pip@127.0.0.1:5432/pip?sslmode=disable go run ./cmd/fixturedb
//
// Contents (fixed -seed, default 20261114):
//   - finished money games vs different ladder bots (basic, aggressive),
//     including one played as Black;
//   - one imported .mat match (source=import) with graded v6 cube events;
//   - a small ranked quiz bank (seedquiz generation, small counts);
//   - a few cube-trainer rows.
//
// Live ladder games are rated through the normal Glicko-2 path. Imported
// .mat games are unrated. The command refuses to overwrite a database that
// already has games unless -force is set.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

const usageText = "usage: fixturedb [-url DATABASE_URL] [-seed N] [-force]"

const defaultSeed = uint64(20261114)

var errURLRequired = errors.New("DATABASE_URL is required (or pass -url)")

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("fixturedb", flag.ContinueOnError)
	fs.SetOutput(stderr)
	url := fs.String("url", "", "PostgreSQL URL (default DATABASE_URL)")
	seed := fs.Uint64("seed", defaultSeed, "deterministic generation seed")
	force := fs.Bool("force", false, "wipe existing user data before seeding")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 0 {
		_, _ = fmt.Fprintln(stderr, usageText)
		return 2
	}
	pgURL := *url
	if pgURL == "" {
		pgURL = os.Getenv("DATABASE_URL")
	}
	if pgURL == "" {
		_, _ = fmt.Fprintln(stderr, usageText)
		_, _ = fmt.Fprintln(stderr, errURLRequired)
		return 2
	}

	stats, err := buildFixture(pgURL, *seed, *force)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "fixturedb: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "fixturedb: wrote PostgreSQL games=%d quiz=%d cube=%d (live games rated; imports unrated)\n",
		stats.Games, stats.Quiz, stats.Cube)
	return 0
}
