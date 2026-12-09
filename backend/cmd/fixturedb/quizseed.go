package main

import (
	"math/rand/v2"

	"github.com/Elliot727/pip-backend/internal/bg"
)

func quizRNG(seed uint64) *rand.Rand {
	return rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
}

// quizSeed is one ranked-bank candidate. Copied from cmd/seedquiz so
// fixturedb can reuse the same generation without editing that command.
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

func keepQuizPosition(b bg.Board) bool {
	if b.Winner() != bg.None {
		return false
	}
	if bg.HasContact(&b) {
		return true
	}
	return b.CanBearOff(bg.White) == b.CanBearOff(bg.Black)
}

func randomPosition(rng *rand.Rand) bg.Board {
	b := bg.NewStartingBoard()
	b.Turn = bg.White
	b.SetDice(int8(rng.IntN(6)+1), int8(rng.IntN(6)+1))
	return b
}
