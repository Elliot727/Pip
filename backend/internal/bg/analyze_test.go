package bg

import (
	"context"
	"math"
	"sort"
	"testing"
	"time"
)

func TestAnalyzeMoveRanksAndScoresBest(t *testing.T) {
	b := NewStartingBoard()
	b.Turn = White
	b.SetDice(6, 1)
	legal := b.LegalMoves()
	if len(legal) < 2 {
		t.Fatalf("need a decision, got %d moves", len(legal))
	}
	first, err := AnalyzeMove(b, legal[0], 5)
	if err != nil {
		t.Fatal(err)
	}
	best, err := AnalyzeMove(b, first.Candidates[0].Move, 5)
	if err != nil {
		t.Fatal(err)
	}
	if best.EquityLoss > 1e-12 {
		t.Fatalf("best move loss = %f", best.EquityLoss)
	}
	if best.Rank != 1 {
		t.Fatalf("best rank = %d", best.Rank)
	}
	for i := 1; i < len(best.Candidates); i++ {
		if best.Candidates[i].Loss < best.Candidates[i-1].Loss {
			t.Fatal("candidates not ranked")
		}
	}
}

func TestAnalyzeMoveDedupsSamePosition(t *testing.T) {
	b := NewStartingBoard()
	b.Turn = White
	b.SetDice(6, 3)
	got, err := AnalyzeMove(b, Move{Plays: []Play{{24, 18}, {13, 10}}}, 5)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, c := range got.Candidates {
		nb := afterMove(b, c.Move)
		key := positionKey(&nb)
		if seen[key] {
			t.Fatalf("duplicate candidate position for %v", c.Move.Plays)
		}
		seen[key] = true
	}
}

func TestGradeLabelExactThresholds(t *testing.T) {
	if len(GradeBands) < 2 || GradeBands[len(GradeBands)-1].MaxLoss != nil {
		t.Fatal("bands must end with an unbounded residual")
	}
	type tc struct {
		name      string
		loss      float64
		checkLoss bool
		milli     int
		hasMilli  bool
		want      string
	}
	cases := []tc{{
		name: "zero", loss: 0, checkLoss: true, milli: 0, hasMilli: true, want: GradeBands[0].Label,
	}}
	for i, band := range GradeBands {
		if band.MaxLoss == nil {
			floor := *GradeBands[i-1].MaxLoss
			cases = append(cases, tc{
				name: band.Label + " at previous ceiling", loss: floor, checkLoss: true,
				milli: int(floor*1000 + 0.5), hasMilli: true, want: band.Label,
			})
			continue
		}
		limit := *band.MaxLoss
		next := GradeBands[i+1].Label
		milli := int(limit*1000 + 0.5)
		cases = append(cases,
			tc{name: band.Label + " just under", loss: math.Nextafter(limit, math.Inf(-1)), checkLoss: true, want: band.Label},
			tc{name: band.Label + " milli just under", milli: milli - 1, hasMilli: true, want: band.Label},
			tc{name: band.Label + " exactly at ceiling", loss: limit, checkLoss: true, milli: milli, hasMilli: true, want: next},
		)
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if c.checkLoss {
				if got := GradeLabel(c.loss); got != c.want {
					t.Errorf("GradeLabel(%v)=%q want %q", c.loss, got, c.want)
				}
			}
			if c.hasMilli {
				if got := GradeFromMilli(uint16(c.milli)); got != c.want {
					t.Errorf("GradeFromMilli(%d)=%q want %q", c.milli, got, c.want)
				}
			}
		})
	}
}

func TestAnalyzeMoveIncludesWGB(t *testing.T) {
	b := NewStartingBoard()
	b.Turn = White
	b.SetDice(3, 1)
	got, err := AnalyzeMove(b, Move{Plays: []Play{{8, 5}, {6, 5}}}, 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Candidates) == 0 {
		t.Fatal("no candidates")
	}
	for _, c := range got.Candidates {
		assertProbsValid(t, c.Probs)
		eq := c.Probs.Equity()
		if math.Abs(eq-c.Equity) > 1e-9 {
			t.Fatalf("equity %f != probs.Equity %f", c.Equity, eq)
		}
	}
	if got.PlayedProbs.Win < 0.4 || got.PlayedProbs.Win > 0.7 {
		t.Fatalf("played W=%f", got.PlayedProbs.Win)
	}
}

func TestAnalyzeMoveRejectsIllegal(t *testing.T) {
	b := NewStartingBoard()
	b.Turn = White
	b.SetDice(3, 1)
	if _, err := AnalyzeMove(b, Move{Plays: []Play{{From: 24, To: 1}}}, 5); err == nil {
		t.Fatal("expected error")
	}
}

func contact54() Board {
	b := NewStartingBoard()
	b.Turn = White
	b.SetDice(5, 4)
	return b
}

func openingDice(d1, d2 int8) Board {
	b := NewStartingBoard()
	b.Turn = White
	b.SetDice(d1, d2)
	return b
}

func TestGradeLiveMoveExposesStaticAndSearch(t *testing.T) {
	b := contact54()
	static := RankedStaticMoves(b)
	if len(static) < 2 {
		t.Fatal("need a choice")
	}
	live, st, engine, err := GradeLiveMove(context.Background(), b, static[0].Move, DiffPly1Full, 5)
	if err != nil {
		t.Fatal(err)
	}
	if engine != GradeReference.String() {
		t.Fatalf("engine %q", engine)
	}
	if GradeReference != DiffPly1Plus || engine != "ply1-plus" {
		t.Fatalf("GradeReference %v %q", GradeReference, engine)
	}
	if st.Rank != 1 || st.EquityLoss != 0 {
		t.Fatalf("static rank %d loss %v", st.Rank, st.EquityLoss)
	}
	if live.Rank < 2 {
		t.Fatalf("search rank of static-best %d, want > 1", live.Rank)
	}
	if live.Rank == st.Rank && live.EquityLoss == st.EquityLoss {
		t.Fatal("search grade matched static")
	}
	if GradeLabel(live.EquityLoss) == "" {
		t.Fatal("empty grade label")
	}
}

func TestGradeLiveMoveCanceledFallsBackToStatic(t *testing.T) {
	b := contact54()
	static := RankedStaticMoves(b)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	live, st, engine, err := GradeLiveMove(ctx, b, static[0].Move, DiffPly1Full, 5)
	if err != nil {
		t.Fatal(err)
	}
	if engine != "static" {
		t.Fatalf("engine %q", engine)
	}
	if live.Rank != st.Rank || live.EquityLoss != st.EquityLoss {
		t.Fatalf("canceled live %+v static %+v", live, st)
	}
}

func TestGradeLiveMoveRandomUsesReference(t *testing.T) {
	b := contact54()
	static := RankedStaticMoves(b)
	live, st, engine, err := GradeLiveMove(context.Background(), b, static[0].Move, DiffRandom, 5)
	if err != nil {
		t.Fatal(err)
	}
	if engine != GradeReference.String() {
		t.Fatalf("engine %q", engine)
	}
	ref, _, refEngine, err := GradeLiveMove(context.Background(), b, static[0].Move, DiffBasic0, 5)
	if err != nil {
		t.Fatal(err)
	}
	if refEngine != engine || live.Rank != ref.Rank || live.EquityLoss != ref.EquityLoss {
		t.Fatalf("random live %+v ref %+v", live, ref)
	}
	if live.Rank == st.Rank && live.EquityLoss == st.EquityLoss && live.Rank != 1 {
		t.Fatal("random grade matched static on a non-top play")
	}
}

func TestGradeLiveMoveIndependentOfOpponent(t *testing.T) {
	opponents := []Difficulty{DiffBasic0, DiffPly2Full, DiffPly4Narrow}
	fixtures := []struct {
		name  string
		board Board
	}{
		{"opening 5-4", contact54()},
		{"opening 3-1", openingDice(3, 1)},
		{"opening 6-5", openingDice(6, 5)},
	}
	start := time.Now()
	for _, fx := range fixtures {
		static := RankedStaticMoves(fx.board)
		if len(static) < 2 {
			t.Fatalf("%s: need a choice", fx.name)
		}
		played := static[len(static)-1].Move
		var wantLive MoveAnalysis
		var wantEngine string
		for i, d := range opponents {
			live, st, engine, err := GradeLiveMove(context.Background(), fx.board, played, d, 5)
			if err != nil {
				t.Fatalf("%s %s: %v", fx.name, d, err)
			}
			if engine != GradeReference.String() {
				t.Fatalf("%s %s engine %q", fx.name, d, engine)
			}
			if st.Rank < 1 {
				t.Fatalf("%s static rank %d", fx.name, st.Rank)
			}
			if i == 0 {
				wantLive = live
				wantEngine = engine
				continue
			}
			if engine != wantEngine || live.Rank != wantLive.Rank || live.EquityLoss != wantLive.EquityLoss {
				t.Fatalf("%s %s live rank %d loss %v engine %q, want rank %d loss %v engine %q",
					fx.name, d, live.Rank, live.EquityLoss, engine, wantLive.Rank, wantLive.EquityLoss, wantEngine)
			}
		}
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("grading three fixtures against ply4-narrow took %s; opponent search leaked", elapsed)
	}
}

func TestGradeLiveMoveReferenceP95(t *testing.T) {
	boards := []Board{contact54(), openingDice(3, 1), openingDice(6, 5)}
	samples := make([]time.Duration, 0, 24)
	for _, b := range boards {
		static := RankedStaticMoves(b)
		if len(static) == 0 {
			t.Fatal("no moves")
		}
		played := static[0].Move
		for i := 0; i < 8; i++ {
			t0 := time.Now()
			_, _, engine, err := GradeLiveMove(context.Background(), b, played, DiffBasic0, 5)
			elapsed := time.Since(t0)
			if err != nil {
				t.Fatal(err)
			}
			if engine != GradeReference.String() {
				t.Fatalf("engine %q", engine)
			}
			samples = append(samples, elapsed)
		}
	}
	sort.Slice(samples, func(i, j int) bool { return samples[i] < samples[j] })
	p50 := samples[(len(samples)*50)/100]
	p95Idx := int(math.Ceil(0.95*float64(len(samples)))) - 1
	if p95Idx < 0 {
		p95Idx = 0
	}
	p95 := samples[p95Idx]
	t.Logf("GradeReference n=%d p50=%s p95=%s max=%s", len(samples), p50.Round(time.Microsecond), p95.Round(time.Microsecond), samples[len(samples)-1].Round(time.Microsecond))
	if p95 > 300*time.Millisecond {
		t.Fatalf("p95 %s exceeds 300ms at GradeReference=%s", p95, GradeReference)
	}
}

func BenchmarkGradeLiveMoveReference(b *testing.B) {
	board := contact54()
	static := RankedStaticMoves(board)
	played := static[0].Move
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _, _, err := GradeLiveMove(context.Background(), board, played, DiffBasic0, 5)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func TestRankedSearchMovesPly1DisagreesStatic(t *testing.T) {
	b := contact54()
	static := RankedStaticMoves(b)
	search, err := RankedSearchMoves(context.Background(), b, DiffPly1Full)
	if err != nil {
		t.Fatal(err)
	}
	if len(static) < 2 || len(search) < 2 {
		t.Fatalf("static %d search %d", len(static), len(search))
	}
	if sameResult(b, static[0].Move, search[0].Move) {
		t.Fatalf("ply1-full top %+v matched static", search[0].Move.Plays)
	}
	if search[0].Loss != 0 {
		t.Fatalf("search-best loss %v", search[0].Loss)
	}
}

func TestRankedSearchMovesPly1MatchesChoose(t *testing.T) {
	b := contact54()
	search, err := RankedSearchMoves(context.Background(), b, DiffPly1Full)
	if err != nil {
		t.Fatal(err)
	}
	if len(search) == 0 {
		t.Fatal("no search candidates")
	}
	want := Bot{Diff: DiffPly1Full}.Choose(b)
	if !sameResult(b, search[0].Move, want) {
		t.Fatalf("search top %+v, Choose %+v", search[0].Move.Plays, want.Plays)
	}
}

func TestRankedSearchMovesCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := RankedSearchMoves(ctx, contact54(), DiffPly1Full); err == nil {
		t.Fatal("expected canceled context error")
	}
}
