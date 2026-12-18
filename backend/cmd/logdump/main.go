// logdump prints a stored Pip game log as readable text.
//
//	logdump -url DATABASE_URL -id <gameID>
//	logdump -url DATABASE_URL -list [-limit 20]
//	logdump -url DATABASE_URL -id <gameID> -json
//	logdump -raw file
//
// The database is opened through DATABASE_URL and never written by this command.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/gamelog"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("logdump", flag.ContinueOnError)
	fs.SetOutput(stderr)
	dbURL := fs.String("url", "", "PostgreSQL URL (default DATABASE_URL)")
	id := fs.String("id", "", "game id to dump")
	list := fs.Bool("list", false, "list recent games")
	limit := fs.Int("limit", 20, "max games for -list")
	asJSON := fs.Bool("json", false, "print HistoryDetail JSON as the API would")
	rawPath := fs.String("raw", "", "decode a raw log blob file")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	switch {
	case *rawPath != "":
		if *list || *id != "" {
			_, _ = fmt.Fprintln(stderr, "usage: logdump -raw file [-json]")
			return 2
		}
		return dumpRaw(*rawPath, *asJSON, stdout, stderr)
	case *list:
		if *id != "" {
			_, _ = fmt.Fprintln(stderr, "usage: logdump [-url DATABASE_URL] -list [-limit N]")
			return 2
		}
		return listGames(*dbURL, *limit, stdout, stderr)
	case *id != "":
		return dumpGame(*dbURL, *id, *asJSON, stdout, stderr)
	default:
		_, _ = fmt.Fprintln(stderr, "usage: logdump [-url DATABASE_URL] -id <gameID> | -list [-limit N] | -raw file")
		return 2
	}
}

func dumpGame(path, id string, asJSON bool, stdout, stderr io.Writer) int {
	database, err := db.Open(path)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "open db: %v\n", err)
		return 1
	}
	defer func() { _ = database.Close() }()
	g, err := database.GetGame(id)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "%v\n", err)
		return 1
	}
	if asJSON {
		return writeJSON(stdout, stderr, g)
	}
	writeGameText(stdout, g)
	return 0
}

func listGames(path string, limit int, stdout, stderr io.Writer) int {
	database, err := db.Open(path)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "open db: %v\n", err)
		return 1
	}
	defer func() { _ = database.Close() }()
	if limit <= 0 {
		limit = 20
	}
	games, _, err := database.ListGames(db.HistoryQuery{Limit: limit})
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "%v\n", err)
		return 1
	}
	for _, g := range games {
		when := time.Unix(g.CreatedAt, 0).UTC().Format(time.RFC3339)
		_, _ = fmt.Fprintf(stdout, "%s %s %s %s\n", g.ID, when, g.BotName, g.Result)
	}
	return 0
}

func dumpRaw(path string, asJSON bool, stdout, stderr io.Writer) int {
	blob, err := os.ReadFile(path)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "%v\n", err)
		return 1
	}
	log, err := gamelog.Decode(blob)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "%v\n", err)
		return 1
	}
	if asJSON {
		return writeJSON(stdout, stderr, log)
	}
	writeLogText(stdout, log)
	return 0
}

func writeJSON(stdout, stderr io.Writer, v any) int {
	enc := json.NewEncoder(stdout)
	if err := enc.Encode(v); err != nil {
		_, _ = fmt.Fprintf(stderr, "%v\n", err)
		return 1
	}
	return 0
}

func writeGameText(w io.Writer, g *db.GameDetail) {
	_, _ = fmt.Fprintf(w, "id=%s status=%s bot=%s source=%s result=%s winner=%s\n",
		g.ID, g.Status, g.BotName, g.Source, g.Result, g.Winner)
	if g.Log != nil {
		writeLogText(w, g.Log)
	}
}

func writeLogText(w io.Writer, log *gamelog.Log) {
	h := log.Header
	_, _ = fmt.Fprintf(w, "header version=%d first=%s botLevel=%d open=%d-%d analysis=%d matchLen=%d scores=%d-%d human=%s\n",
		h.Version, sideName(h.First), h.BotLevel, h.OpenW, h.OpenB, h.Analysis, h.MatchLength, h.ScoreWhite, h.ScoreBlack, humanName(h.HumanSide))
	for i, e := range log.Events {
		_, _ = fmt.Fprintln(w, formatEvent(i, e))
	}
}

func formatEvent(i int, e gamelog.Event) string {
	parts := []string{fmt.Sprintf("%d", i), kindName(e.Kind)}
	if e.Side != 0 {
		parts = append(parts, "side="+sideName(e.Side))
	}
	if e.Kind == gamelog.KindTurn || e.Kind == gamelog.KindPass || e.D1 != 0 || e.D2 != 0 {
		parts = append(parts, fmt.Sprintf("dice=%d-%d", e.D1, e.D2))
	}
	if len(e.Plays) > 0 {
		parts = append(parts, "plays="+formatPlays(e.Plays))
	}
	if e.Kind == gamelog.KindTurn || e.Kind == gamelog.KindEnd || e.EquityMilli != 0 {
		parts = append(parts, fmt.Sprintf("equity=%d", e.EquityMilli))
	}
	if e.Kind == gamelog.KindTurn || gamelog.IsCubeKind(e.Kind) || e.LossMilli != 0 {
		parts = append(parts, fmt.Sprintf("loss=%d", e.LossMilli))
	}
	if e.Kind == gamelog.KindTurn || e.LuckMilli != 0 {
		parts = append(parts, fmt.Sprintf("luck=%d", e.LuckMilli))
	}
	if gamelog.IsCubeKind(e.Kind) {
		action := e.CubeAction
		if action == "" {
			action = gamelog.CubeActionForKind(e.Kind)
		}
		parts = append(parts,
			fmt.Sprintf("cube=%d", e.Cube),
			"owner="+gamelog.CubeOwnerName(e.Owner),
			"cubeAction="+action,
			"bestAction="+e.BestAction,
		)
	}
	if e.Kind == gamelog.KindEnd && e.Winner != 0 {
		parts = append(parts, "winner="+sideName(e.Winner))
	}
	return strings.Join(parts, " ")
}

func formatPlays(plays []gamelog.Play) string {
	out := make([]string, len(plays))
	for i, p := range plays {
		out[i] = fmt.Sprintf("%d/%d", p.From, p.To)
	}
	return strings.Join(out, " ")
}

func kindName(k uint8) string {
	switch k {
	case gamelog.KindTurn:
		return "turn"
	case gamelog.KindPass:
		return "pass"
	case gamelog.KindEnd:
		return "end"
	case gamelog.KindDouble:
		return "double"
	case gamelog.KindTake:
		return "take"
	case gamelog.KindDrop:
		return "drop"
	case gamelog.KindNoDouble:
		return "no-double"
	default:
		return fmt.Sprintf("kind%d", k)
	}
}

func sideName(s uint8) string {
	switch s {
	case gamelog.SideWhite:
		return "white"
	case gamelog.SideBlack:
		return "black"
	default:
		return ""
	}
}

// humanName is header byte 14: 0 unknown (legacy), 1 White, 2 Black.
func humanName(s uint8) string {
	switch s {
	case gamelog.SideWhite:
		return "white"
	case gamelog.SideBlack:
		return "black"
	default:
		return "unknown"
	}
}
