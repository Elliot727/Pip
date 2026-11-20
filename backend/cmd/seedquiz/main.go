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
)

func main() {
	dbPath := flag.String("db", "", "SQLite database path (default: PIP_DB or ~/.pip/pip.db)")
	coreWant := flag.Int("core", 500, "number of core positions to add")
	advancedWant := flag.Int("advanced", 500, "number of advanced positions to add")
	seed := flag.Uint64("seed", 20261114, "deterministic generation seed")
	purgeNonWhite := flag.Bool("purge-nonwhite", false, "remove existing ranked positions where Black is to move")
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
	core, advanced, attempts := 0, 0, 0
	for (core < *coreWant || advanced < *advancedWant) && attempts < 200000 {
		attempts++
		b := randomPosition(rng)
		for ply := 0; ply < 180 && b.Winner() == bg.None; ply++ {
			if b.Dice[0] == 0 {
				b.SetDice(int8(rng.IntN(6)+1), int8(rng.IntN(6)+1))
			}
			moves := b.LegalMoves()
			ranked := bg.RankedStaticMoves(b)
			if len(ranked) >= 2 {
				gap := ranked[1].Loss
				tier := ""
				switch {
				case gap >= 0.04 && core < *coreWant:
					tier = "core"
				case gap >= 0.005 && gap < 0.04 && advanced < *advancedWant:
					tier = "advanced"
				}
				if tier != "" {
					dice := [2]int{int(b.Dice[0]), int(b.Dice[1])}
					if err := database.AddCuratedQuizPosition(bg.EncodeXGID(&b), dice, tier); err != nil {
						panic(err)
					}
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

	fmt.Printf("seeded ranked quiz bank: core=%d advanced=%d attempts=%d\n", core, advanced, attempts)
	if core < *coreWant || advanced < *advancedWant {
		panic("generation limit reached before requested bank size")
	}
}

func randomPosition(rng *rand.Rand) bg.Board {
	b := bg.NewStartingBoard()
	// The product always presents the human as White.
	b.Turn = bg.White
	b.SetDice(int8(rng.IntN(6)+1), int8(rng.IntN(6)+1))
	return b
}
