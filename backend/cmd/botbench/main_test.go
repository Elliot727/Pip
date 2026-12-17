package main

import (
	"encoding/json"
	"testing"
	"time"
)

func TestShortRandomVsBasicJSON(t *testing.T) {
	cfg := config{
		A:     "random",
		B:     "basic",
		Games: 4,
		Seed:  1,
		J:     1,
		JSON:  true,
	}
	start := time.Now()
	got, err := run(cfg)
	elapsed := time.Since(start)
	if err != nil {
		t.Fatal(err)
	}
	if elapsed > 2*time.Second {
		t.Fatalf("4 games took %s, want under 2s", elapsed)
	}
	raw, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	var parsed map[string]any
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"a", "b", "games", "ppg", "se", "ci95", "winPct", "gammonPct", "msPerMove"} {
		if _, ok := parsed[key]; !ok {
			t.Fatalf("JSON missing %q: %s", key, raw)
		}
	}
	if parsed["a"] != "random" || parsed["b"] != "basic" {
		t.Fatalf("bots %v vs %v", parsed["a"], parsed["b"])
	}
	if parsed["games"] != float64(4) {
		t.Fatalf("games %v, want 4", parsed["games"])
	}
	ci, ok := parsed["ci95"].([]any)
	if !ok || len(ci) != 2 {
		t.Fatalf("ci95 %v, want [lo, hi]", parsed["ci95"])
	}
	ms, ok := parsed["msPerMove"].(map[string]any)
	if !ok {
		t.Fatalf("msPerMove %v", parsed["msPerMove"])
	}
	if _, ok := ms["a"]; !ok {
		t.Fatalf("msPerMove missing a: %v", ms)
	}
	if _, ok := ms["b"]; !ok {
		t.Fatalf("msPerMove missing b: %v", ms)
	}

	cfg.J = 4
	again, err := run(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if got.A != again.A || got.B != again.B || got.Games != again.Games {
		t.Fatalf("bots/games changed with -j: %+v vs %+v", got, again)
	}
	if got.PPG != again.PPG || got.SE != again.SE || got.CI95 != again.CI95 {
		t.Fatalf("ppg/se/ci changed with -j: %+v vs %+v", got, again)
	}
	if got.WinPct != again.WinPct || got.GammonPct != again.GammonPct {
		t.Fatalf("win/gammon changed with -j: %+v vs %+v", got, again)
	}
}

func TestInvalidBot(t *testing.T) {
	_, err := run(config{A: "nope", B: "basic", Games: 1, Seed: 1, J: 1})
	if err == nil {
		t.Fatal("want error for unknown bot")
	}
}

func TestInvalidStyle(t *testing.T) {
	_, err := run(config{A: "random", B: "basic", Games: 1, Seed: 1, J: 1, StyleA: "blitz"})
	if err == nil {
		t.Fatal("want error for unknown style")
	}
}

func TestInvalidMatch(t *testing.T) {
	_, err := run(config{A: "random", B: "basic", Games: 1, Seed: 1, J: 1, Match: 26})
	if err == nil {
		t.Fatal("want error for matchLength 26")
	}
}

func TestStyleAndOnePointMatch(t *testing.T) {
	got, err := run(config{
		A:      "random",
		B:      "basic",
		Games:  2,
		Seed:   1,
		J:      1,
		StyleA: "prime",
		Match:  1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Games != 2 {
		t.Fatalf("games %d, want 2", got.Games)
	}
	if got.A != "random" || got.B != "basic" {
		t.Fatalf("bots %s vs %s", got.A, got.B)
	}
	if got.MsPerMove["a"] < 0 || got.MsPerMove["b"] < 0 {
		t.Fatalf("msPerMove %+v", got.MsPerMove)
	}
}
