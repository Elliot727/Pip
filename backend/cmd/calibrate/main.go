// calibrate runs bot-vs-bot Glicko-2 rating matches into ~/.pip/pip.db
//
// Usage:
//
//	go run ./cmd/calibrate -reset -n 100 -rollout -workers 8
//	go run ./cmd/calibrate -n 200 -rollout          # more 2-ply/rollout games
//	go run ./cmd/calibrate -quick                   # smoke, light search
//	go run ./cmd/calibrate -light -n 50 -rollout    # weak beams (debug only)
//	go run ./cmd/calibrate -cube -reset -n 100      # cubeful money
//	go run ./cmd/calibrate -match 7 -reset -n 100   # 7-pt Crawford
//	go run ./cmd/calibrate -write-priors file.json  # export current bot ratings
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/rating"
)

func main() {
	cfg := registerCalibFlags(flag.CommandLine)
	flag.Parse()
	if err := finalizeCalib(cfg); err != nil {
		log.Fatal(err)
	}

	database, err := db.Open(cfg.DB)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer database.Close()

	if dumpPriorsOnly(cfg) {
		if err := rating.ExportLadderPriors(database, cfg.WritePriors, rulesLine(cfg)); err != nil {
			log.Fatalf("write-priors: %v", err)
		}
		fmt.Printf("wrote %s\n", cfg.WritePriors)
		return
	}

	if !cfg.Reset && !cfg.ResetAll {
		n, err := rating.ApplyInactivity(database, time.Now())
		if err != nil {
			log.Fatalf("glicko inactivity: %v", err)
		}
		if n > 0 {
			fmt.Printf("glicko inactivity: aged %d idle rating(s)\n", n)
		}
	}

	planned := rating.PlanGames(cfg.N, cfg.Rollout)
	fmt.Println("PIP bot ladder calibration (Glicko-2)")
	fmt.Printf("  db:      %s\n", pathOf(cfg.DB))
	fmt.Printf("  plan:    %s\n", rating.DescribeGamesPerPair(cfg.N, cfg.Rollout))
	fmt.Printf("  games:   %d total matches scheduled\n", planned)
	fmt.Printf("  rules:   %s\n", rulesLine(cfg))
	fmt.Printf("  workers: %d (0→auto = all CPUs)\n", cfg.Workers)
	if cfg.Light {
		fmt.Printf("  strength: LIGHT (calib beams / fewer rollouts)\n")
	} else {
		fmt.Printf("  strength: FULL (same Choose() as live play vs you)\n")
	}
	fmt.Printf("  progress: stderr every finish + 3s heartbeats\n")
	fmt.Println()

	start := time.Now()
	res, err := rating.Calibrate(database, rating.CalibrateOpts{
		BaseGames:      cfg.N,
		IncludeRollout: cfg.Rollout,
		Workers:        cfg.Workers,
		ResetBots:      cfg.Reset,
		ResetAll:       cfg.ResetAll,
		LogEveryNth:    cfg.LogEvery,
		LightSearch:    cfg.Light,
		Cube:           cfg.Cube,
		MatchLength:    cfg.MatchLength,
		OnProgress:     rating.ProgressPrinter,
	})
	if err != nil {
		log.Fatalf("calibrate: %v", err)
	}

	fmt.Printf("\nDone: %d matches in %s (%.1f games/s)\n\n",
		res.GamesPlayed, res.Elapsed.Round(time.Millisecond),
		float64(res.GamesPlayed)/mathMax(res.Elapsed.Seconds(), 0.001))

	// Bot-only leaderboard (exclude human contamination)
	players := res.Ratings
	sort.Slice(players, func(i, j int) bool { return players[i].Rating > players[j].Rating })
	fmt.Printf("%-4s %-22s %6s %6s %5s %5s %5s %6s\n", "#", "Bot", "Elo", "RD", "G", "W", "L", "WR%")
	fmt.Println(strings.Repeat("─", 68))
	rank := 0
	var botGames, botWins int
	for _, p := range players {
		if p.Kind == "human" || p.ID == "human" {
			continue
		}
		rank++
		wr := 0.0
		if p.Games > 0 {
			wr = 100 * float64(p.Wins) / float64(p.Games)
		}
		botGames += p.Games
		botWins += p.Wins
		fmt.Printf("%-4d %-22s %6d %6.0f %5d %5d %5d %5.1f%%\n",
			rank, p.Name, p.Elo, p.RD, p.Games, p.Wins, p.Losses, wr)
	}
	// Sanity: sum(bot games) must equal 2 × matches (each match touches two bots)
	fmt.Printf("\nAccounting: matches=%d  sum(bot.games)=%d  expected=%d",
		res.GamesPlayed, botGames, res.GamesPlayed*2)
	if botGames != res.GamesPlayed*2 {
		fmt.Printf("  ⚠ MISMATCH")
	}
	fmt.Println()

	// H2H from THIS run only (not cumulative DB)
	pairs := res.PairsThisRun
	if len(pairs) == 0 {
		pairs, _ = database.ListPairStats(true)
	}
	if len(pairs) > 0 {
		fmt.Println("\nHead-to-head this run (by games):")
		pairSum := 0
		n := 12
		if len(pairs) < n {
			n = len(pairs)
		}
		for _, p := range pairs[:n] {
			pairSum += p.Games
			fmt.Printf("  %s vs %s: %d games  %d–%d (A win %.0f%%)\n",
				p.NameA, p.NameB, p.Games, p.AWins, p.BWins, p.AWinRate*100)
		}
		allSum := 0
		for _, p := range pairs {
			allSum += p.Games
		}
		fmt.Printf("  (sum all pairs=%d matches; must equal %d)\n", allSum, res.GamesPlayed)
		if allSum != res.GamesPlayed {
			fmt.Println("  ⚠ pair sum ≠ matches — pair_stats may include prior runs; use -reset")
		}
	}
	fmt.Printf("\nTotal wall time %s\n", time.Since(start).Round(time.Millisecond))

	if cfg.WritePriors != "" {
		if err := rating.ExportLadderPriors(database, cfg.WritePriors, rulesLine(cfg)); err != nil {
			log.Fatalf("write-priors: %v", err)
		}
		fmt.Printf("wrote %s\n", cfg.WritePriors)
	}
}

func mathMax(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

func pathOf(p string) string {
	if p != "" {
		return p
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "~/.pip/pip.db"
	}
	return home + "/.pip/pip.db"
}
