package bg

import (
	"context"
	"sync"
)

// RankedSearchMoves ranks legal checker plays with the given bot's search.
// Candidates are best-first for the side to move, using the same ply, beam,
// and leaf eval Choose uses. In a match, or once the money cube is turned,
// that leaf is CubefulEquity; money at 1 stays cubeless. Reported W/G/BG
// stay cubeless. Random has no search and falls back to RankedStaticMoves.
// Rollout depths score the underlying ply search and skip Monte Carlo so
// the ranking stays deterministic.
func RankedSearchMoves(ctx context.Context, b Board, d Difficulty) ([]CandidateAnalysis, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if d == DiffRandom {
		return RankedStaticMoves(b), nil
	}
	rs, err := searchRankedMoves(ctx, b, d)
	if err != nil {
		return nil, err
	}
	return candidatesFromSearch(b, rs), nil
}

func candidatesFromSearch(b Board, rs []rankedMove) []CandidateAnalysis {
	out := make([]CandidateAnalysis, 0, len(rs))
	for _, r := range rs {
		if len(r.m.Plays) == 0 {
			continue
		}
		nb := afterMove(b, r.m)
		pr := EstimateProbs(&nb)
		out = append(out, CandidateAnalysis{Move: r.m, Equity: checkerEquity(&nb), Probs: pr})
	}
	if len(out) == 0 {
		return out
	}
	best := moverEquity(out[0].Equity, b.Turn)
	for i := range out {
		out[i].Loss = best - moverEquity(out[i].Equity, b.Turn)
	}
	return out
}

func searchRankedMoves(ctx context.Context, b Board, d Difficulty) ([]rankedMove, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	fast := CalibrateMode()
	basic := maybeCubeful(EvaluateBasic)
	agg := maybeCubeful(EvaluateAggressive)
	full := maybeCubeful(evaluateFull)
	switch d {
	case DiffBasic0:
		return rankMoves(b, basic), nil
	case DiffAggressive0:
		return rankMoves(b, agg), nil
	case DiffPly1Narrow:
		return scoreSearchPrefix(ctx, b, rankMoves(b, basic), 6, func(m Move) float64 {
			return score1PlyCandidate(b, m, basic)
		})
	case DiffPly1Full:
		rs := rankMoves(b, basic)
		return scoreSearchPrefix(ctx, b, rs, 0, func(m Move) float64 {
			return score1PlyCandidate(b, m, basic)
		})
	case DiffPly1Plus:
		rs := rankMoves(b, full)
		return scoreSearchPrefix(ctx, b, rs, 0, func(m Move) float64 {
			return score1PlyCandidate(b, m, full)
		})
	case DiffPly2Narrow:
		cand, opp := 3, 2
		if fast {
			cand, opp = 2, 2
		}
		return scoreSearchPrefix(ctx, b, rankMoves(b, full), cand, func(m Move) float64 {
			return score2PlyCandidate(b, m, opp, full, true)
		})
	case DiffPly2Full:
		cand, opp := 4, 3
		if fast {
			cand, opp = 3, 2
		}
		return scoreSearchPrefix(ctx, b, rankMoves(b, full), cand, func(m Move) float64 {
			return score2PlyCandidate(b, m, opp, full, true)
		})
	case DiffPly2Wide:
		cand, opp := 6, 4
		if fast {
			cand, opp = 4, 2
		}
		return scoreSearchPrefix(ctx, b, rankMoves(b, full), cand, func(m Move) float64 {
			return score2PlyCandidate(b, m, opp, full, true)
		})
	case DiffRollout:
		cand, opp := 16, 12
		if fast {
			cand, opp = 12, 9
		}
		return scoreSearchPrefix(ctx, b, rankMoves(b, full), cand, func(m Move) float64 {
			return score2PlyCandidate(b, m, opp, full, false)
		})
	case DiffPly3Narrow:
		root, opp, us := 3, 2, 2
		if fast {
			root, opp, us = 2, 2, 1
		}
		return scoreSearchPrefix(ctx, b, rankMoves(b, full), root, func(m Move) float64 {
			return scorePlyTreeCandidate(b, m, []int{opp, us}, true, full)
		})
	case DiffPly3Full:
		root, opp, us := 4, 3, 2
		if fast {
			root, opp, us = 2, 2, 2
		}
		return scoreSearchPrefix(ctx, b, rankMoves(b, full), root, func(m Move) float64 {
			return scorePlyTreeCandidate(b, m, []int{opp, us}, true, full)
		})
	case DiffPly4Narrow:
		root, opp, us, opp2 := 2, 2, 2, 2
		if fast {
			root, opp, us, opp2 = 2, 2, 1, 1
		}
		return scoreSearchPrefix(ctx, b, rankMoves(b, full), root, func(m Move) float64 {
			return scorePlyTreeCandidate(b, m, []int{opp, us, opp2}, false, full)
		})
	case DiffPly3Rollout:
		if fast {
			return scoreSearchPrefix(ctx, b, rankMoves(b, full), 10, func(m Move) float64 {
				return score2PlyCandidate(b, m, 8, full, false)
			})
		}
		return scoreSearchPrefix(ctx, b, rankMoves(b, full), 3, func(m Move) float64 {
			return scorePlyTreeCandidate(b, m, []int{2, 2}, true, full)
		})
	default:
		return scoreSearchPrefix(ctx, b, rankMoves(b, full), 4, func(m Move) float64 {
			return score2PlyCandidate(b, m, 3, full, true)
		})
	}
}

// scoreSearchPrefix deep-scores the 0-ply prefix of length cap (all of rs when
// cap <= 0), sorts that prefix by the search score, and leaves the rest in
// 0-ply order. That is the same beam Choose uses.
func scoreSearchPrefix(ctx context.Context, b Board, rs []rankedMove, cap int, score func(Move) float64) ([]rankedMove, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(rs) == 0 {
		return rs, nil
	}
	n := len(rs)
	if cap > 0 && cap < n {
		n = cap
	}
	if n == 1 {
		return rs, nil
	}

	out := make([]rankedMove, n)
	if ParallelSearch() {
		var wg sync.WaitGroup
		for i := 0; i < n; i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				out[i] = rankedMove{m: rs[i].m, s: score(rs[i].m)}
			}(i)
		}
		wg.Wait()
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	} else {
		for i := 0; i < n; i++ {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			out[i] = rankedMove{m: rs[i].m, s: score(rs[i].m)}
		}
	}
	sortRanked(out, b.Turn)
	if n == len(rs) {
		return out, nil
	}
	return append(out, rs[n:]...), nil
}

func score1PlyCandidate(b Board, m Move, eval evalFn) float64 {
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
	return expect1PlyOpp(nb, eval)
}

func score2PlyCandidate(b Board, m Move, oppCap int, eval evalFn, deep bool) float64 {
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
	if deep {
		return expect2PlyDeep(nb, b.Turn, oppCap, eval)
	}
	return expect2Ply(nb, oppCap, eval)
}

func scorePlyTreeCandidate(b Board, m Move, beams []int, leafGreedy bool, eval evalFn) float64 {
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
	return expectLayers(nb, beams, leafGreedy, eval)
}
