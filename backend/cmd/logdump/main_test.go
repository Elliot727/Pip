package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/gamelog"
)

func TestDumpV6CheckerAndCube(t *testing.T) {
	path, id := seedGame(t)
	var out, errb bytes.Buffer
	code := run([]string{"-db", path, "-id", id}, &out, &errb)
	if code != 0 {
		t.Fatalf("exit %d stderr %s", code, errb.String())
	}
	got := out.String()
	for _, want := range []string{
		"id=" + id,
		"status=finished",
		"bot=" + bg.DiffBasic0.Label(),
		"winner=white",
		"header version=6",
		"first=white",
		"open=3-1",
		"analysis=1",
		"human=white",
		"0 turn side=white dice=3-1 plays=8/5 6/5 equity=40 loss=0 luck=5",
		"1 double side=white loss=60 cube=1 owner=centre cubeAction=double bestAction=no double",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in:\n%s", want, got)
		}
	}
}

func TestListAndJSON(t *testing.T) {
	path, id := seedGame(t)

	var listOut, errb bytes.Buffer
	if code := run([]string{"-db", path, "-list", "-limit", "20"}, &listOut, &errb); code != 0 {
		t.Fatalf("list exit %d stderr %s", code, errb.String())
	}
	line := listOut.String()
	if !strings.Contains(line, id) || !strings.Contains(line, "2023-11-14T22:13:20Z") || !strings.Contains(line, bg.DiffBasic0.Label()) {
		t.Fatalf("list %q", line)
	}

	var jsonOut bytes.Buffer
	if code := run([]string{"-db", path, "-id", id, "-json"}, &jsonOut, &errb); code != 0 {
		t.Fatalf("json exit %d stderr %s", code, errb.String())
	}
	var detail db.GameDetail
	if err := json.Unmarshal(jsonOut.Bytes(), &detail); err != nil {
		t.Fatal(err)
	}
	if detail.ID != id || detail.Log == nil || detail.Log.Header.Version != gamelog.VersionV6 {
		t.Fatalf("json %+v", detail)
	}
	if detail.HumanSide != "white" || detail.Log.Header.HumanSide != gamelog.SideWhite {
		t.Fatalf("humanSide %+v", detail)
	}
	if len(detail.Log.Events) != 2 || detail.Log.Events[0].Kind != gamelog.KindTurn || detail.Log.Events[1].Kind != gamelog.KindDouble {
		t.Fatalf("events %+v", detail.Log.Events)
	}
}

func TestRawBlob(t *testing.T) {
	blob, err := gamelog.Encode(v6Header(), v6Events())
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "game.pip1")
	if err := os.WriteFile(file, blob, 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	if code := run([]string{"-raw", file}, &out, &errb); code != 0 {
		t.Fatalf("exit %d stderr %s", code, errb.String())
	}
	got := out.String()
	if !strings.Contains(got, "header version=6") || !strings.Contains(got, "human=white") ||
		!strings.Contains(got, "0 turn") || !strings.Contains(got, "1 double") {
		t.Fatalf("raw dump:\n%s", got)
	}
}

func TestDumpHumanSideBlack(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pip.db")
	database, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	h := v6Header()
	h.HumanSide = gamelog.SideBlack
	id := "black-1"
	if err := database.UpsertGame(id, time.Unix(1_700_000_000, 0).UTC(), bg.DiffBasic0.Label(), h, v6Events(), "finished", gamelog.SideBlack, 0.04, "", ""); err != nil {
		t.Fatal(err)
	}

	var out, errb bytes.Buffer
	if code := run([]string{"-db", path, "-id", id}, &out, &errb); code != 0 {
		t.Fatalf("exit %d stderr %s", code, errb.String())
	}
	got := out.String()
	if !strings.Contains(got, "header version=6") || !strings.Contains(got, "human=black") {
		t.Fatalf("dump:\n%s", got)
	}
	if strings.Contains(got, "human=white") {
		t.Fatalf("unexpected white human in:\n%s", got)
	}
}

func TestDumpV5CheckerAndCube(t *testing.T) {
	blob, err := gamelog.Encode(v5Header(), v5Events())
	if err != nil {
		t.Fatal(err)
	}
	if blob[14] != 0 {
		t.Fatalf("v5 byte 14 = %d, want 0", blob[14])
	}
	file := filepath.Join(t.TempDir(), "v5.pip1")
	if err := os.WriteFile(file, blob, 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	if code := run([]string{"-raw", file}, &out, &errb); code != 0 {
		t.Fatalf("exit %d stderr %s", code, errb.String())
	}
	got := out.String()
	for _, want := range []string{
		"header version=5",
		"human=unknown",
		"matchLen=7",
		"scores=2-1",
		"0 turn side=white dice=6-5 plays=24/18 13/8 equity=10 loss=0",
		"1 double side=white loss=0 cube=1 owner=centre cubeAction=double",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in:\n%s", want, got)
		}
	}
}

func TestUnknownIDAndCorruptRaw(t *testing.T) {
	path, _ := seedGame(t)
	var out, errb bytes.Buffer
	if code := run([]string{"-db", path, "-id", "missing"}, &out, &errb); code != 1 {
		t.Fatalf("unknown id exit %d stderr %s", code, errb.String())
	}
	if !strings.Contains(errb.String(), "game not found") {
		t.Fatalf("stderr %s", errb.String())
	}

	bad := filepath.Join(t.TempDir(), "bad.bin")
	if err := os.WriteFile(bad, []byte("not a pip log"), 0o644); err != nil {
		t.Fatal(err)
	}
	errb.Reset()
	if code := run([]string{"-raw", bad}, &out, &errb); code != 1 {
		t.Fatalf("corrupt exit %d stderr %s", code, errb.String())
	}
	if errb.Len() == 0 {
		t.Fatal("expected a decode error")
	}
}

func TestReadOnlyWhileWriterOpen(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "pip.db")
	writer, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	id := "live-1"
	if err := writer.UpsertGame(id, time.Unix(1_700_000_000, 0).UTC(), bg.DiffBasic0.Label(), v6Header(), v6Events(), "finished", gamelog.SideWhite, 0.04, "", ""); err != nil {
		t.Fatal(err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	before := info.Size()

	var out, errb bytes.Buffer
	if code := run([]string{"-db", path, "-id", id}, &out, &errb); code != 0 {
		t.Fatalf("exit %d stderr %s", code, errb.String())
	}
	if !strings.Contains(out.String(), "id="+id) {
		t.Fatalf("dump:\n%s", out.String())
	}

	after, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if after.Size() != before {
		t.Fatalf("db size changed %d -> %d", before, after.Size())
	}
}

func seedGame(t *testing.T) (path, id string) {
	t.Helper()
	path = filepath.Join(t.TempDir(), "pip.db")
	database, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	id = "g1"
	if err := database.UpsertGame(id, time.Unix(1_700_000_000, 0).UTC(), bg.DiffBasic0.Label(), v6Header(), v6Events(), "finished", gamelog.SideWhite, 0.04, "", ""); err != nil {
		t.Fatal(err)
	}
	return path, id
}

func v6Header() gamelog.Header {
	return gamelog.Header{
		Version:   gamelog.VersionV6,
		First:     gamelog.SideWhite,
		BotLevel:  uint8(bg.DiffBasic0),
		OpenW:     3,
		OpenB:     1,
		Analysis:  1,
		HumanSide: gamelog.SideWhite,
	}
}

func v5Header() gamelog.Header {
	return gamelog.Header{
		Version:     gamelog.VersionV5,
		Flags:       gamelog.FlagMatch,
		First:       gamelog.SideWhite,
		BotLevel:    uint8(bg.DiffBasic0),
		OpenW:       6,
		OpenB:       5,
		Analysis:    1,
		MatchLength: 7,
		ScoreWhite:  2,
		ScoreBlack:  1,
	}
}

func v5Events() []gamelog.Event {
	return []gamelog.Event{
		{
			Kind: gamelog.KindTurn, Side: gamelog.SideWhite, D1: 6, D2: 5,
			Plays:       []gamelog.Play{{From: 24, To: 18}, {From: 13, To: 8}},
			EquityMilli: 10, LossMilli: 0, Decision: true,
		},
		{
			Kind: gamelog.KindDouble, Side: gamelog.SideWhite, Cube: 1, Owner: 0,
		},
	}
}

func v6Events() []gamelog.Event {
	return []gamelog.Event{
		{
			Kind: gamelog.KindTurn, Side: gamelog.SideWhite, D1: 3, D2: 1,
			Plays:       []gamelog.Play{{From: 8, To: 5}, {From: 6, To: 5}},
			EquityMilli: 40, LossMilli: 0, LuckMilli: 5, Decision: true,
		},
		{
			Kind: gamelog.KindDouble, Side: gamelog.SideWhite, Cube: 1, Owner: 0, Decision: true,
			BestAction: "no double", BestEquityMilli: 40, PlayedEquityMilli: -20, LossMilli: 60,
			NoDoubleMilli: 40, DoubleTakeMilli: -20, DoublePassMilli: 1000,
		},
	}
}
