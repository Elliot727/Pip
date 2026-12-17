package main

import (
	"flag"
	"io"
	"strings"
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
)

func parseCalib(t *testing.T, args ...string) (*calibFlags, error) {
	t.Helper()
	fs := flag.NewFlagSet("calibrate", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	c := registerCalibFlags(fs)
	if err := fs.Parse(args); err != nil {
		return c, err
	}
	return c, finalizeCalib(c)
}

func TestCalibFlagsDefaultCubelessMoney(t *testing.T) {
	c, err := parseCalib(t)
	if err != nil {
		t.Fatal(err)
	}
	if c.Cube || c.MatchLength != 0 || c.N != 150 || !c.Rollout {
		t.Fatalf("%+v, want cubeless money n=150 rollout", c)
	}
	if rulesLine(c) != "cubeless money (default priors)" {
		t.Fatalf("rules %q", rulesLine(c))
	}
}

func TestCalibFlagsCube(t *testing.T) {
	c, err := parseCalib(t, "-cube")
	if err != nil {
		t.Fatal(err)
	}
	if !c.Cube || c.MatchLength != 0 {
		t.Fatalf("%+v", c)
	}
	if !strings.Contains(rulesLine(c), "cubeful money") {
		t.Fatalf("rules %q", rulesLine(c))
	}
}

func TestCalibFlagsMatch7(t *testing.T) {
	c, err := parseCalib(t, "-match", "7")
	if err != nil {
		t.Fatal(err)
	}
	if c.MatchLength != 7 {
		t.Fatalf("match %d", c.MatchLength)
	}
	if !strings.Contains(rulesLine(c), "7-pt Crawford") {
		t.Fatalf("rules %q", rulesLine(c))
	}
}

func TestCalibFlagsMatchRejected(t *testing.T) {
	if _, err := parseCalib(t, "-match=-1"); err == nil {
		t.Fatal("negative match accepted")
	}
	if _, err := parseCalib(t, "-match", "26"); err == nil {
		t.Fatal("match above MET accepted")
	}
	c, err := parseCalib(t, "-match", "25")
	if err != nil || c.MatchLength != bg.MaxMatchLength {
		t.Fatalf("max match: %+v %v", c, err)
	}
}

func TestCalibFlagsWritePriorsDumpOnly(t *testing.T) {
	c, err := parseCalib(t, "-write-priors", "ladder_calibrated.json")
	if err != nil {
		t.Fatal(err)
	}
	if c.WritePriors != "ladder_calibrated.json" {
		t.Fatalf("path %q", c.WritePriors)
	}
	if !dumpPriorsOnly(c) {
		t.Fatal("write-priors alone should dump without playing")
	}
	run, err := parseCalib(t, "-reset", "-write-priors", "out.json")
	if err != nil {
		t.Fatal(err)
	}
	if dumpPriorsOnly(run) {
		t.Fatal("-reset -write-priors should still calibrate")
	}
}

func TestCalibFlagsQuickOverrides(t *testing.T) {
	c, err := parseCalib(t, "-quick", "-n", "200", "-rollout")
	if err != nil {
		t.Fatal(err)
	}
	if c.N != 40 || c.Rollout || !c.Light {
		t.Fatalf("quick %+v", c)
	}
}
