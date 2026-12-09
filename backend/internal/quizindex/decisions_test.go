package quizindex

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/gamelog"
)

// coachTags is the frontend COACH_TAGS vocabulary. Duplicated here so this
// package stays independent of the TypeScript source.
var coachTags = []string{
	"ESCAPE",
	"MAKE A POINT",
	"HIT",
	"SPLIT",
	"BUILD",
	"RACE",
	"BEAR OFF",
	"DOUBLES",
	"ENTER FROM BAR",
	"ANCHOR",
	"PRIME",
	"SAFETY",
	"BREAK A POINT",
	"LEAVE A SHOT",
}

type tagPlay struct {
	From int `json:"from"`
	To   int `json:"to"`
}

type tagCase struct {
	Name  string    `json:"name"`
	XGID  string    `json:"xgid"`
	Dice  [2]int    `json:"dice"`
	Plays []tagPlay `json:"plays"`
	Tags  []string  `json:"tags"`
}

func loadTagCases(t *testing.T) []tagCase {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "tag_cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []tagCase
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	return cases
}

func sortedTags(tags []string) []string {
	out := append([]string(nil), tags...)
	sort.Strings(out)
	return out
}

func tagsEqual(a, b []string) bool {
	as, bs := sortedTags(a), sortedTags(b)
	if len(as) != len(bs) {
		return false
	}
	for i := range as {
		if as[i] != bs[i] {
			return false
		}
	}
	return true
}

func TestMoveTagsFixtureCoversCoachTags(t *testing.T) {
	cases := loadTagCases(t)
	if len(cases) < 20 {
		t.Fatalf("tag_cases.json has %d cases, want at least 20", len(cases))
	}
	seen := map[string]bool{}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			b, err := bg.ParseXGID(tc.XGID)
			if err != nil {
				t.Fatalf("parse %s: %v", tc.XGID, err)
			}
			plays := make([]bg.Play, len(tc.Plays))
			for i, p := range tc.Plays {
				plays[i] = bg.Play{From: int8(p.From), To: int8(p.To)}
			}
			got := MoveTags(b, tc.Dice, plays)
			if !tagsEqual(got, tc.Tags) {
				t.Fatalf("MoveTags = %v, want %v", sortedTags(got), sortedTags(tc.Tags))
			}
			for _, tag := range got {
				seen[tag] = true
			}
		})
	}
	var missing []string
	for _, tag := range coachTags {
		if !seen[tag] {
			missing = append(missing, tag)
		}
	}
	if len(missing) > 0 {
		t.Fatalf("fixture missing coach tags %v (saw %d)", missing, len(seen))
	}
}

func TestJoinTags(t *testing.T) {
	if got := JoinTags(nil); got != "" {
		t.Fatalf("nil = %q", got)
	}
	if got := JoinTags([]string{}); got != "" {
		t.Fatalf("empty = %q", got)
	}
	if got := JoinTags([]string{"HIT"}); got != "hit" {
		t.Fatalf("one = %q", got)
	}
	got := JoinTags([]string{"HIT", "MAKE A POINT", "  Prime "})
	want := "hit\nmake a point\nprime"
	if got != want {
		t.Fatalf("JoinTags = %q, want %q", got, want)
	}
}

func TestAtBlunderBank(t *testing.T) {
	cases := []struct {
		milli uint16
		grade string
		want  bool
	}{
		{0, "top", false},
		{9, "top", false},
		{10, "good", false},
		{19, "good", false},
		{20, "doubtful", true},
		{39, "doubtful", true},
		{40, "error", true},
		{79, "error", true},
		{80, "blunder", true},
		{400, "blunder", true},
	}
	for _, tc := range cases {
		if grade := bg.GradeFromMilli(tc.milli); grade != tc.grade {
			t.Fatalf("GradeFromMilli(%d) = %s, want %s", tc.milli, grade, tc.grade)
		}
		if got := atBlunderBank(tc.milli); got != tc.want {
			t.Fatalf("atBlunderBank(%d) = %v, want %v (%s)", tc.milli, got, tc.want, tc.grade)
		}
	}
}

func openingWhite31() bg.Board {
	b := bg.NewStartingBoard()
	b.Turn = bg.White
	b.SetDice(3, 1)
	return b
}

func TestFromLogExtractsBlunderBankDecision(t *testing.T) {
	start := openingWhite31()
	played := []gamelog.Play{{From: 8, To: 5}, {From: 6, To: 5}}
	log := &gamelog.Log{
		Header: gamelog.Header{Version: gamelog.VersionV6, First: gamelog.SideWhite, OpenW: 3, OpenB: 1},
		Events: []gamelog.Event{
			{Kind: gamelog.KindDouble, Side: gamelog.SideWhite, Cube: 1},
			{
				Kind:      gamelog.KindTurn,
				Side:      gamelog.SideWhite,
				D1:        3,
				D2:        1,
				Plays:     played,
				Decision:  true,
				LossMilli: 50,
			},
			{Kind: gamelog.KindEnd, Winner: gamelog.SideWhite},
		},
	}
	got := FromLog(log)
	if len(got) != 1 {
		t.Fatalf("got %d decisions, want 1: %+v", len(got), got)
	}
	d := got[0]
	if d.Side != gamelog.SideWhite || d.Dice != [2]int{3, 1} || d.LossMilli != 50 {
		t.Fatalf("decision %+v", d)
	}
	if d.XGID != bg.EncodeXGID(&start) {
		t.Fatalf("xgid %s, want %s", d.XGID, bg.EncodeXGID(&start))
	}
	wantTags := MoveTags(start, [2]int{3, 1}, []bg.Play{{From: 8, To: 5}, {From: 6, To: 5}})
	if !tagsEqual(d.Tags, wantTags) {
		t.Fatalf("tags %v, want %v", d.Tags, wantTags)
	}
}

func TestFromLogTagsUseBestCandidate(t *testing.T) {
	start := openingWhite31()
	log := &gamelog.Log{
		Events: []gamelog.Event{{
			Kind:      gamelog.KindTurn,
			Side:      gamelog.SideWhite,
			D1:        3,
			D2:        1,
			Plays:     []gamelog.Play{{From: 8, To: 5}, {From: 6, To: 5}},
			Decision:  true,
			LossMilli: 80,
			Candidates: []gamelog.Candidate{{
				Plays: []gamelog.Play{{From: 24, To: 21}, {From: 24, To: 23}},
			}},
		}},
	}
	got := FromLog(log)
	if len(got) != 1 {
		t.Fatalf("got %d decisions", len(got))
	}
	want := MoveTags(start, [2]int{3, 1}, []bg.Play{{From: 24, To: 21}, {From: 24, To: 23}})
	if !tagsEqual(got[0].Tags, want) {
		t.Fatalf("tags %v, want candidate tags %v", got[0].Tags, want)
	}
}

func TestFromLogSkipsGoodAndNonDecisions(t *testing.T) {
	played := []gamelog.Play{{From: 8, To: 5}, {From: 6, To: 5}}
	good := &gamelog.Log{
		Events: []gamelog.Event{
			{Kind: gamelog.KindTurn, Side: gamelog.SideWhite, D1: 3, D2: 1, Plays: played, Decision: true, LossMilli: 0},
		},
	}
	if got := FromLog(good); len(got) != 0 {
		t.Fatalf("top play extracted: %+v", got)
	}
	forced := &gamelog.Log{
		Events: []gamelog.Event{
			{Kind: gamelog.KindTurn, Side: gamelog.SideWhite, D1: 3, D2: 1, Plays: played, Decision: false, LossMilli: 80},
		},
	}
	if got := FromLog(forced); len(got) != 0 {
		t.Fatalf("non-decision extracted: %+v", got)
	}
}

func TestFromLogNilAndIllegal(t *testing.T) {
	if got := FromLog(nil); got != nil {
		t.Fatalf("nil log: %+v", got)
	}
	log := &gamelog.Log{
		Events: []gamelog.Event{{
			Kind:      gamelog.KindTurn,
			Side:      gamelog.SideWhite,
			D1:        3,
			D2:        1,
			Plays:     []gamelog.Play{{From: 24, To: 1}},
			Decision:  true,
			LossMilli: 80,
		}},
	}
	if got := FromLog(log); got != nil {
		t.Fatalf("illegal turn should drop the game, got %+v", got)
	}
}
