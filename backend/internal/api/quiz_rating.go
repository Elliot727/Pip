package api

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/rating"
)

type quizRatingResponse struct {
	Rating   float64          `json:"rating"`
	Attempts []db.QuizAttempt `json:"attempts"`
}

func (s *Server) quizRating(w http.ResponseWriter, r *http.Request) {
	if s.Store == nil {
		writeJSON(w, http.StatusOK, quizRatingResponse{Rating: rating.DefaultQuizRating, Attempts: []db.QuizAttempt{}})
		return
	}
	current, err := s.Store.QuizRating(rating.HumanID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	attempts, err := s.Store.ListQuizAttempts(rating.HumanID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, quizRatingResponse{Rating: current, Attempts: attempts})
}

// gradeQuiz validates one graded answer, then updates the rating and writes
// one attempt row. A nil store is the in-memory test server: it returns the
// rating a new player would get and does not persist.
func (s *Server) gradeQuiz(board bg.Board, notation string, loss, gap float64, choices int) (float64, float64, error) {
	xgid := bg.EncodeXGID(&board)
	dice := fmt.Sprintf("%d,%d", board.Dice[0], board.Dice[1])
	if err := validateQuizGrade(xgid, dice, notation, loss, gap); err != nil {
		return 0, 0, err
	}
	difficulty := rating.PositionDifficulty(gap)
	if s.Store == nil {
		return rating.UpdateQuizRating(rating.DefaultQuizRating, difficulty, loss, choices)
	}
	_, after, change, err := s.Store.RecordQuizAnswer(db.QuizAnswer{
		PlayerID:   rating.HumanID,
		XGID:       xgid,
		Dice:       dice,
		Move:       notation,
		Loss:       loss,
		Difficulty: difficulty,
		Choices:    choices,
	}, func(before float64) (float64, float64, error) {
		return rating.UpdateQuizRating(before, difficulty, loss, choices)
	})
	return after, change, err
}

func validateQuizGrade(xgid, dice, move string, loss, gap float64) error {
	if strings.TrimSpace(xgid) == "" || !strings.HasPrefix(xgid, "XGID=") {
		return rating.InputError{Msg: "missing xgid"}
	}
	parts := strings.Split(dice, ",")
	if len(parts) != 2 {
		return rating.InputError{Msg: "invalid dice"}
	}
	for _, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil || n < 1 || n > 6 {
			return rating.InputError{Msg: "dice must be 1–6"}
		}
	}
	if strings.TrimSpace(move) == "" {
		return rating.InputError{Msg: "missing move"}
	}
	if math.IsNaN(loss) || math.IsInf(loss, 0) || loss < 0 {
		return rating.InputError{Msg: "invalid equity loss"}
	}
	if math.IsNaN(gap) || math.IsInf(gap, 0) || gap < 0 {
		return rating.InputError{Msg: "invalid equity gap"}
	}
	return nil
}

func quizStatus(err error) int {
	var input rating.InputError
	if errors.As(err, &input) {
		return 400
	}
	return 500
}
