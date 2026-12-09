// importquiz loads researched ranked-quiz positions from JSONL.
//
// Each line is {"xgid","dice","family","source","best?","tier?"}.
// dice is [d1,d2] or "d1-d2". source is required. family and best are optional.
// Illegal XGIDs and Black-to-move positions are rejected. Duplicates are skipped.
//
//	go run ./cmd/importquiz positions.jsonl
//	go run ./cmd/importquiz -check -json positions.jsonl
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
)

const usageText = "usage: importquiz [-db path] [-check] [-strict] [-json] file.jsonl ..."

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("importquiz", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	dbPath := fs.String("db", "", "SQLite database path (default: PIP_DB or ~/.pip/pip.db)")
	check := fs.Bool("check", false, "validate every line and write nothing")
	strict := fs.Bool("strict", false, "treat best-play warnings as errors")
	asJSON := fs.Bool("json", false, "print the report as JSON")
	if err := fs.Parse(args); err != nil {
		fmt.Fprintln(stderr, usageText)
		return 2
	}
	files := fs.Args()
	if len(files) == 0 {
		fmt.Fprintln(stderr, usageText)
		return 2
	}

	database, err := db.Open(*dbPath)
	if err != nil {
		fmt.Fprintf(stderr, "open db: %v\n", err)
		return 1
	}
	defer database.Close()

	opts := importOpts{check: *check, strict: *strict}
	total := newReport()
	exit := 0
	for _, path := range files {
		f, err := os.Open(path)
		if err != nil {
			fmt.Fprintf(stderr, "%s: %v\n", path, err)
			return 1
		}
		got, err := importJSONL(f, path, database, opts)
		_ = f.Close()
		if err != nil && len(got.Errors) == 0 {
			fmt.Fprintf(stderr, "%s: %v\n", path, err)
			return 1
		}
		mergeReport(&total, got)
		if len(got.Errors) > 0 {
			exit = 1
		}
	}
	if err := writeReport(stdout, total, *asJSON, *check); err != nil {
		fmt.Fprintf(stderr, "write report: %v\n", err)
		return 1
	}
	return exit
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
	Best   string
}

type importOpts struct {
	check  bool
	strict bool
}

type lineIssue struct {
	File    string   `json:"file,omitempty"`
	Line    int      `json:"line"`
	Message string   `json:"message"`
	Loss    *float64 `json:"loss,omitempty"`
}

func (e lineIssue) String() string {
	loc := fmt.Sprintf("line %d", e.Line)
	if e.File != "" {
		loc = fmt.Sprintf("%s:%d", e.File, e.Line)
	}
	return loc + ": " + e.Message
}

type importReport struct {
	Rows       int            `json:"rows"`
	New        int            `json:"new"`
	Duplicates int            `json:"duplicates"`
	Inserted   int            `json:"inserted"`
	Skipped    int            `json:"skipped"`
	Errors     []lineIssue    `json:"errors"`
	Warnings   []lineIssue    `json:"warnings"`
	ByFamily   map[string]int `json:"byFamily"`
	ByTier     map[string]int `json:"byTier"`
}

func newReport() importReport {
	return importReport{
		Errors:   []lineIssue{},
		Warnings: []lineIssue{},
		ByFamily: map[string]int{},
		ByTier:   map[string]int{},
	}
}

func mergeReport(dst *importReport, src importReport) {
	if dst.Errors == nil {
		*dst = newReport()
	}
	dst.Rows += src.Rows
	dst.New += src.New
	dst.Duplicates += src.Duplicates
	dst.Inserted += src.Inserted
	dst.Skipped += src.Skipped
	dst.Errors = append(dst.Errors, src.Errors...)
	dst.Warnings = append(dst.Warnings, src.Warnings...)
	for k, n := range src.ByFamily {
		dst.ByFamily[k] += n
	}
	for k, n := range src.ByTier {
		dst.ByTier[k] += n
	}
}

func (r importReport) err() error {
	if len(r.Errors) == 0 {
		return nil
	}
	parts := make([]string, len(r.Errors))
	for i, e := range r.Errors {
		parts[i] = e.String()
	}
	return fmt.Errorf("%s", strings.Join(parts, "\n"))
}

func importJSONL(r io.Reader, name string, database *db.DB, opts importOpts) (importReport, error) {
	out := newReport()
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	var pending []db.QuizImportRow
	seen := map[string]bool{}
	lineNo := 0
	for sc.Scan() {
		lineNo++
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		row, err := parseImportLine(line)
		if err != nil {
			out.Errors = append(out.Errors, lineIssue{File: name, Line: lineNo, Message: err.Error()})
			continue
		}
		issue, warn, err := inspectRow(row, opts.strict)
		if err != nil {
			if issue.Message == "" {
				issue = lineIssue{File: name, Line: lineNo, Message: err.Error()}
			} else {
				issue.File = name
				issue.Line = lineNo
			}
			out.Errors = append(out.Errors, issue)
			continue
		}
		if warn.Message != "" {
			warn.File = name
			warn.Line = lineNo
			out.Warnings = append(out.Warnings, warn)
		}
		out.Rows++
		out.ByFamily[row.Family]++
		out.ByTier[row.Tier]++
		key := quizKey(row.XGID, row.Dice)
		dup := seen[key]
		if !dup && database != nil {
			exists, err := database.QuizPositionExists(row.XGID, row.Dice)
			if err != nil {
				return out, err
			}
			dup = exists
		}
		if dup {
			out.Duplicates++
		} else {
			out.New++
			seen[key] = true
		}
		pending = append(pending, db.QuizImportRow{
			XGID: row.XGID, Dice: row.Dice, Tier: row.Tier, Family: row.Family, Source: row.Source,
		})
	}
	if err := sc.Err(); err != nil {
		return out, err
	}
	if len(out.Errors) > 0 {
		return out, out.err()
	}
	if opts.check || database == nil {
		return out, nil
	}
	inserted, skipped, err := database.ImportQuizPositions(pending)
	if err != nil {
		return out, err
	}
	out.Inserted = inserted
	out.Skipped = skipped
	return out, nil
}

func quizKey(xgid string, dice [2]int) string {
	return fmt.Sprintf("%s\x00%d\x00%d", xgid, dice[0], dice[1])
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
	best, err := parseBest(raw.Best)
	if err != nil {
		return parsedRow{}, err
	}
	return parsedRow{
		XGID:   strings.TrimSpace(raw.XGID),
		Dice:   dice,
		Family: strings.TrimSpace(raw.Family),
		Source: strings.TrimSpace(raw.Source),
		Tier:   tier,
		Best:   best,
	}, nil
}

func parseBest(raw json.RawMessage) (string, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return "", nil
	}
	var text string
	if err := json.Unmarshal(raw, &text); err != nil {
		return "", fmt.Errorf("best must be a move notation string")
	}
	return strings.TrimSpace(text), nil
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

func inspectRow(row parsedRow, strict bool) (issue lineIssue, warn lineIssue, err error) {
	if err := validateImport(row); err != nil {
		return lineIssue{Message: err.Error()}, lineIssue{}, err
	}
	board, err := bg.DecodeXGID(row.XGID)
	if err != nil {
		return lineIssue{Message: fmt.Sprintf("illegal XGID: %v", err)}, lineIssue{}, err
	}
	board.SetDice(int8(row.Dice[0]), int8(row.Dice[1]))
	ranked := bg.RankedStaticMoves(board)
	if len(ranked) < 2 {
		err := fmt.Errorf("no real choice: fewer than two distinct resulting positions")
		return lineIssue{Message: err.Error()}, lineIssue{}, err
	}
	if row.Best == "" {
		return lineIssue{}, lineIssue{}, nil
	}
	plays, err := parseNotation(row.Best)
	if err != nil {
		err = fmt.Errorf("invalid best: %w", err)
		return lineIssue{Message: err.Error()}, lineIssue{}, err
	}
	idx, ok := bg.CandidateIndex(board, ranked, bg.Move{Plays: plays})
	if !ok {
		err := fmt.Errorf("best %q is not a legal play", row.Best)
		return lineIssue{Message: err.Error()}, lineIssue{}, err
	}
	if idx == 0 {
		return lineIssue{}, lineIssue{}, nil
	}
	loss := ranked[idx].Loss
	msg := fmt.Sprintf("stated best %q is not top (rank %d, loss=%.3f)", row.Best, idx+1, loss)
	item := lineIssue{Message: msg, Loss: &loss}
	if strict {
		item.Message = msg
		return item, lineIssue{}, fmt.Errorf("%s", msg)
	}
	item.Message = "warning: " + msg
	return lineIssue{}, item, nil
}

func validateImport(row parsedRow) error {
	if row.XGID == "" {
		return fmt.Errorf("missing xgid")
	}
	if row.Source == "" {
		return fmt.Errorf("missing source")
	}
	if row.Tier != "core" && row.Tier != "advanced" {
		return fmt.Errorf("invalid quiz tier %q", row.Tier)
	}
	if err := db.ValidateQuizFamily(row.Family, true); err != nil {
		return err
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

func parseNotation(s string) ([]bg.Play, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, fmt.Errorf("empty notation")
	}
	var plays []bg.Play
	for _, hop := range strings.Fields(s) {
		hop = strings.TrimSuffix(hop, "*")
		parts := strings.Split(hop, "/")
		if len(parts) < 2 {
			return nil, fmt.Errorf("invalid notation %q", s)
		}
		for i := 0; i < len(parts)-1; i++ {
			from, err := parsePoint(parts[i])
			if err != nil {
				return nil, fmt.Errorf("invalid notation %q: %w", s, err)
			}
			to, err := parsePoint(parts[i+1])
			if err != nil {
				return nil, fmt.Errorf("invalid notation %q: %w", s, err)
			}
			plays = append(plays, bg.Play{From: from, To: to})
		}
	}
	if len(plays) == 0 {
		return nil, fmt.Errorf("invalid notation %q", s)
	}
	return plays, nil
}

func parsePoint(s string) (int8, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.TrimSuffix(s, "*")
	switch s {
	case "bar", "off":
		return 0, nil
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 1 || n > 24 {
		return 0, fmt.Errorf("invalid point %q", s)
	}
	return int8(n), nil
}

func writeReport(w io.Writer, r importReport, asJSON, check bool) error {
	if r.Errors == nil {
		r.Errors = []lineIssue{}
	}
	if r.Warnings == nil {
		r.Warnings = []lineIssue{}
	}
	if r.ByFamily == nil {
		r.ByFamily = map[string]int{}
	}
	if r.ByTier == nil {
		r.ByTier = map[string]int{}
	}
	if asJSON {
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(r)
	}
	for _, e := range r.Errors {
		fmt.Fprintln(w, e.String())
	}
	for _, e := range r.Warnings {
		fmt.Fprintln(w, e.String())
	}
	fmt.Fprintf(w, "rows=%d new=%d duplicates=%d\n", r.Rows, r.New, r.Duplicates)
	fmt.Fprintf(w, "by family: %s\n", formatCounts(r.ByFamily, true))
	fmt.Fprintf(w, "by tier: %s\n", formatCounts(r.ByTier, false))
	if check {
		fmt.Fprintf(w, "checked ranked quiz positions: rows=%d new=%d duplicates=%d (no writes)\n", r.Rows, r.New, r.Duplicates)
		return nil
	}
	fmt.Fprintf(w, "imported ranked quiz positions: inserted=%d skipped=%d\n", r.Inserted, r.Skipped)
	return nil
}

func formatCounts(m map[string]int, emptyAsNone bool) string {
	if len(m) == 0 {
		return "(none)"
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		label := k
		if k == "" && emptyAsNone {
			label = "(none)"
		}
		parts = append(parts, fmt.Sprintf("%s=%d", label, m[k]))
	}
	return strings.Join(parts, " ")
}
