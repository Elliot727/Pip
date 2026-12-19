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

const (
	quizRatingDefaultLimit = 100
	quizRatingMaxLimit     = 1000
)

type quizRatingResponse struct {
	Rating   float64          `json:"rating"`
	Total    int              `json:"total"`
	Attempts []db.QuizAttempt `json:"attempts"`
}

func parseQuizRatingLimit(raw string) (int, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return quizRatingDefaultLimit, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 || n > quizRatingMaxLimit {
		return 0, fmt.Errorf("invalid limit %q: want an integer from 1 to %d", raw, quizRatingMaxLimit)
	}
	return n, nil
}

func (s *Server) quizRating(w http.ResponseWriter, r *http.Request) {
	acct, ok := s.signedInAccount(w, r)
	if !ok {
		return
	}
	limit, err := parseQuizRatingLimit(r.URL.Query().Get("limit"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if s.Store == nil {
		writeJSON(w, http.StatusOK, quizRatingResponse{Rating: rating.DefaultQuizRating, Total: 0, Attempts: []db.QuizAttempt{}})
		return
	}
	playerID := rating.HumanID
	if acct.ID != "" {
		playerID, err = s.database().EnsureAccountPlayer(acct.ID, acct.Handle)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	current, err := s.Store.QuizRating(playerID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	total, err := s.Store.CountQuizAttempts(playerID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	attempts, err := s.Store.ListQuizAttemptsLimit(playerID, limit)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if attempts == nil {
		attempts = []db.QuizAttempt{}
	}
	writeJSON(w, http.StatusOK, quizRatingResponse{Rating: current, Total: total, Attempts: attempts})
}

// gradeQuiz validates one graded answer, then updates the rating and writes
// one attempt row. A nil store is the in-memory test server: it returns the
// rating a new player would get and does not persist. rated is false when
// this player already answered the same xgid+dice.
func (s *Server) gradeQuiz(acct *db.Account, board bg.Board, notation string, loss, gap float64, choices int) (after, change float64, rated bool, err error) {
	xgid := bg.EncodeXGID(&board)
	dice := fmt.Sprintf("%d,%d", board.Dice[0], board.Dice[1])
	if err := validateQuizGrade(xgid, dice, notation, loss, gap); err != nil {
		return 0, 0, false, err
	}
	difficulty := rating.PositionDifficulty(gap)
	if s.Store == nil {
		after, change, err = rating.UpdateQuizRating(rating.DefaultQuizRating, difficulty, loss, choices)
		return after, change, true, err
	}
	answer := db.QuizAnswer{
		PlayerID:   rating.HumanID,
		XGID:       xgid,
		Dice:       dice,
		Move:       notation,
		Loss:       loss,
		Difficulty: difficulty,
		Choices:    choices,
	}
	if acct.ID == "" {
		_, after, change, rated, err = s.Store.RecordQuizAnswer(answer, func(before float64) (float64, float64, error) {
			return rating.UpdateQuizRating(before, difficulty, loss, choices)
		})
		return after, change, rated, err
	}
	_, after, change, rated, err = s.Store.RecordQuizAnswerForAccount(acct.ID, acct.Handle, answer, func(before float64) (float64, float64, error) {
		return rating.UpdateQuizRating(before, difficulty, loss, choices)
	})
	return after, change, rated, err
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
