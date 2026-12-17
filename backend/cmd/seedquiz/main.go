// seedquiz builds an initial ranked-quiz bank from legal deterministic
// self-play. It is intentionally reproducible: the same seed produces the
// same candidate set. Later, researched/imported positions can be added with
// the same database API without changing the ranked-quiz route.
package main

import (
	"flag"
	"fmt"
	"math/rand/v2"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/quizindex"
)

func main() {
	dbPath := flag.String("db", "", "SQLite database path (default: PIP_DB or ~/.pip/pip.db)")
	coreWant := flag.Int("core", 500, "number of core positions to add")
	advancedWant := flag.Int("advanced", 500, "number of advanced positions to add")
	seed := flag.Uint64("seed", 20261114, "deterministic generation seed")
	purgeNonWhite := flag.Bool("purge-nonwhite", false, "remove existing ranked positions where Black is to move")
	classify := flag.Bool("classify", false, "tag new seedquiz rows with a game-plan family")
	classifyExisting := flag.Bool("classify-existing", false, "retag empty seedquiz rows; never overwrite a non-empty family")
	flag.Parse()

	database, err := db.Open(*dbPath)
	if err != nil {
		panic(err)
	}
	defer database.Close()
	if *purgeNonWhite {
		if err := database.DeleteNonWhiteQuizPositions(); err != nil {
			panic(err)
		}
	}

	// The known opening lessons are safe, human-readable core material.
	for _, dice := range [][2]int{{2, 1}, {3, 1}, {3, 2}, {4, 1}, {4, 2}, {4, 3}, {5, 1}, {5, 2}, {5, 3}, {5, 4}, {6, 1}, {6, 2}, {6, 3}, {6, 4}, {6, 5}} {
		b := bg.NewStartingBoard()
		b.Turn = bg.White
		b.SetDice(int8(dice[0]), int8(dice[1]))
		if err := database.AddCuratedQuizPosition(bg.EncodeXGID(&b), dice, "core"); err != nil {
			panic(err)
		}
	}

	rng := rand.New(rand.NewPCG(*seed, *seed^0x9e3779b97f4a7c15))
	seeds, attempts := generateQuizBank(rng, *coreWant, *advancedWant, 200000)
	core, advanced := 0, 0
	for _, row := range seeds {
		if err := database.AddCuratedQuizPosition(row.XGID, row.Dice, row.Tier); err != nil {
			panic(err)
		}
		if row.Tier == "core" {
			core++
		} else {
			advanced++
		}
	}

	fmt.Printf("seeded ranked quiz bank: core=%d advanced=%d attempts=%d\n", core, advanced, attempts)
	dumpQuizSample(seeds)
	if *classify || *classifyExisting {
		tagged, err := classifyEmptySeedquiz(database)
		if err != nil {
			panic(err)
		}
		hist, err := bankFamilyHistogram(database)
		if err != nil {
			panic(err)
		}
		fmt.Printf("classified %d empty seedquiz rows\n", tagged)
		fmt.Println(formatFamilyHistogram(hist))
	}
	if core < *coreWant || advanced < *advancedWant {
		panic("generation limit reached before requested bank size")
	}
}

// quizSeed is one ranked-bank candidate. Only White-to-move positions are
// included, so a Black ply is neither stored nor counted toward the targets.
type quizSeed struct {
	XGID string
	Dice [2]int
	Tier string
}

func generateQuizBank(rng *rand.Rand, coreWant, advancedWant, maxAttempts int) ([]quizSeed, int) {
	if coreWant < 0 {
		coreWant = 0
	}
	if advancedWant < 0 {
		advancedWant = 0
	}
	if maxAttempts < 0 {
		maxAttempts = 0
	}
	var out []quizSeed
	core, advanced, attempts := 0, 0, 0
	for (core < coreWant || advanced < advancedWant) && attempts < maxAttempts {
		attempts++
		b := randomPosition(rng)
		for ply := 0; ply < 180 && b.Winner() == bg.None && (core < coreWant || advanced < advancedWant); ply++ {
			if b.Dice[0] == 0 {
				b.SetDice(int8(rng.IntN(6)+1), int8(rng.IntN(6)+1))
			}
			moves := b.LegalMoves()
			// Black is on roll after White moves. Play the ply so the game
			// continues, but do not store it or count it.
			if b.Turn == bg.White {
				if tier := quizSeedTier(b, core < coreWant, advanced < advancedWant); tier != "" {
					dice := [2]int{int(b.Dice[0]), int(b.Dice[1])}
					snap := b
					out = append(out, quizSeed{XGID: bg.EncodeXGID(&snap), Dice: dice, Tier: tier})
					if tier == "core" {
						core++
					} else {
						advanced++
					}
				}
			}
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

// quizSeedTier is core when the second-best play is at least 0.04 worse, and
// advanced when the gap is smaller but still a real choice. Anything else,
// including a single legal play, a one-sided bear-off, or two plays that do
// not differ, is not a quiz position. Researched imports are a later ticket.
func quizSeedTier(b bg.Board, wantCore, wantAdvanced bool) string {
	if !keepQuizPosition(b) {
		return ""
	}
	ranked := bg.RankedStaticMoves(b)
	if len(ranked) < 2 || ranked[1].Loss == 0 {
		return ""
	}
	gap := ranked[1].Loss
	switch {
	case gap >= 0.04 && wantCore:
		return "core"
	case gap >= 0.005 && gap < 0.04 && wantAdvanced:
		return "advanced"
	default:
		return ""
	}
}

// keepQuizPosition keeps contact and two-sided races. A one-sided bear-off
// (only one player is taking men off, no contact left) is bear-off trivia.
func keepQuizPosition(b bg.Board) bool {
	if b.Winner() != bg.None {
		return false
	}
	if bg.HasContact(&b) {
		return true
	}
	return b.CanBearOff(bg.White) == b.CanBearOff(bg.Black)
}

func dumpQuizSample(seeds []quizSeed) {
	n := 8
	if n > len(seeds) {
		n = len(seeds)
	}
	fmt.Printf("sample:\n")
	for _, row := range seeds[:n] {
		fmt.Printf("  %s %d-%d %s\n", row.Tier, row.Dice[0], row.Dice[1], row.XGID)
	}
}

func randomPosition(rng *rand.Rand) bg.Board {
	b := bg.NewStartingBoard()
	// The product always presents the human as White.
	b.Turn = bg.White
	b.SetDice(int8(rng.IntN(6)+1), int8(rng.IntN(6)+1))
	return b
}

// classifyEmptySeedquiz tags source=seedquiz rows whose family is still empty.
// Non-empty families and non-seedquiz sources are left untouched.
func classifyEmptySeedquiz(database *db.DB) (int, error) {
	rows, err := database.ListQuizPositions(db.QuizPositionFilter{
		Source:          db.QuizSourceSeed,
		IncludeInactive: true,
	})
	if err != nil {
		return 0, err
	}
	tagged := 0
	for _, row := range rows {
		if row.Family != "" {
			continue
		}
		board, err := bg.DecodeXGID(row.XGID)
		if err != nil {
			return tagged, err
		}
		family := quizindex.ClassifyFamily(board)
		if family == "" {
			continue
		}
		if err := database.SetQuizPositionFamily(row.XGID, row.Dice, family); err != nil {
			return tagged, err
		}
		tagged++
	}
	return tagged, nil
}

func bankFamilyHistogram(database *db.DB) (map[string]int, error) {
	rows, err := database.ListQuizPositions(db.QuizPositionFilter{IncludeInactive: true})
	if err != nil {
		return nil, err
	}
	hist := make(map[string]int, len(db.QuizFamilyNames)+1)
	for _, row := range rows {
		hist[row.Family]++
	}
	return hist, nil
}

func formatFamilyHistogram(hist map[string]int) string {
	out := "family"
	for _, name := range db.QuizFamilyNames {
		out += fmt.Sprintf(" %s=%d", name, hist[name])
	}
	return out + fmt.Sprintf(" untagged=%d", hist[""])
}
