package rating

import (
	"github.com/Elliot727/pip-backend/internal/db"
)

// ApplyMatch updates both players with Glicko-2 and pair stats.
// winnerSide is "white" or "black". source is "human" or "calib".
func ApplyMatch(database *db.DB, whiteID, blackID, winnerSide, source string, logMatch bool) error {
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

	var wScore, bScore float64
	if winnerSide == "white" {
		wScore, bScore = 1, 0
	} else {
		wScore, bScore = 0, 1
	}
	wNew := wR.UpdateOne(bR, wScore)
	bNew := bR.UpdateOne(wR, bScore)

	return database.WriteMatch(
		whiteID, blackID, winnerSide, source,
		wNew.R, wNew.RD, wNew.Vol,
		bNew.R, bNew.RD, bNew.Vol,
		wR.R, wR.RD, bR.R, bR.RD,
		logMatch,
	)
}
