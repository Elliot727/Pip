package rating

import (
	"time"

	"github.com/Elliot727/pip-backend/internal/db"
)

// InactivityPeriod is one Glicko-2 rating period without games.
const InactivityPeriod = 7 * 24 * time.Hour

const maxIdlePeriods = 200

// ApplyInactivity runs idle Glicko-2 updates for every human and bot whose
// last rating write is older than InactivityPeriod. Recent rows are skipped.
// Each elapsed period calls Update(nil) once; RD stays capped at 350.
func ApplyInactivity(database *db.DB, now time.Time) (int, error) {
	players, err := database.ListRatings()
	if err != nil {
		return 0, err
	}
	updated := 0
	for _, p := range players {
		n := idlePeriods(p.UpdatedAt, now)
		if n == 0 {
			continue
		}
		next := Rating{R: p.Rating, RD: p.RD, Vol: p.Volatility}
		for i := 0; i < n; i++ {
			next = next.Update(nil)
		}
		if err := database.SetRatingAt(p.ID, next.R, next.RD, next.Vol, now.Unix()); err != nil {
			return updated, err
		}
		updated++
	}
	return updated, nil
}

func idlePeriods(updatedAt int64, now time.Time) int {
	elapsed := now.Unix() - updatedAt
	sec := int64(InactivityPeriod / time.Second)
	if elapsed < sec {
		return 0
	}
	n := int(elapsed / sec)
	if n > maxIdlePeriods {
		return maxIdlePeriods
	}
	return n
}
