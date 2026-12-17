// botbench plays mirrored bot-vs-bot money games and reports points per game
// with a standard error and 95% CI. It does not touch the database.
//
//	go run ./cmd/botbench -a random -b basic -games 200 -seed 1 -json
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"runtime"
	"sync"
	"time"

	"github.com/Elliot727/pip-backend/internal/bg"
)

type config struct {
	A      string
	B      string
	Games  int
	Seed   uint64
	Cube   bool
	JSON   bool
	J      int
	StyleA string
	StyleB string
	Match  int
}

type report struct {
	A         string             `json:"a"`
	B         string             `json:"b"`
	Games     int                `json:"games"`
	PPG       float64            `json:"ppg"`
	SE        float64            `json:"se"`
	CI95      [2]float64         `json:"ci95"`
	WinPct    float64            `json:"winPct"`
	GammonPct float64            `json:"gammonPct"`
	MsPerMove map[string]float64 `json:"msPerMove"`
}

type gameOut struct {
	netA    float64
	aWon    bool
	gammonA bool
	gammonB bool
	aMoveNs int64
	bMoveNs int64
	aMoves  int
	bMoves  int
}

func main() {
	cfg := config{}
	flag.StringVar(&cfg.A, "a", "ply2-full", "bot A ladder id")
	flag.StringVar(&cfg.B, "b", "ply1-plus", "bot B ladder id")
	flag.IntVar(&cfg.Games, "games", 1000, "mirrored dice seeds (each played twice, sides swapped)")
	flag.Uint64Var(&cfg.Seed, "seed", 1, "base dice seed")
	flag.BoolVar(&cfg.Cube, "cube", false, "allow doubling")
	flag.BoolVar(&cfg.JSON, "json", false, "print JSON")
	flag.IntVar(&cfg.J, "j", 0, "parallel workers (0 = NumCPU)")
	flag.StringVar(&cfg.StyleA, "style-a", "", "eval mix for A (standard, prime, race, contact)")
	flag.StringVar(&cfg.StyleB, "style-b", "", "eval mix for B (standard, prime, race, contact)")
	flag.IntVar(&cfg.Match, "match", 0, "match length (0 = money; 7 = Crawford)")
	flag.Parse()
	rep, err := run(cfg)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if cfg.JSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(rep); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	cube := cfg.Cube || cfg.Match > 0
	fmt.Printf("%s vs %s  games=%d  seed=%d  cube=%v  match=%d  j=%d\n",
		rep.A, rep.B, rep.Games, cfg.Seed, cube, cfg.Match, workers(cfg.J))
	if cfg.StyleA != "" || cfg.StyleB != "" {
		fmt.Printf("style a=%s  b=%s\n", orStandard(cfg.StyleA), orStandard(cfg.StyleB))
	}
	fmt.Printf("ppg %.4f  se %.4f  95%% CI [%.4f, %.4f]\n",
		rep.PPG, rep.SE, rep.CI95[0], rep.CI95[1])
	fmt.Printf("win %.1f%%  gammon %.1f%%\n", rep.WinPct, rep.GammonPct)
	fmt.Printf("ms/move  a=%.3f  b=%.3f\n", rep.MsPerMove["a"], rep.MsPerMove["b"])
}

func orStandard(s string) string {
	if s == "" {
		return "standard"
	}
	return s
}

func workers(j int) int {
	if j > 0 {
		return j
	}
	n := runtime.NumCPU()
	if n < 1 {
		return 1
	}
	return n
}

func run(cfg config) (report, error) {
	if cfg.Games < 1 {
		return report{}, fmt.Errorf("-games must be at least 1")
	}
	if err := bg.ValidMatchLength(cfg.Match); err != nil {
		return report{}, err
	}
	diffA, err := bg.ParseDifficulty(cfg.A)
	if err != nil {
		return report{}, err
	}
	diffB, err := bg.ParseDifficulty(cfg.B)
	if err != nil {
		return report{}, err
	}
	styleA, err := bg.ParseStyle(cfg.StyleA)
	if err != nil {
		return report{}, err
	}
	styleB, err := bg.ParseStyle(cfg.StyleB)
	if err != nil {
		return report{}, err
	}
	n := cfg.Games
	j := workers(cfg.J)

	prevPar := bg.ParallelSearch()
	bg.SetParallelSearch(false)
	defer bg.SetParallelSearch(prevPar)

	botA := bg.Bot{Diff: diffA, Style: styleA}
	botB := bg.Bot{Diff: diffB, Style: styleB}
	pairNet := make([]float64, n)
	outs := make([][2]gameOut, n)
	useCube := cfg.Cube || cfg.Match > 0

	jobs := make(chan int)
	var wg sync.WaitGroup
	wg.Add(j)
	for w := 0; w < j; w++ {
		go func() {
			defer wg.Done()
			for i := range jobs {
				diceSeed := cfg.Seed + uint64(i)
				botSeed := diceSeed ^ 0xa0761d6478bd642f
				wAB := playSeed(botA, botB, diceSeed, botSeed, useCube, cfg.Match)
				bAB := playSeed(botB, botA, diceSeed, botSeed, useCube, cfg.Match)
				aAsBlack := gameOut{
					netA:    -bAB.netA,
					aWon:    bAB.netA < 0,
					gammonA: bAB.gammonB,
					aMoveNs: bAB.bMoveNs,
					bMoveNs: bAB.aMoveNs,
					aMoves:  bAB.bMoves,
					bMoves:  bAB.aMoves,
				}
				outs[i] = [2]gameOut{wAB, aAsBlack}
				pairNet[i] = (wAB.netA + aAsBlack.netA) / 2
			}
		}()
	}
	for i := 0; i < n; i++ {
		jobs <- i
	}
	close(jobs)
	wg.Wait()

	var sum float64
	var aWins, aGammons int
	var aNs, bNs int64
	var aMoves, bMoves int
	for i := 0; i < n; i++ {
		sum += pairNet[i]
		for _, g := range outs[i] {
			if g.aWon {
				aWins++
			}
			if g.gammonA {
				aGammons++
			}
			aNs += g.aMoveNs
			bNs += g.bMoveNs
			aMoves += g.aMoves
			bMoves += g.bMoves
		}
	}
	ppg := sum / float64(n)
	var ss float64
	for i := 0; i < n; i++ {
		d := pairNet[i] - ppg
		ss += d * d
	}
	se := 0.0
	if n > 1 {
		se = math.Sqrt(ss/float64(n-1)) / math.Sqrt(float64(n))
	}
	z := 1.96
	total := float64(2 * n)
	msA, msB := 0.0, 0.0
	if aMoves > 0 {
		msA = float64(aNs) / float64(aMoves) / 1e6
	}
	if bMoves > 0 {
		msB = float64(bNs) / float64(bMoves) / 1e6
	}
	return report{
		A:         diffA.String(),
		B:         diffB.String(),
		Games:     n,
		PPG:       ppg,
		SE:        se,
		CI95:      [2]float64{ppg - z*se, ppg + z*se},
		WinPct:    100 * float64(aWins) / total,
		GammonPct: 100 * float64(aGammons) / total,
		MsPerMove: map[string]float64{"a": msA, "b": msB},
	}, nil
}

func playSeed(white, black bg.Bot, diceSeed, botSeed uint64, useCube bool, matchLen int) gameOut {
	diceRNG := rand.New(rand.NewPCG(diceSeed, diceSeed^0x9e3779b97f4a7c15))
	botRNG := rand.New(rand.NewPCG(botSeed, botSeed^0xd1b54a32d192ed03))
	if matchLen <= 0 {
		return playGame(white, black, diceRNG, botRNG, useCube, 0, 0, 0, false)
	}
	var sw, sb int
	crawford, post := bg.CrawfordNow(matchLen, 0, 0, false), false
	acc := gameOut{}
	for sw < matchLen && sb < matchLen {
		g := playGame(white, black, diceRNG, botRNG, true, matchLen, sw, sb, crawford)
		acc.aMoveNs += g.aMoveNs
		acc.bMoveNs += g.bMoveNs
		acc.aMoves += g.aMoves
		acc.bMoves += g.bMoves
		if g.gammonA {
			acc.gammonA = true
		}
		if g.gammonB {
			acc.gammonB = true
		}
		if g.netA > 0 {
			sw += int(g.netA)
		} else {
			sb += int(-g.netA)
		}
		if crawford || post {
			crawford, post = false, true
		} else {
			crawford = bg.CrawfordNow(matchLen, sw, sb, false)
			post = false
		}
	}
	acc.netA = float64(sw - sb)
	acc.aWon = sw > sb
	return acc
}

func playGame(white, black bg.Bot, diceRNG, botRNG *rand.Rand, useCube bool, matchLen, scoreW, scoreB int, crawford bool) gameOut {
	roll := func() int8 { return int8(diceRNG.IntN(6) + 1) }

	b := bg.NewStartingBoard()
	b.MatchLength = matchLen
	b.ScoreWhite = scoreW
	b.ScoreBlack = scoreB
	b.Crawford = crawford
	var dW, dB int8
	for {
		dW, dB = roll(), roll()
		if dW != dB {
			break
		}
	}
	if dW > dB {
		b.Turn = bg.White
		b.SetDice(dW, dB)
	} else {
		b.Turn = bg.Black
		b.SetDice(dB, dW)
	}

	var whiteNs, blackNs int64
	var whiteMoves, blackMoves int
	const maxPlies = 400
	for ply := 0; ply < maxPlies; ply++ {
		if w := b.Winner(); w != bg.None {
			return finish(w, &b, useCube, whiteNs, blackNs, whiteMoves, blackMoves)
		}
		if len(b.Remaining) == 0 {
			if useCube {
				if out, ok := maybeCube(&b, whiteNs, blackNs, whiteMoves, blackMoves); ok {
					return out
				}
			}
			b.SetDice(roll(), roll())
		}
		moves := b.LegalMoves()
		if len(moves) == 0 || (len(moves) == 1 && len(moves[0].Plays) == 0) {
			b.Remaining = nil
			b.Turn = b.Turn.Opp()
			continue
		}
		bot := white
		if b.Turn == bg.Black {
			bot = black
		}
		t0 := time.Now()
		m := chooseMove(bot, b, botRNG, moves)
		dt := time.Since(t0).Nanoseconds()
		if b.Turn == bg.White {
			whiteNs += dt
			whiteMoves++
		} else {
			blackNs += dt
			blackMoves++
		}
		if len(m.Plays) == 0 {
			b.Remaining = nil
			b.Turn = b.Turn.Opp()
			continue
		}
		b.ApplyMoveForced(m)
		if w := b.Winner(); w != bg.None {
			return finish(w, &b, useCube, whiteNs, blackNs, whiteMoves, blackMoves)
		}
		b.Turn = b.Turn.Opp()
	}
	w := bg.White
	if b.PipCount(bg.White) > b.PipCount(bg.Black) {
		w = bg.Black
	}
	return finish(w, &b, useCube, whiteNs, blackNs, whiteMoves, blackMoves)
}

func chooseMove(bot bg.Bot, b bg.Board, rng *rand.Rand, moves []bg.Move) bg.Move {
	if bot.Diff == bg.DiffRandom {
		if len(moves) == 0 {
			return bg.Move{}
		}
		return moves[rng.IntN(len(moves))]
	}
	return bot.Choose(b)
}

func maybeCube(b *bg.Board, whiteNs, blackNs int64, whiteMoves, blackMoves int) (gameOut, bool) {
	d := bg.EvaluateCube(b)
	if d.Action != bg.ActionDoubleTake && d.Action != bg.ActionDoublePass {
		return gameOut{}, false
	}
	offeredBy := b.Turn
	if err := b.OfferDouble(offeredBy, bg.None); err != nil {
		return gameOut{}, false
	}
	if d.Action == bg.ActionDoublePass {
		w, pts, err := b.DropResult(offeredBy)
		if err != nil {
			return gameOut{}, false
		}
		return scoreDrop(w, pts, whiteNs, blackNs, whiteMoves, blackMoves), true
	}
	if err := b.TakeDouble(offeredBy); err != nil {
		return gameOut{}, false
	}
	return gameOut{}, false
}

func finish(winner bg.Color, b *bg.Board, cubefulMoney bool, whiteNs, blackNs int64, whiteMoves, blackMoves int) gameOut {
	pts := b.MatchPoints(winner)
	if cubefulMoney && b.MatchLength <= 0 {
		pts = b.MoneyPoints(winner)
	}
	if pts == 0 {
		pts = 1
	}
	gammon := b.Off(winner) >= 15 && b.Off(winner.Opp()) == 0
	out := gameOut{
		aMoveNs: whiteNs,
		bMoveNs: blackNs,
		aMoves:  whiteMoves,
		bMoves:  blackMoves,
	}
	if winner == bg.White {
		out.netA = float64(pts)
		out.aWon = true
		out.gammonA = gammon
	} else {
		out.netA = -float64(pts)
		out.gammonB = gammon
	}
	return out
}

func scoreDrop(winner bg.Color, pts int, whiteNs, blackNs int64, whiteMoves, blackMoves int) gameOut {
	out := gameOut{
		aMoveNs: whiteNs,
		bMoveNs: blackNs,
		aMoves:  whiteMoves,
		bMoves:  blackMoves,
	}
	if pts == 0 {
		pts = 1
	}
	if winner == bg.White {
		out.netA = float64(pts)
		out.aWon = true
	} else {
		out.netA = -float64(pts)
	}
	return out
}
