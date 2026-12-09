// exportquiz dumps the ranked quiz bank as JSONL for importquiz.
//
// Each line is {"xgid","dice","family","source","tier"} with dice as [d1,d2].
// Rows are ordered by id. Inactive rows are skipped unless -include-inactive.
//
//	go run ./cmd/exportquiz [-db path] [-out file.jsonl] [-family f] [-tier t] [-source s] [-include-inactive]
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/Elliot727/pip-backend/internal/db"
)

func main() {
	dbPath := flag.String("db", "", "SQLite database path (default: PIP_DB or ~/.pip/pip.db)")
	outPath := flag.String("out", "", "JSONL file (default: stdout)")
	family := flag.String("family", "", "only this family")
	tier := flag.String("tier", "", "core or advanced")
	source := flag.String("source", "", "only this source")
	includeInactive := flag.Bool("include-inactive", false, "include retired and inactive rows")
	flag.Parse()

	database, err := db.Open(*dbPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "open db: %v\n", err)
		os.Exit(1)
	}
	defer database.Close()

	out := io.Writer(os.Stdout)
	if *outPath != "" {
		f, err := os.Create(*outPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "open out: %v\n", err)
			os.Exit(1)
		}
		defer f.Close()
		out = f
	}

	filter := db.QuizPositionFilter{
		Family:          *family,
		Tier:            *tier,
		Source:          *source,
		IncludeInactive: *includeInactive,
	}
	if err := exportQuiz(database, out, os.Stderr, filter); err != nil {
		fmt.Fprintf(os.Stderr, "exportquiz: %v\n", err)
		os.Exit(1)
	}
}

type jsonlRow struct {
	XGID   string `json:"xgid"`
	Dice   [2]int `json:"dice"`
	Family string `json:"family"`
	Source string `json:"source"`
	Tier   string `json:"tier"`
}

func exportQuiz(database *db.DB, out, summary io.Writer, filter db.QuizPositionFilter) error {
	rows, err := database.ListQuizPositions(filter)
	if err != nil {
		return err
	}
	skipped := 0
	if !filter.IncludeInactive {
		all, err := database.ListQuizPositions(db.QuizPositionFilter{
			Family:          filter.Family,
			Tier:            filter.Tier,
			Source:          filter.Source,
			IncludeInactive: true,
		})
		if err != nil {
			return err
		}
		skipped = len(all) - len(rows)
	}
	if err := encodeJSONL(out, rows); err != nil {
		return err
	}
	writeSummary(summary, rows, skipped)
	return nil
}

func encodeJSONL(w io.Writer, rows []db.QuizPositionRow) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	for _, r := range rows {
		if err := enc.Encode(jsonlRow{
			XGID:   r.XGID,
			Dice:   r.Dice,
			Family: r.Family,
			Source: r.Source,
			Tier:   r.Tier,
		}); err != nil {
			return err
		}
	}
	return nil
}

func writeSummary(w io.Writer, rows []db.QuizPositionRow, skippedInactive int) {
	fmt.Fprintf(w, "exported %d ranked quiz positions", len(rows))
	if skippedInactive > 0 {
		fmt.Fprintf(w, " (skipped %d inactive)", skippedInactive)
	}
	fmt.Fprintln(w)
	core, advanced := 0, 0
	byFamily := map[string]int{}
	for _, r := range rows {
		if r.Tier == "advanced" {
			advanced++
		} else {
			core++
		}
		key := r.Family
		if key == "" {
			key = "untagged"
		}
		byFamily[key]++
	}
	fmt.Fprintf(w, "tier core=%d advanced=%d\n", core, advanced)
	fmt.Fprint(w, "family")
	names := append([]string{}, db.QuizFamilyNames...)
	names = append(names, "untagged")
	for _, name := range names {
		if n := byFamily[name]; n > 0 {
			fmt.Fprintf(w, " %s=%d", name, n)
		}
	}
	fmt.Fprintln(w)
}
