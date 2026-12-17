package bg

import (
	"context"
	"fmt"
	"sort"
)

// CandidateAnalysis is a legal checker play.
// Equity is White's leaf value (cubeless money, or cubeful in a match /
// turned-cube money). Loss is the mover's loss relative to the best candidate.
// Probs stay cubeless W/G/BG.
type CandidateAnalysis struct {
	Move   Move
	Equity float64
	Loss   float64
	Probs  Probs
}

type MoveAnalysis struct {
	BestEquity   float64
	PlayedEquity float64
	EquityLoss   float64
	RollLuck     float64
	Rank         int // 1 = best
	Candidates   []CandidateAnalysis
	BestProbs    Probs
	PlayedProbs  Probs
}

// GradeBand is one row of the canonical move-grade table.
// A loss strictly below MaxLoss takes Label. A nil MaxLoss is the residual band.
type GradeBand struct {
	Label   string   `json:"label"`
	MaxLoss *float64 `json:"maxLoss"`
}

func lossLimit(v float64) *float64 { return &v }

// GradeBands is the only definition of move-grade thresholds, best first.
var GradeBands = []GradeBand{
	{Label: "top", MaxLoss: lossLimit(0.01)},
	{Label: "good", MaxLoss: lossLimit(0.02)},
	{Label: "doubtful", MaxLoss: lossLimit(0.04)},
	{Label: "error", MaxLoss: lossLimit(0.08)},
	{Label: "blunder"},
}

// GradeLabel reports the band for an equity loss.
func GradeLabel(loss float64) string {
	for _, band := range GradeBands {
		if band.MaxLoss == nil || loss < *band.MaxLoss {
			return band.Label
		}
	}
	return "blunder"
}

// GradeFromMilli reports the band for a loss stored as milli-equity.
func GradeFromMilli(m uint16) string {
	return GradeLabel(float64(m) / 1000)
}

func moverEquity(eq float64, side Color) float64 {
	if side == Black {
		return -eq
	}
	return eq
}

func sameMove(a, b Move) bool {
	if len(a.Plays) != len(b.Plays) {
		return false
	}
	for i := range a.Plays {
		if a.Plays[i] != b.Plays[i] {
			return false
		}
	}
	return true
}

func positionID(b *Board) (id [28]byte) {
	for i := 1; i <= 24; i++ {
		id[i-1] = byte(b.Points[i])
	}
	id[24] = byte(b.BarWhite)
	id[25] = byte(b.BarBlack)
	id[26] = byte(b.OffWhite)
	id[27] = byte(b.OffBlack)
	return
}

func positionKey(b *Board) string {
	id := positionID(b)
	return string(id[:])
}

func afterMove(b Board, m Move) Board {
	nb := b.Clone()
	if len(m.Plays) > 0 {
		nb.ApplyMoveForced(m)
	} else {
		nb.Remaining = nil
	}
	return nb
}

func sameResult(b Board, a, c Move) bool {
	if sameMove(a, c) {
		return true
	}
	x := afterMove(b, a)
	y := afterMove(b, c)
	return positionKey(&x) == positionKey(&y)
}

func rankedStaticMoves(b Board) []CandidateAnalysis {
	legal := b.LegalMoves()
	bestByPos := make(map[string]CandidateAnalysis, len(legal))
	out := make([]CandidateAnalysis, 0, len(legal))
	for _, m := range legal {
		nb := afterMove(b, m)
		key := positionKey(&nb)
		if _, seen := bestByPos[key]; seen {
			continue
		}
		pr := EstimateProbs(&nb)
		cand := CandidateAnalysis{Move: m, Equity: checkerEquity(&nb), Probs: pr}
		bestByPos[key] = cand
		out = append(out, cand)
	}
	sort.SliceStable(out, func(i, j int) bool {
		return moverEquity(out[i].Equity, b.Turn) > moverEquity(out[j].Equity, b.Turn)
	})
	if len(out) > 0 {
		best := moverEquity(out[0].Equity, b.Turn)
		for i := range out {
			out[i].Loss = best - moverEquity(out[i].Equity, b.Turn)
		}
	}
	return out
}

// RankedStaticMoves is the static ranking live lastGrade keeps as StaticRank.
// Money at cube 1 is cubeless. Matches and turned-cube money use CubefulEquity.
// A canceled or failed search still grades with it. Candidates are best-first
// for the side to move. A position with no legal checker play returns an empty
// slice, not the pass sentinel.
func RankedStaticMoves(b Board) []CandidateAnalysis {
	ranked := rankedStaticMoves(b)
	out := make([]CandidateAnalysis, 0, len(ranked))
	for _, c := range ranked {
		if len(c.Move.Plays) == 0 {
			continue
		}
		out = append(out, c)
	}
	return out
}

// CandidateIndex reports where played sits in ranked. Two different play
// orders that leave the same position count as the same move.
func CandidateIndex(b Board, ranked []CandidateAnalysis, played Move) (int, bool) {
	for i := range ranked {
		if sameResult(b, ranked[i].Move, played) {
			return i, true
		}
	}
	return 0, false
}

// AnalyzeMove separates checker choice from roll luck using the current static
// evaluator. Roll luck compares the best play for the actual roll with the
// weighted expectation over all 36 dice outcomes.
func AnalyzeMove(b Board, played Move, limit int) (MoveAnalysis, error) {
	return AnalyzeRankedMove(b, played, rankedStaticMoves(b), limit)
}

// AnalyzeRankedMove grades played against an already-ranked candidate list.
// Roll luck still uses the static evaluator over the 21 dice, so a ply search
// is not repeated 36 times.
func AnalyzeRankedMove(b Board, played Move, ranked []CandidateAnalysis, limit int) (MoveAnalysis, error) {
	if len(ranked) == 0 {
		return MoveAnalysis{}, fmt.Errorf("no legal checker move")
	}
	playedIndex, ok := CandidateIndex(b, ranked, played)
	if !ok {
		return MoveAnalysis{}, fmt.Errorf("played move is not legal")
	}

	actualBest := moverEquity(ranked[0].Equity, b.Turn)
	expected := 0.0
	for d1 := int8(1); d1 <= 6; d1++ {
		for d2 := d1; d2 <= 6; d2++ {
			probe := b
			probe.SetDice(d1, d2)
			choices := rankedStaticMoves(probe)
			best := moverEquity(Cubeless(&probe), b.Turn)
			if len(choices) > 0 {
				best = moverEquity(choices[0].Equity, b.Turn)
			}
			weight := 1.0
			if d1 != d2 {
				weight = 2
			}
			expected += weight * best / 36.0
		}
	}

	all := ranked
	if limit > 0 && len(all) > limit {
		all = all[:limit]
	}
	return MoveAnalysis{
		BestEquity: ranked[0].Equity, PlayedEquity: ranked[playedIndex].Equity,
		EquityLoss: ranked[playedIndex].Loss, RollLuck: actualBest - expected,
		Rank: playedIndex + 1, Candidates: all,
		BestProbs: ranked[0].Probs, PlayedProbs: ranked[playedIndex].Probs,
	}, nil
}

// GradeReference is the single search that grades live checker plays,
// whatever the opponent bot is. ply1-plus is the cheapest rung with the
// full eval (Elliot, PIP-153).
const GradeReference = DiffPly1Plus

// GradeLiveMove grades a live checker play with GradeReference, the same
// ranking POST /analyze uses at that ladder id. Difficulty d stays on the
// signature so callers do not change; it does not affect ranking. A canceled
// or failed search falls back to static. Static rank/loss are always computed
// so lastGrade can expose both. The engine id is GradeReference's id.
func GradeLiveMove(ctx context.Context, b Board, played Move, d Difficulty, limit int) (live, static MoveAnalysis, engine string, err error) {
	_ = d // opponent bot; ranking always uses GradeReference
	staticRanked := RankedStaticMoves(b)
	static, err = AnalyzeRankedMove(b, played, staticRanked, limit)
	if err != nil {
		return MoveAnalysis{}, MoveAnalysis{}, "", err
	}
	engine = "static"
	live = static
	if err := ctx.Err(); err != nil {
		return live, static, engine, nil
	}
	ranked, err := RankedSearchMoves(ctx, b, GradeReference)
	if err != nil || len(ranked) == 0 {
		return live, static, engine, nil
	}
	search, err := AnalyzeRankedMove(b, played, ranked, limit)
	if err != nil {
		return live, static, engine, nil
	}
	return search, static, GradeReference.String(), nil
}
