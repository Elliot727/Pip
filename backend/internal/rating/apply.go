package rating

import (
	"fmt"

	"github.com/Elliot727/pip-backend/internal/db"
)

// ApplyMatch updates both players with one Glicko-2 game (a money game, or a
// one-game match) and pair stats. winnerSide is "white" or "black".
// source is "human" or "calib".
func ApplyMatch(database *db.DB, whiteID, blackID, winnerSide, source string, logMatch bool) error {
	return ApplyPeriod(database, whiteID, blackID, []string{winnerSide}, source, logMatch)
}

// ApplyPeriod is one Glicko-2 rating period: every game in a finished match
// (or a single money game) against the same opponent. Pair stats and the
// rating_match log count the match once, using the last game's winner (the
// match winner in match play).
func ApplyPeriod(database *db.DB, whiteID, blackID string, gameWinners []string, source string, logMatch bool) error {
	if len(gameWinners) == 0 {
		return fmt.Errorf("no games in period")
	}
	for _, w := range gameWinners {
		if w != "white" && w != "black" {
			return fmt.Errorf("bad winner %q", w)
		}
	}

	wp, err := database.GetRating(whiteID)
	if err != nil {
		return err
	}
	bp, err := database.GetRating(blackID)
	if err != nil {
		return err
	}
	wR := Rating{R: wp.Rating, RD: wp.RD, Vol: wp.Volatility}
	bR := Rating{R: bp.Rating, RD: bp.RD, Vol: bp.Volatility}

	var wRes, bRes []Result
	for _, w := range gameWinners {
		if w == "white" {
			wRes = append(wRes, Result{Opp: bR, S: 1})
			bRes = append(bRes, Result{Opp: wR, S: 0})
		} else {
			wRes = append(wRes, Result{Opp: bR, S: 0})
			bRes = append(bRes, Result{Opp: wR, S: 1})
		}
	}
	wNew := wR.Update(wRes)
	bNew := bR.Update(bRes)
	matchWinner := gameWinners[len(gameWinners)-1]

	return database.WriteMatch(
		whiteID, blackID, matchWinner, source,
		wNew.R, wNew.RD, wNew.Vol,
		bNew.R, bNew.RD, bNew.Vol,
		wR.R, wR.RD, bR.R, bR.RD,
		logMatch,
	)
}
