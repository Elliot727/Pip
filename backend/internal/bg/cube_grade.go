package bg

// Played cube actions, as shown on lastGrade and in the gamelog.
const (
	CubePlayedNoDouble = "no double"
	CubePlayedDouble   = "double"
	CubePlayedTake     = "take"
	CubePlayedDrop     = "drop"
)

// CubeAnalysis is the live grade of one cube decision. Loss is the mover's
// equity versus the best market action, in the same units EvaluateCube uses:
// money equity of the current stake, or match-winning chance.
type CubeAnalysis struct {
	Played       string
	Best         string
	EquityLoss   float64
	Rank         int // 1 = best market action
	PlayedEquity float64
	BestEquity   float64
	Market       CubeDecision
}

func realizedOffer(d CubeDecision) float64 {
	if d.DoubleTake > d.DoublePass {
		return d.DoublePass
	}
	return d.DoubleTake
}

func offerBest(d CubeDecision) (action string, eq float64) {
	offer := realizedOffer(d)
	switch d.Action {
	case ActionDoubleTake, ActionDoublePass:
		return CubePlayedDouble, offer
	default:
		return CubePlayedNoDouble, d.NoDouble
	}
}

func cubeLoss(best, played float64) float64 {
	loss := best - played
	if loss < 0 {
		return 0
	}
	return loss
}

func cubeRank(played, best string) int {
	if played == best {
		return 1
	}
	return 2
}

// GradeCubeOffer grades doubling or rolling (no double) for the side to move.
func GradeCubeOffer(b *Board, doubled bool) CubeAnalysis {
	d := EvaluateCube(b)
	best, bestEq := offerBest(d)
	played, playedEq := CubePlayedNoDouble, d.NoDouble
	if doubled {
		played, playedEq = CubePlayedDouble, realizedOffer(d)
	}
	return CubeAnalysis{
		Played:       played,
		Best:         best,
		EquityLoss:   cubeLoss(bestEq, playedEq),
		Rank:         cubeRank(played, best),
		PlayedEquity: playedEq,
		BestEquity:   bestEq,
		Market:       d,
	}
}

func takerEquity(offerer float64, match bool) float64 {
	if match {
		return 1 - offerer
	}
	return -offerer
}

// GradeCubeResponse grades taking or dropping a double. b is the offerer's
// board (Turn is the player who doubled). Loss is from the taker's seat.
func GradeCubeResponse(b *Board, took bool) CubeAnalysis {
	d := EvaluateCube(b)
	match := b.MatchLength > 0
	takeEq := takerEquity(d.DoubleTake, match)
	dropEq := takerEquity(d.DoublePass, match)
	best, bestEq := CubePlayedTake, takeEq
	if dropEq > takeEq {
		best, bestEq = CubePlayedDrop, dropEq
	}
	played, playedEq := CubePlayedDrop, dropEq
	if took {
		played, playedEq = CubePlayedTake, takeEq
	}
	return CubeAnalysis{
		Played:       played,
		Best:         best,
		EquityLoss:   cubeLoss(bestEq, playedEq),
		Rank:         cubeRank(played, best),
		PlayedEquity: playedEq,
		BestEquity:   bestEq,
		Market:       d,
	}
}
