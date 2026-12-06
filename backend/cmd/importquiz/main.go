// importquiz loads researched ranked-quiz positions from JSONL.
//
// Each line is {"xgid","dice","family","source","best?","tier?"}.
// dice is [d1,d2] or "d1-d2". source is required. family and best are optional.
// Illegal XGIDs and Black-to-move positions are rejected. Duplicates are skipped.
//
//	go run ./cmd/importquiz positions.jsonl
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
)

func main() {
	dbPath := flag.String("db", "", "SQLite database path (default: PIP_DB or ~/.pip/pip.db)")
	flag.Parse()
	files := flag.Args()
	if len(files) == 0 {
		fmt.Fprintln(os.Stderr, "usage: importquiz [-db path] file.jsonl ...")
		os.Exit(2)
	}

	database, err := db.Open(*dbPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "open db: %v\n", err)
		os.Exit(1)
	}
	defer database.Close()

	var total importResult
	for _, path := range files {
		f, err := os.Open(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", path, err)
			os.Exit(1)
		}
		got, err := importJSONL(f, database)
		_ = f.Close()
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", path, err)
			os.Exit(1)
		}
		total.inserted += got.inserted
		total.skipped += got.skipped
	}
	fmt.Printf("imported ranked quiz positions: inserted=%d skipped=%d\n", total.inserted, total.skipped)
}

type importRow struct {
	XGID   string          `json:"xgid"`
	Dice   json.RawMessage `json:"dice"`
	Family string          `json:"family"`
	Source string          `json:"source"`
	Best   json.RawMessage `json:"best"`
	Tier   string          `json:"tier"`
}

type parsedRow struct {
	XGID   string
	Dice   [2]int
	Family string
	Source string
	Tier   string
}

type importResult struct {
	inserted int
	skipped  int
}

func importJSONL(r io.Reader, database *db.DB) (importResult, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	var out importResult
	lineNo := 0
	for sc.Scan() {
		lineNo++
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		row, err := parseImportLine(line)
		if err != nil {
			return out, fmt.Errorf("line %d: %w", lineNo, err)
		}
		if err := validateImport(row); err != nil {
			return out, fmt.Errorf("line %d: %w", lineNo, err)
		}
		inserted, err := database.ImportQuizPosition(row.XGID, row.Dice, row.Tier, row.Family, row.Source)
		if err != nil {
			return out, fmt.Errorf("line %d: %w", lineNo, err)
		}
		if inserted {
			out.inserted++
		} else {
			out.skipped++
		}
	}
	if err := sc.Err(); err != nil {
		return out, err
	}
	return out, nil
}

func parseImportLine(line string) (parsedRow, error) {
	var raw importRow
	if err := json.Unmarshal([]byte(line), &raw); err != nil {
		return parsedRow{}, fmt.Errorf("invalid JSON: %w", err)
	}
	dice, err := parseDice(raw.Dice)
	if err != nil {
		return parsedRow{}, err
	}
	tier := strings.TrimSpace(raw.Tier)
	if tier == "" {
		tier = "core"
	}
	return parsedRow{
		XGID:   strings.TrimSpace(raw.XGID),
		Dice:   dice,
		Family: strings.TrimSpace(raw.Family),
		Source: strings.TrimSpace(raw.Source),
		Tier:   tier,
	}, nil
}

func parseDice(raw json.RawMessage) ([2]int, error) {
	var none [2]int
	if len(raw) == 0 {
		return none, fmt.Errorf("missing dice")
	}
	var pair []int
	if err := json.Unmarshal(raw, &pair); err == nil {
		if len(pair) != 2 {
			return none, fmt.Errorf("dice must be two integers")
		}
		return [2]int{pair[0], pair[1]}, nil
	}
	var text string
	if err := json.Unmarshal(raw, &text); err != nil {
		return none, fmt.Errorf("dice must be [d1,d2] or \"d1-d2\"")
	}
	parts := strings.Split(strings.TrimSpace(text), "-")
	if len(parts) != 2 {
		return none, fmt.Errorf("dice must be [d1,d2] or \"d1-d2\"")
	}
	d1, err1 := strconv.Atoi(parts[0])
	d2, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil {
		return none, fmt.Errorf("dice must be [d1,d2] or \"d1-d2\"")
	}
	return [2]int{d1, d2}, nil
}

func validateImport(row parsedRow) error {
	if row.XGID == "" {
		return fmt.Errorf("missing xgid")
	}
	if row.Source == "" {
		return fmt.Errorf("missing source")
	}
	board, err := bg.DecodeXGID(row.XGID)
	if err != nil {
		return fmt.Errorf("illegal XGID: %w", err)
	}
	if board.Turn != bg.White {
		return fmt.Errorf("illegal XGID: ranked quiz is White to move")
	}
	if row.Dice[0] < 1 || row.Dice[0] > 6 || row.Dice[1] < 1 || row.Dice[1] > 6 {
		return fmt.Errorf("illegal dice")
	}
	board.SetDice(int8(row.Dice[0]), int8(row.Dice[1]))
	if len(board.LegalMoves()) == 0 {
		return fmt.Errorf("illegal XGID: no legal play for %d-%d", row.Dice[0], row.Dice[1])
	}
	return nil
}
