package bg

import (
	"math/rand/v2"
	"sync"
	"sync/atomic"
)

// HardBot kept for compatibility — maps to the live 2-ply Standard policy.
type HardBot struct{}

func (HardBot) Name() string { return "2-Ply Standard" }

func (HardBot) Choose(b Board) Move {
	return Bot{Diff: DiffPly2Full}.Choose(b)
}

// ——— search mode flags ———

// parallelSearch: fan-out root candidates inside Choose (interactive default on).
// Calibrate turns this off so match workers own the cores.
var parallelSearch atomic.Bool

// calibrateMode: lighter caps / shallower search for bulk rating.
var calibrateMode atomic.Bool

func init() {
	parallelSearch.Store(true)
}

func SetParallelSearch(on bool) { parallelSearch.Store(on) }
func ParallelSearch() bool      { return parallelSearch.Load() }
func SetCalibrateMode(on bool)  { calibrateMode.Store(on) }
func CalibrateMode() bool       { return calibrateMode.Load() }

// ——— instrumentation (atomic; cheap enough to leave on) ———

// SearchStats accumulates work since the last ResetSearchStats call.
type SearchStats struct {
	ChooseCalls    uint64
	RootCands      uint64
	DiceNodes      uint64 // times we expanded a dice outcome
	LegalCalls     uint64
	RankMoves      uint64
	Evals          uint64
	BoardClones    uint64
	OppMovesScored uint64
	LeafEvals      uint64
}

var (
	stChoose   atomic.Uint64
	stRoot     atomic.Uint64
	stDice     atomic.Uint64
	stLegal    atomic.Uint64
	stRank     atomic.Uint64
	stEvals    atomic.Uint64
	stClones   atomic.Uint64
	stOppMoves atomic.Uint64
	stLeaf     atomic.Uint64
)

func ResetSearchStats() {
	stChoose.Store(0)
	stRoot.Store(0)
	stDice.Store(0)
	stLegal.Store(0)
	stRank.Store(0)
	stEvals.Store(0)
	stClones.Store(0)
	stOppMoves.Store(0)
	stLeaf.Store(0)
}

func SnapshotSearchStats() SearchStats {
	return SearchStats{
		ChooseCalls:    stChoose.Load(),
		RootCands:      stRoot.Load(),
		DiceNodes:      stDice.Load(),
		LegalCalls:     stLegal.Load(),
		RankMoves:      stRank.Load(),
		Evals:          stEvals.Load(),
		BoardClones:    stClones.Load(),
		OppMovesScored: stOppMoves.Load(),
		LeafEvals:      stLeaf.Load(),
	}
}

func countEval(eval evalFn, b *Board) float64 {
	stEvals.Add(1)
	return eval(b)
}

func cloneBoard(b Board) Board {
	stClones.Add(1)
	// Points are a value array. Remaining is only replaced, never mutated in place.
	return b
}

// ——— helpers ———

func better(turn Color, sc, best float64) bool {
	if turn == White {
		return sc > best
	}
	return sc < best
}

func mathInf(sign float64) float64 {
	if sign < 0 {
		return -1e18
	}
	return 1e18
}

type roll struct {
	d1, d2 int8
	w      float64
}

// allRolls: 21 distinct dice outcomes (6 doubles + 15 unordered pairs) with probs.
var allRolls []roll

func init() {
	for d := int8(1); d <= 6; d++ {
		allRolls = append(allRolls, roll{d, d, 1.0 / 36.0})
	}
	for d1 := int8(1); d1 <= 6; d1++ {
		for d2 := d1 + 1; d2 <= 6; d2++ {
			allRolls = append(allRolls, roll{d1, d2, 2.0 / 36.0})
		}
	}
}

func legalOrEmpty(b Board) []Move {
	stLegal.Add(1)
	moves := b.LegalMoves()
	if len(moves) == 0 {
		return []Move{{}}
	}
	return moves
}

func isPass(m Move) bool {
	return len(m.Plays) == 0
}

// rankMoves: 0-ply score every legal move, best-first for side to move.
// Cost: 1× LegalMoves + N× (Clone+Apply+Eval). No TT / no pruning.
func rankMoves(b Board, eval evalFn) []rankedMove {
	stRank.Add(1)
	moves := legalOrEmpty(b)
	rs := make([]rankedMove, 0, len(moves))
	seen := make(map[[28]byte]struct{}, len(moves))
	for _, m := range moves {
		nb := cloneBoard(b)
		if !isPass(m) {
			nb.ApplyMoveForced(m)
		} else {
			nb.Remaining = nil
		}
		id := positionID(&nb)
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		rs = append(rs, rankedMove{m: m, s: countEval(eval, &nb)})
	}
	sortRanked(rs, b.Turn)
	return rs
}

// rankMovesTop is rankMoves but only keeps the top K (still scores all — needed for order).
func rankMovesTop(b Board, eval evalFn, k int) []rankedMove {
	rs := rankMoves(b, eval)
	if k > 0 && len(rs) > k {
		rs = rs[:k]
	}
	return rs
}

type rankedMove struct {
	m Move
	s float64
}

func sortRanked(rs []rankedMove, turn Color) {
	// Small N (tens of moves) — insertion-style is fine
	for i := 0; i < len(rs); i++ {
		for j := i + 1; j < len(rs); j++ {
			if better(turn, rs[j].s, rs[i].s) {
				rs[i], rs[j] = rs[j], rs[i]
			}
		}
	}
}

// ChooseGreedy: 0-ply full eval.
func ChooseGreedy(b Board) Move {
	return choose0Ply(b, evaluateFull, 0)
}

func choose0Ply(b Board, eval evalFn, topN int) Move {
	rs := rankMoves(b, eval)
	if len(rs) == 0 {
		return Move{}
	}
	_ = topN
	return rs[0].m
}

func chooseRandom(b Board, rng *rand.Rand) Move {
	moves := legalOrEmpty(b)
	if len(moves) == 0 {
		return Move{}
	}
	if rng != nil {
		return moves[rng.IntN(len(moves))]
	}
	return moves[rand.IntN(len(moves))]
}

// ——— 1-ply ———
// For each root candidate: E_dice[ opp's best 0-ply reply ].
// Tree: cand × 21 dice × (all opp legal moves at leaf). No alpha-beta.

func choose1Ply(b Board, candCap int, eval evalFn) Move {
	eval = maybeCubeful(eval)
	stChoose.Add(1)
	rs := rankMovesTop(b, eval, candCap)
	if len(rs) == 0 {
		return Move{}
	}
	if len(rs) == 1 {
		return rs[0].m
	}
	stRoot.Add(uint64(len(rs)))

	best := rs[0].m
	bestSc := mathInf(1)
	if b.Turn == White {
		bestSc = mathInf(-1)
	}

	scoreCand := func(r rankedMove) float64 {
		nb := cloneBoard(b)
		if !isPass(r.m) {
			nb.ApplyMoveForced(r.m)
		} else {
			nb.Remaining = nil
		}
		if w := nb.Winner(); w != None {
			return countEval(eval, &nb)
		}
		nb.Turn = b.Turn.Opp()
		return expect1PlyOpp(nb, eval)
	}

	if !ParallelSearch() {
		for _, r := range rs {
			sc := scoreCand(r)
			if better(b.Turn, sc, bestSc) {
				bestSc = sc
				best = r.m
			}
		}
		return best
	}

	type res struct {
		m Move
		s float64
	}
	out := make([]res, len(rs))
	var wg sync.WaitGroup
	for i, r := range rs {
		wg.Add(1)
		go func(i int, r rankedMove) {
			defer wg.Done()
			out[i] = res{m: r.m, s: scoreCand(r)}
		}(i, r)
	}
	wg.Wait()
	for _, o := range out {
		if better(b.Turn, o.s, bestSc) {
			bestSc = o.s
			best = o.m
		}
	}
	return best
}

func expect1PlyOpp(b Board, eval evalFn) float64 {
	sum := 0.0
	for _, r := range allRolls {
		stDice.Add(1)
		nb := cloneBoard(b)
		nb.SetDice(r.d1, r.d2)
		// 0-ply best for opp on this roll
		sum += r.w * greedyBestScore(nb, eval)
	}
	return sum
}

// greedyBestScore: max/min static eval after one legal turn for side to move.
// Fixed: returns best score directly (old code re-applied the move and re-eval'd).
func greedyBestScore(b Board, eval evalFn) float64 {
	moves := legalOrEmpty(b)
	if len(moves) == 1 && isPass(moves[0]) {
		stLeaf.Add(1)
		return countEval(eval, &b)
	}
	bestSc := mathInf(1)
	if b.Turn == White {
		bestSc = mathInf(-1)
	}
	first := true
	seen := make(map[[28]byte]struct{}, len(moves))
	for _, m := range moves {
		tb := cloneBoard(b)
		if !isPass(m) {
			tb.ApplyMoveForced(m)
		} else {
			tb.Remaining = nil
		}
		id := positionID(&tb)
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		sc := countEval(eval, &tb)
		if first || better(b.Turn, sc, bestSc) {
			bestSc = sc
			first = false
		}
	}
	stLeaf.Add(1)
	return bestSc
}

// ——— 2-ply (TRUE 2-ply) ———
//
// Previous implementation was effectively ~3 decision plies:
//
//	root move → E[opp dice][opp top moves → E[our dice][our greedy leaf]]
//
// That multiplies cost by ~21 × (legal moves) vs evaluating after opp’s reply.
// There was also NO alpha-beta and NO transposition table.
//
// Current choose2Ply:
//
//	for root cand in top candCap (0-ply ordered):
//	  score = E_{opp dice}[ value of opp’s best of top oppCap replies ]
//	  after each opp reply: static eval (LEAF)  ← this is real 2-ply
//
// Cost model (typical midgame, ~40 legals, cand=12, opp=8):
//
//	≈ 12 × 21 × (1×rankMoves + 8×eval)
//	rankMoves ≈ 1 LegalMoves + 40 evals
//	→ ~250 LegalMoves + ~12k evals per Choose  (was ~10k LegalMoves + 100k+ evals)
//
// choose2PlyDeep keeps the old third ply for live “wide/expert” only.

func choose2Ply(b Board, candCap, oppCap int, eval evalFn) Move {
	return choose2PlyEx(b, candCap, oppCap, eval, false)
}

// choose2PlyDeep: after opp move, average our next dice + greedy (old behaviour).
// Much slower; only for interactive strong bots if desired.
func choose2PlyDeep(b Board, candCap, oppCap int, eval evalFn) Move {
	return choose2PlyEx(b, candCap, oppCap, eval, true)
}

func choose2PlyEx(b Board, candCap, oppCap int, eval evalFn, deep bool) Move {
	eval = maybeCubeful(eval)
	stChoose.Add(1)
	rs := rankMovesTop(b, eval, candCap)
	if len(rs) == 0 {
		return Move{}
	}
	if len(rs) == 1 {
		return rs[0].m
	}
	stRoot.Add(uint64(len(rs)))

	scoreCand := func(r rankedMove) float64 {
		nb := cloneBoard(b)
		if !isPass(r.m) {
			nb.ApplyMoveForced(r.m)
		} else {
			nb.Remaining = nil
		}
		if w := nb.Winner(); w != None {
			return countEval(eval, &nb)
		}
		nb.Turn = b.Turn.Opp()
		if deep {
			return expect2PlyDeep(nb, b.Turn, oppCap, eval)
		}
		return expect2Ply(nb, oppCap, eval)
	}

	type result struct {
		m Move
		s float64
	}
	out := make([]result, len(rs))
	if ParallelSearch() {
		var wg sync.WaitGroup
		for i, r := range rs {
			wg.Add(1)
			go func(i int, r rankedMove) {
				defer wg.Done()
				out[i] = result{m: r.m, s: scoreCand(r)}
			}(i, r)
		}
		wg.Wait()
	} else {
		for i, r := range rs {
			out[i] = result{m: r.m, s: scoreCand(r)}
		}
	}

	best := out[0].m
	bestScore := out[0].s
	for i := 1; i < len(out); i++ {
		if better(b.Turn, out[i].s, bestScore) {
			bestScore = out[i].s
			best = out[i].m
		}
	}
	return best
}

// expect2Ply: E over 21 dice of opp’s best shortlisted reply, then static eval.
func expect2Ply(b Board, oppCap int, eval evalFn) float64 {
	sum := 0.0
	for _, r := range allRolls {
		stDice.Add(1)
		nb := cloneBoard(b)
		nb.SetDice(r.d1, r.d2)
		sum += r.w * oppBestLeaf(nb, oppCap, eval)
	}
	return sum
}

// oppBestLeaf: among top oppCap moves (0-ply ordered), pick best for opp by leaf eval.
// Note: still not alpha-beta — expectation must consider each die; within a die we only
// need opp’s best, so we fully score the shortlist (small).
func oppBestLeaf(b Board, oppCap int, eval evalFn) float64 {
	cs := rankMovesTop(b, eval, oppCap)
	if len(cs) == 0 {
		stLeaf.Add(1)
		return countEval(eval, &b)
	}
	if len(cs) == 1 && isPass(cs[0].m) {
		stLeaf.Add(1)
		return countEval(eval, &b)
	}

	bestForOpp := mathInf(-1)
	if b.Turn == Black {
		bestForOpp = mathInf(1)
	}
	first := true
	chosen := 0.0
	for _, c := range cs {
		stOppMoves.Add(1)
		tb := cloneBoard(b)
		if !isPass(c.m) {
			tb.ApplyMoveForced(c.m)
		} else {
			tb.Remaining = nil
		}
		// TRUE 2-ply leaf: evaluate after opponent’s move (no further dice).
		sc := countEval(eval, &tb)
		stLeaf.Add(1)
		if first || better(b.Turn, sc, bestForOpp) {
			bestForOpp = sc
			chosen = sc
			first = false
		}
	}
	return chosen
}

// ——— deep path (old 3rd ply) — only when explicitly requested ———

func expect2PlyDeep(b Board, rootTurn Color, oppCap int, eval evalFn) float64 {
	sum := 0.0
	for _, r := range allRolls {
		stDice.Add(1)
		nb := cloneBoard(b)
		nb.SetDice(r.d1, r.d2)
		sum += r.w * oppBestThenUs(nb, rootTurn, oppCap, eval)
	}
	return sum
}

func oppBestThenUs(b Board, rootTurn Color, oppCap int, eval evalFn) float64 {
	cs := rankMovesTop(b, eval, oppCap)
	if len(cs) == 0 || (len(cs) == 1 && isPass(cs[0].m)) {
		return expectOurReply(b, rootTurn, eval)
	}
	bestForOpp := mathInf(-1)
	if b.Turn == Black {
		bestForOpp = mathInf(1)
	}
	chosen := 0.0
	first := true
	for _, c := range cs {
		stOppMoves.Add(1)
		tb := cloneBoard(b)
		if !isPass(c.m) {
			tb.ApplyMoveForced(c.m)
		} else {
			tb.Remaining = nil
		}
		var sc float64
		if w := tb.Winner(); w != None {
			sc = countEval(eval, &tb)
		} else {
			tb.Turn = rootTurn
			sc = expectOurReply(tb, rootTurn, eval)
		}
		if first || better(b.Turn, sc, bestForOpp) {
			bestForOpp = sc
			chosen = sc
			first = false
		}
	}
	return chosen
}

func expectOurReply(b Board, rootTurn Color, eval evalFn) float64 {
	sum := 0.0
	for _, r := range allRolls {
		stDice.Add(1)
		nb := cloneBoard(b)
		nb.Turn = rootTurn
		nb.SetDice(r.d1, r.d2)
		sum += r.w * greedyBestScore(nb, eval)
	}
	return sum
}

// ——— 3-ply / 4-ply expectimax ———
//
// After the root move, each entry in `beams` is one shortlisted reply
// averaged over the 21 dice. A final greedy expect (all legal, static)
// is appended when leafGreedy is set — that is 3-ply:
//
//	root → E[opp shortlist] → E[us shortlist] → E[opp greedy]
//
// 4-ply drops the extra greedy dice layer so it stays interactive:
//
//	root → E[opp] → E[us] → E[opp shortlist, static leaf]
//
// Beams must stay tiny: each extra layer is roughly ×21 × beam.

func choose3Ply(b Board, rootCap, oppCap, usCap int, eval evalFn) Move {
	if rootCap <= 0 {
		rootCap = 3
	}
	if oppCap <= 0 {
		oppCap = 2
	}
	if usCap <= 0 {
		usCap = 2
	}
	return choosePlyTree(b, rootCap, []int{oppCap, usCap}, true, eval)
}

func choose4Ply(b Board, rootCap, oppCap, usCap, opp2Cap int, eval evalFn) Move {
	if rootCap <= 0 {
		rootCap = 2
	}
	if oppCap <= 0 {
		oppCap = 2
	}
	if usCap <= 0 {
		usCap = 2
	}
	if opp2Cap <= 0 {
		opp2Cap = 2
	}
	return choosePlyTree(b, rootCap, []int{oppCap, usCap, opp2Cap}, false, eval)
}

func choosePlyTree(b Board, rootCap int, beams []int, leafGreedy bool, eval evalFn) Move {
	eval = maybeCubeful(eval)
	stChoose.Add(1)
	rs := rankMovesTop(b, eval, rootCap)
	if len(rs) == 0 {
		return Move{}
	}
	if len(rs) == 1 {
		return rs[0].m
	}
	stRoot.Add(uint64(len(rs)))

	scoreCand := func(r rankedMove) float64 {
		nb := cloneBoard(b)
		if !isPass(r.m) {
			nb.ApplyMoveForced(r.m)
		} else {
			nb.Remaining = nil
		}
		if w := nb.Winner(); w != None {
			return countEval(eval, &nb)
		}
		nb.Turn = b.Turn.Opp()
		return expectLayers(nb, beams, leafGreedy, eval)
	}

	type result struct {
		m Move
		s float64
	}
	out := make([]result, len(rs))
	if ParallelSearch() {
		var wg sync.WaitGroup
		for i, r := range rs {
			wg.Add(1)
			go func(i int, r rankedMove) {
				defer wg.Done()
				out[i] = result{m: r.m, s: scoreCand(r)}
			}(i, r)
		}
		wg.Wait()
	} else {
		for i, r := range rs {
			out[i] = result{m: r.m, s: scoreCand(r)}
		}
	}

	best := out[0].m
	bestScore := out[0].s
	for i := 1; i < len(out); i++ {
		if better(b.Turn, out[i].s, bestScore) {
			bestScore = out[i].s
			best = out[i].m
		}
	}
	return best
}

func expectLayers(b Board, beams []int, leafGreedy bool, eval evalFn) float64 {
	sum := 0.0
	for _, r := range allRolls {
		stDice.Add(1)
		nb := cloneBoard(b)
		nb.SetDice(r.d1, r.d2)
		switch {
		case len(beams) == 0:
			if leafGreedy {
				sum += r.w * greedyBestScore(nb, eval)
			} else {
				stLeaf.Add(1)
				sum += r.w * countEval(eval, &nb)
			}
		case len(beams) == 1 && !leafGreedy:
			sum += r.w * oppBestLeaf(nb, beams[0], eval)
		default:
			sum += r.w * bestBeamed(nb, beams[0], beams[1:], leafGreedy, eval)
		}
	}
	return sum
}

func bestBeamed(b Board, cap int, rest []int, leafGreedy bool, eval evalFn) float64 {
	cs := rankMovesTop(b, eval, cap)
	if len(cs) == 0 || (len(cs) == 1 && isPass(cs[0].m)) {
		tb := cloneBoard(b)
		tb.Turn = b.Turn.Opp()
		return expectLayers(tb, rest, leafGreedy, eval)
	}

	bestForSide := mathInf(-1)
	if b.Turn == Black {
		bestForSide = mathInf(1)
	}
	chosen := 0.0
	first := true
	for _, c := range cs {
		stOppMoves.Add(1)
		tb := cloneBoard(b)
		if !isPass(c.m) {
			tb.ApplyMoveForced(c.m)
		} else {
			tb.Remaining = nil
		}
		var sc float64
		if w := tb.Winner(); w != None {
			sc = countEval(eval, &tb)
		} else {
			tb.Turn = b.Turn.Opp()
			sc = expectLayers(tb, rest, leafGreedy, eval)
		}
		if first || better(b.Turn, sc, bestForSide) {
			bestForSide = sc
			chosen = sc
			first = false
		}
	}
	return chosen
}

// ——— rollout (heavy / overnight-quality) ———
//
// Shortlist = union of Narrow + Wide + Full pure 2-ply winners + extra 2-ply lines.
// Then many strong-policy MC trials. Slow (~0.15–0.2 g/s → ~11h full calib) but
// gives Rollout a real shot at topping the ladder.

func choose2PlyRollout(b Board, candCap, oppCap, topK, nRollouts, maxPlies int, rng *rand.Rand) Move {
	if candCap <= 0 {
		candCap = 16
	}
	if oppCap <= 0 {
		oppCap = 12
	}
	if topK <= 0 {
		topK = 8
	}
	if nRollouts < 100 {
		nRollouts = 100
	}
	if maxPlies < 45 {
		maxPlies = 45
	}

	type scored struct {
		m    Move
		s2   float64
		roll float64
	}

	eval := maybeCubeful(evaluateFull)

	seen := make(map[string]bool)
	var seeds []Move
	addSeed := func(m Move) {
		k := moveKey(m.Plays)
		if seen[k] {
			return
		}
		seen[k] = true
		seeds = append(seeds, m)
	}

	// Always MC-rank the pure-bot choices (esp. Narrow, which beat Full in calib)
	addSeed(choose2Ply(b, 6, 5, eval))   // Narrow
	addSeed(choose2Ply(b, 10, 8, eval))  // Wide
	addSeed(choose2Ply(b, 16, 12, eval)) // Full

	rs := rankMovesTop(b, eval, candCap)
	if len(rs) == 0 && len(seeds) == 0 {
		return Move{}
	}

	score2 := func(m Move) float64 {
		nb := cloneBoard(b)
		if !isPass(m) {
			nb.ApplyMoveForced(m)
		} else {
			nb.Remaining = nil
		}
		if w := nb.Winner(); w != None {
			return countEval(eval, &nb)
		}
		nb.Turn = b.Turn.Opp()
		return expect2Ply(nb, oppCap, eval)
	}

	type tmp struct {
		m Move
		s float64
	}
	extra := make([]tmp, 0, len(rs))
	for _, r := range rs {
		if seen[moveKey(r.m.Plays)] {
			continue
		}
		extra = append(extra, tmp{m: r.m, s: score2(r.m)})
	}
	for i := 0; i < len(extra); i++ {
		for j := i + 1; j < len(extra); j++ {
			if better(b.Turn, extra[j].s, extra[i].s) {
				extra[i], extra[j] = extra[j], extra[i]
			}
		}
	}
	for _, e := range extra {
		if len(seeds) >= topK+2 {
			break
		}
		addSeed(e.m)
	}
	if len(seeds) == 0 {
		return Move{}
	}
	if len(seeds) == 1 {
		return seeds[0]
	}
	if len(seeds) > topK {
		seeds = seeds[:topK]
	}

	cands := make([]scored, len(seeds))
	for i, m := range seeds {
		cands[i] = scored{m: m, s2: score2(m)}
	}

	me := b.Turn
	rolloutRNGs := make([]*rand.Rand, len(cands))
	if rng != nil {
		for i := range rolloutRNGs {
			rolloutRNGs[i] = rand.New(rand.NewPCG(rng.Uint64(), rng.Uint64()))
		}
	}
	runMC := func(i int) {
		nb := cloneBoard(b)
		if !isPass(cands[i].m) {
			nb.ApplyMoveForced(cands[i].m)
		} else {
			nb.Remaining = nil
		}
		if w := nb.Winner(); w != None {
			if w == me {
				cands[i].roll = 1
			} else {
				cands[i].roll = 0
			}
			return
		}
		nb.Turn = me.Opp()
		cands[i].roll = monteCarloStrong(nb, me, nRollouts, maxPlies, rolloutRNGs[i])
	}
	if len(cands) > 1 {
		var wg sync.WaitGroup
		sem := make(chan struct{}, 2)
		for i := range cands {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				sem <- struct{}{}
				runMC(i)
				<-sem
			}(i)
		}
		wg.Wait()
	} else {
		runMC(0)
	}

	// Highest MC wins; 2-ply breaks ties
	bestI := 0
	for i := 1; i < len(cands); i++ {
		if cands[i].roll > cands[bestI].roll+1e-9 {
			bestI = i
		} else if abs(cands[i].roll-cands[bestI].roll) < 1e-9 &&
			better(b.Turn, cands[i].s2, cands[bestI].s2) {
			bestI = i
		}
	}
	return cands[bestI].m
}

// choose3PlyRollout: 3-ply winner plus 2-ply seeds, then MC. Live top of the ladder.
func choose3PlyRollout(b Board, rootCap, oppCap, usCap, topK, nRollouts, maxPlies int, rng *rand.Rand) Move {
	if rootCap <= 0 {
		rootCap = 3
	}
	if oppCap <= 0 {
		oppCap = 2
	}
	if usCap <= 0 {
		usCap = 2
	}
	if topK <= 0 {
		topK = 4
	}
	if nRollouts < 40 {
		nRollouts = 40
	}
	if maxPlies < 40 {
		maxPlies = 40
	}

	type scored struct {
		m    Move
		s3   float64
		roll float64
	}

	seen := make(map[string]bool)
	var seeds []Move
	addSeed := func(m Move) {
		k := moveKey(m.Plays)
		if seen[k] {
			return
		}
		seen[k] = true
		seeds = append(seeds, m)
	}

	eval := maybeCubeful(evaluateFull)
	addSeed(choose3Ply(b, rootCap, oppCap, usCap, eval))
	addSeed(choose2Ply(b, 6, 5, eval))
	addSeed(choose2Ply(b, 10, 8, eval))
	addSeed(choose2PlyDeep(b, 4, 3, eval))

	if len(seeds) == 0 {
		return Move{}
	}
	if len(seeds) == 1 {
		return seeds[0]
	}
	if len(seeds) > topK {
		seeds = seeds[:topK]
	}

	cands := make([]scored, len(seeds))
	for i, m := range seeds {
		nb := cloneBoard(b)
		if !isPass(m) {
			nb.ApplyMoveForced(m)
		} else {
			nb.Remaining = nil
		}
		cands[i] = scored{m: m, s3: countEval(eval, &nb)}
	}

	me := b.Turn
	rolloutRNGs := make([]*rand.Rand, len(cands))
	if rng != nil {
		for i := range rolloutRNGs {
			rolloutRNGs[i] = rand.New(rand.NewPCG(rng.Uint64(), rng.Uint64()))
		}
	}
	runMC := func(i int) {
		nb := cloneBoard(b)
		if !isPass(cands[i].m) {
			nb.ApplyMoveForced(cands[i].m)
		} else {
			nb.Remaining = nil
		}
		if w := nb.Winner(); w != None {
			if w == me {
				cands[i].roll = 1
			} else {
				cands[i].roll = 0
			}
			return
		}
		nb.Turn = me.Opp()
		cands[i].roll = monteCarloStrong(nb, me, nRollouts, maxPlies, rolloutRNGs[i])
	}
	if len(cands) > 1 {
		var wg sync.WaitGroup
		sem := make(chan struct{}, 2)
		for i := range cands {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				sem <- struct{}{}
				runMC(i)
				<-sem
			}(i)
		}
		wg.Wait()
	} else {
		runMC(0)
	}

	bestI := 0
	for i := 1; i < len(cands); i++ {
		if cands[i].roll > cands[bestI].roll+1e-9 {
			bestI = i
		} else if abs(cands[i].roll-cands[bestI].roll) < 1e-9 &&
			better(b.Turn, cands[i].s3, cands[bestI].s3) {
			bestI = i
		}
	}
	return cands[bestI].m
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

// monteCarloStrong: expected outcome for `me` with strong greedy playouts.
func monteCarloStrong(start Board, me Color, n, maxPlies int, rng *rand.Rand) float64 {
	if n <= 0 {
		return 0.5
	}
	workers := 2
	if ParallelSearch() {
		workers = 4
	}
	if n < 24 {
		workers = 1
	}
	if workers == 1 {
		wins := 0.0
		for i := 0; i < n; i++ {
			wins += playoutStrong(start.Clone(), me, maxPlies, rng)
		}
		return wins / float64(n)
	}
	chunk := (n + workers - 1) / workers
	var (
		wg    sync.WaitGroup
		mu    sync.Mutex
		wins  float64
		doneN int
	)
	workerRNGs := make([]*rand.Rand, workers)
	if rng != nil {
		for w := range workerRNGs {
			workerRNGs[w] = rand.New(rand.NewPCG(rng.Uint64(), rng.Uint64()))
		}
	}
	for w := 0; w < workers; w++ {
		a := w * chunk
		if a >= n {
			break
		}
		end := a + chunk
		if end > n {
			end = n
		}
		wg.Add(1)
		go func(a, end int, workerRNG *rand.Rand) {
			defer wg.Done()
			local := 0.0
			for i := a; i < end; i++ {
				local += playoutStrong(start.Clone(), me, maxPlies, workerRNG)
			}
			mu.Lock()
			wins += local
			doneN += end - a
			mu.Unlock()
		}(a, end, workerRNGs[w])
	}
	wg.Wait()
	if doneN == 0 {
		return 0.5
	}
	return wins / float64(doneN)
}

// playoutStrong: both sides 0-ply full eval; equity if truncated.
func playoutStrong(b Board, me Color, maxPlies int, rng *rand.Rand) float64 {
	if maxPlies > 50 {
		maxPlies = 50
	}
	for ply := 0; ply < maxPlies; ply++ {
		if w := b.Winner(); w != None {
			if w == me {
				return 1
			}
			return 0
		}
		if b.Turn == None {
			b.Turn = me
		}
		if rng != nil {
			b.SetDice(int8(rng.IntN(6)+1), int8(rng.IntN(6)+1))
		} else {
			b.SetDice(int8(rand.IntN(6)+1), int8(rand.IntN(6)+1))
		}
		m := choose0Ply(b, evaluateFull, 0)
		if !isPass(m) {
			b.ApplyMoveForced(m)
		} else {
			b.Remaining = nil
		}
		if w := b.Winner(); w != None {
			if w == me {
				return 1
			}
			return 0
		}
		b.Turn = b.Turn.Opp()
	}
	eq := Equity(&b)
	if me == White {
		return (eq + 1) / 2
	}
	return (1 - eq) / 2
}
