package rating

import (
	"math"

	"github.com/Elliot727/pip-backend/internal/bg"
)

const (
	// DefaultQuizRating is the quiz rating of a player who has not been graded.
	DefaultQuizRating = 1500.0
	// QuizK is the Elo K-factor for one graded quiz answer.
	QuizK = 32.0
	// QuizRatingFloor is the lowest quiz rating. An update never goes below it.
	QuizRatingFloor = 100.0
)

// InputError is a rejected rating input. Callers should report it as a bad request.
type InputError struct {
	Msg string
}

func (e InputError) Error() string { return e.Msg }

// UpdateQuizRating is the Elo update for one answer. It does no I/O.
// expected is the player's win probability against the position's difficulty.
// The actual score is 1 for the top move and falls toward 0 as equity loss grows.
// choices is how many legal moves the position has. Fewer than two is a forced
// play: the rating is unchanged and the change is 0.
// The returned change is next minus player, after the floor clamp.
func UpdateQuizRating(player, difficulty, loss float64, choices int) (next, change float64, err error) {
	if err = validateQuizNumbers(player, difficulty, loss, choices); err != nil {
		return 0, 0, err
	}
	if choices < 2 {
		return player, 0, nil
	}
	next = player + QuizK*(quizScore(loss)-expectedScore(player, difficulty))
	if next < QuizRatingFloor {
		next = QuizRatingFloor
	}
	return next, next - player, nil
}

func validateQuizNumbers(player, difficulty, loss float64, choices int) error {
	if math.IsNaN(player) || math.IsInf(player, 0) {
		return InputError{Msg: "invalid rating"}
	}
	if math.IsNaN(difficulty) || math.IsInf(difficulty, 0) {
		return InputError{Msg: "invalid difficulty"}
	}
	if math.IsNaN(loss) || math.IsInf(loss, 0) || loss < 0 {
		return InputError{Msg: "invalid equity loss"}
	}
	if choices < 0 {
		return InputError{Msg: "invalid choice count"}
	}
	return nil
}

// PositionDifficulty estimates how hard a choice is from the equity gap
// between the best move and the second-best move. That gap is already on the
// ranked candidates (the second move's loss). A wider gap is an easier
// decision, so the difficulty is lower. A missing second move is a gap of 0,
// which is the hardest value this formula produces (1580): a gap is never negative.
//
// The gap is compared with 0.04, the doubtful band in GradeBands, and scaled
// onto the Elo range around the starting rating, then clamped:
//
//	difficulty = clamp(1500 + (0.04 - gap) * 2000, 1000, 2000)
//
// This does not call an engine.
func PositionDifficulty(gap float64) float64 {
	if gap < 0 || math.IsNaN(gap) {
		gap = 0
	}
	d := DefaultQuizRating + (0.04-gap)*2000
	if d < 1000 {
		return 1000
	}
	if d > 2000 {
		return 2000
	}
	return d
}

// quizScore is 1 at zero loss. It falls linearly and reaches 0 where
// GradeLabel switches to "blunder", the last finite GradeBands ceiling.
func quizScore(loss float64) float64 {
	if loss <= 0 {
		return 1
	}
	ceiling := blunderCeiling()
	if ceiling <= 0 {
		return 1
	}
	if loss >= ceiling {
		return 0
	}
	return 1 - loss/ceiling
}

func blunderCeiling() float64 {
	ceiling := 0.0
	for _, band := range bg.GradeBands {
		if band.MaxLoss != nil && *band.MaxLoss > ceiling {
			ceiling = *band.MaxLoss
		}
	}
	if ceiling == 0 {
		return 0.08
	}
	return ceiling
}

func expectedScore(player, difficulty float64) float64 {
	exp := 1 / (1 + math.Pow(10, (difficulty-player)/400))
	if exp < 0 {
		return 0
	}
	if exp > 1 {
		return 1
	}
	return exp
}
