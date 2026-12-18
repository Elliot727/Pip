package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/Elliot727/pip-backend/internal/bg"
)

type calibFlags struct {
	N           int
	Workers     int
	LogEvery    int
	MatchLength int
	Rollout     bool
	Reset       bool
	ResetAll    bool
	Quick       bool
	Light       bool
	Cube        bool
	DB          string
	WritePriors string
}

func registerCalibFlags(fs *flag.FlagSet) *calibFlags {
	c := &calibFlags{}
	fs.IntVar(&c.N, "n", 150, "scale for explicit ladder table (150=1×; 2W↔2F=700, 3-ply/4-ply extra pairs, …)")
	fs.BoolVar(&c.Rollout, "rollout", true, "include bots 10–14 (rollout and 3/4-ply); default true")
	fs.IntVar(&c.Workers, "workers", 0, "parallel match workers (0 = GOMAXPROCS)")
	fs.BoolVar(&c.Reset, "reset", false, "reseed bot ratings to priors before calibrating")
	fs.BoolVar(&c.ResetAll, "reset-all", false, "reset bots+you and wipe pair_stats")
	fs.BoolVar(&c.Quick, "quick", false, "smoke: n=40, no rollout, light search")
	fs.BoolVar(&c.Light, "light", false, "weaker beams/MC (faster, not full strength)")
	fs.IntVar(&c.LogEvery, "log-every", 0, "log 1/N matches to rating_match (0=none)")
	fs.StringVar(&c.DB, "url", os.Getenv("DATABASE_URL"), "PostgreSQL URL (DATABASE_URL)")
	fs.BoolVar(&c.Cube, "cube", false, "cubeful money (Jacoby on, beavers off); implied by -match")
	fs.IntVar(&c.MatchLength, "match", 0, "Crawford match length (0=cubeless money, 7=live 7-pt)")
	fs.StringVar(&c.WritePriors, "write-priors", "", "write bot ratings JSON (current DB unless -reset/-quick also run)")
	return c
}

func dumpPriorsOnly(c *calibFlags) bool {
	return c.WritePriors != "" && !c.Reset && !c.ResetAll && !c.Quick
}

func finalizeCalib(c *calibFlags) error {
	if c.Quick {
		c.N = 40
		c.Rollout = false
		c.Light = true
	}
	if c.MatchLength < 0 || c.MatchLength > bg.MaxMatchLength {
		return fmt.Errorf("match must be 0 or 1–%d", bg.MaxMatchLength)
	}
	return nil
}

func rulesLine(c *calibFlags) string {
	if c.MatchLength > 0 {
		return fmt.Sprintf("%d-pt Crawford match (cube except Crawford)", c.MatchLength)
	}
	if c.Cube {
		return "cubeful money (Jacoby on, beavers off)"
	}
	return "cubeless money (default priors)"
}
