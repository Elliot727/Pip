// fixturedb creates a fresh SQLite database with Pip's normal migrations
// and fills it deterministically for local runs and agent swarms.
//
//	go run ./cmd/fixturedb -out /tmp/fixture.db
//	PIP_DB=/tmp/fixture.db go run .
//
// Contents (fixed -seed, default 20261114):
//   - finished money games vs different ladder bots (basic, aggressive),
//     including one played as Black;
//   - one imported .mat match (source=import) with graded v6 cube events;
//   - a small ranked quiz bank (seedquiz generation, small counts);
//   - a few cube-trainer rows.
//
// Live ladder games are rated through the normal Glicko-2 path. Imported
// .mat games are unrated. The command refuses to overwrite -out unless
// -force is set.
//
// Makefile / README documentation is a follow-up after the make-fuzz PR.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

const usageText = "usage: fixturedb -out path [-seed N] [-force]"

const defaultSeed = uint64(20261114)

var errOutRequired = errors.New(" -out is required")

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("fixturedb", flag.ContinueOnError)
	fs.SetOutput(stderr)
	out := fs.String("out", "", "SQLite database path to create (required)")
	seed := fs.Uint64("seed", defaultSeed, "deterministic generation seed")
	force := fs.Bool("force", false, "overwrite an existing -out file")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 0 || *out == "" {
		fmt.Fprintln(stderr, usageText)
		if *out == "" {
			fmt.Fprintln(stderr, errOutRequired)
		}
		return 2
	}

	stats, err := buildFixture(*out, *seed, *force)
	if err != nil {
		fmt.Fprintf(stderr, "fixturedb: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "fixturedb: wrote %s games=%d quiz=%d cube=%d (live games rated; imports unrated)\n",
		*out, stats.Games, stats.Quiz, stats.Cube)
	return 0
}
