// seedcube builds an initial cube-trainer bank from legal deterministic
// self-play. It is intentionally reproducible: the same seed produces the
// same candidate set. Researched positions can be added with -in JSONL
// without changing the cube-trainer route.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"strings"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
)

func main() {
	dbPath := flag.String("db", "", "SQLite database path (default: PIP_DB or ~/.pip/pip.db)")
	doubleWant := flag.Int("double", 200, "number of double-prompt positions to add")
	takeWant := flag.Int("take", 200, "number of take-prompt positions to add")
	seed := flag.Uint64("seed", 20261114, "deterministic generation seed")
	inPath := flag.String("in", "", "optional JSONL of {\"xgid\",\"prompt\"} cube positions")
	flag.Parse()

	database, err := db.Open(*dbPath)
	if err != nil {
		panic(err)
	}
	defer database.Close()

	rng := rand.New(rand.NewPCG(*seed, *seed^0x9e3779b97f4a7c15))
	seeds, attempts := generateCubeBank(rng, *doubleWant, *takeWant, 200000)
	double, take := 0, 0
	for _, row := range seeds {
		if err := database.AddQuizCubePosition(row.XGID, row.Prompt); err != nil {
			panic(err)
		}
		if row.Prompt == db.CubePromptDouble {
			double++
		} else {
			take++
		}
	}
	fmt.Printf("seeded cube trainer bank: double=%d take=%d attempts=%d\n", double, take, attempts)
	dumpCubeSample(seeds)
	if double < *doubleWant || take < *takeWant {
		panic("generation limit reached before requested bank size")
	}

	if strings.TrimSpace(*inPath) != "" {
		f, err := os.Open(*inPath)
		if err != nil {
			panic(err)
		}
		got, err := importCubeJSONL(f, database)
		_ = f.Close()
		if err != nil {
			panic(err)
		}
		fmt.Printf("imported cube trainer positions: inserted=%d skipped=%d\n", got.inserted, got.skipped)
	}
}

// cubeSeed is one cube-trainer candidate. Dice are always 00: the cube
// decision is before the roll.
type cubeSeed struct {
	XGID   string
	Prompt string
}

func generateCubeBank(rng *rand.Rand, doubleWant, takeWant, maxAttempts int) ([]cubeSeed, int) {
	if doubleWant < 0 {
		doubleWant = 0
	}
	if takeWant < 0 {
		takeWant = 0
	}
	if maxAttempts < 0 {
		maxAttempts = 0
	}
	var out []cubeSeed
	seen := map[string]struct{}{}
	double, take, attempts := 0, 0, 0
	for (double < doubleWant || take < takeWant) && attempts < maxAttempts {
		attempts++
		b := randomCubeStart()
		for ply := 0; ply < 180 && b.Winner() == bg.None && (double < doubleWant || take < takeWant); ply++ {
			if !cubeRolled(b) {
				if canOfferCubeSeed(b) && keepCubePosition(b) {
					snap := b
					snap.Dice = [2]int8{}
					snap.Remaining = nil
					xgid := bg.EncodeXGID(&snap)
					if double < doubleWant {
						if addCubeSeed(&out, seen, xgid, db.CubePromptDouble) {
							double++
						}
					}
					if take < takeWant {
						if addCubeSeed(&out, seen, xgid, db.CubePromptTake) {
							take++
						}
					}
				}
				if applyCubeDecision(&b) {
					break
				}
				b.SetDice(int8(rng.IntN(6)+1), int8(rng.IntN(6)+1))
			}
			moves := b.LegalMoves()
			if len(moves) == 0 || (len(moves) == 1 && len(moves[0].Plays) == 0) {
				b.Dice = [2]int8{}
				b.Turn = b.Turn.Opp()
				continue
			}
			b.ApplyMoveForced(moves[rng.IntN(len(moves))])
			b.Dice = [2]int8{}
			b.Turn = b.Turn.Opp()
		}
	}
	return out, attempts
}

func addCubeSeed(out *[]cubeSeed, seen map[string]struct{}, xgid, prompt string) bool {
	k := xgid + "\x00" + prompt
	if _, ok := seen[k]; ok {
		return false
	}
	seen[k] = struct{}{}
	*out = append(*out, cubeSeed{XGID: xgid, Prompt: prompt})
	return true
}

func randomCubeStart() bg.Board {
	b := bg.NewStartingBoard()
	b.Turn = bg.White
	return b
}

func cubeRolled(b bg.Board) bool {
	return b.Dice[0] != 0 || b.Dice[1] != 0 || len(b.Remaining) != 0
}

func cubeValue(b bg.Board) int8 {
	if b.CubeValue < 1 {
		return 1
	}
	return b.CubeValue
}

func holdsCube(b bg.Board) bool {
	switch b.CubeOwner {
	case bg.CubeCentre:
		return b.Turn == bg.White || b.Turn == bg.Black
	case bg.CubeWhite:
		return b.Turn == bg.White
	case bg.CubeBlack:
		return b.Turn == bg.Black
	default:
		return false
	}
}

func canOfferCubeSeed(b bg.Board) bool {
	if b.Crawford || cubeRolled(b) || cubeValue(b) >= bg.CubeMax {
		return false
	}
	return holdsCube(b)
}

// keepCubePosition keeps contact and two-sided races. A one-sided bear-off
// is cube trivia, the same filter seedquiz uses for checker plays.
func keepCubePosition(b bg.Board) bool {
	if b.Winner() != bg.None {
		return false
	}
	if bg.HasContact(&b) {
		return true
	}
	return b.CanBearOff(bg.White) == b.CanBearOff(bg.Black)
}

func applyCubeDecision(b *bg.Board) bool {
	if !canOfferCubeSeed(*b) {
		return false
	}
	d := bg.EvaluateCube(b)
	if d.Action != bg.ActionDoubleTake && d.Action != bg.ActionDoublePass {
		return false
	}
	if err := b.OfferDouble(b.Turn, bg.None); err != nil {
		return false
	}
	if d.Action == bg.ActionDoublePass {
		return true
	}
	_ = b.TakeDouble(b.Turn)
	return false
}

func dumpCubeSample(seeds []cubeSeed) {
	n := 8
	if n > len(seeds) {
		n = len(seeds)
	}
	fmt.Printf("sample:\n")
	for _, row := range seeds[:n] {
		fmt.Printf("  %s %s\n", row.Prompt, row.XGID)
	}
}

type cubeImportRow struct {
	XGID   string `json:"xgid"`
	Prompt string `json:"prompt"`
}

type cubeImportResult struct {
	inserted int
	skipped  int
}

func importCubeJSONL(r io.Reader, database *db.DB) (cubeImportResult, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	var out cubeImportResult
	lineNo := 0
	for sc.Scan() {
		lineNo++
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		row, err := parseCubeImportLine(line)
		if err != nil {
			return out, fmt.Errorf("line %d: %w", lineNo, err)
		}
		if err := validateCubeImport(row); err != nil {
			return out, fmt.Errorf("line %d: %w", lineNo, err)
		}
		existing, err := database.ActiveQuizCubePosition(row.XGID, row.Prompt)
		if err != nil {
			return out, fmt.Errorf("line %d: %w", lineNo, err)
		}
		if existing != nil {
			out.skipped++
			continue
		}
		if err := database.AddQuizCubePosition(row.XGID, row.Prompt); err != nil {
			return out, fmt.Errorf("line %d: %w", lineNo, err)
		}
		out.inserted++
	}
	if err := sc.Err(); err != nil {
		return out, err
	}
	return out, nil
}

func parseCubeImportLine(line string) (cubeSeed, error) {
	var raw cubeImportRow
	if err := json.Unmarshal([]byte(line), &raw); err != nil {
		return cubeSeed{}, fmt.Errorf("invalid JSON: %w", err)
	}
	return cubeSeed{
		XGID:   strings.TrimSpace(raw.XGID),
		Prompt: strings.ToLower(strings.TrimSpace(raw.Prompt)),
	}, nil
}

func validateCubeImport(row cubeSeed) error {
	if row.XGID == "" {
		return fmt.Errorf("missing xgid")
	}
	if row.Prompt != db.CubePromptDouble && row.Prompt != db.CubePromptTake {
		return fmt.Errorf("invalid cube prompt %q: want double or take", row.Prompt)
	}
	board, err := bg.ParseXGID(row.XGID)
	if err != nil {
		return fmt.Errorf("illegal XGID: %w", err)
	}
	if board.Dice[0] != 0 || board.Dice[1] != 0 || len(board.Remaining) != 0 {
		return fmt.Errorf("cube quiz is pre-roll only")
	}
	return nil
}
