package api

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
)

const quizKindCube = "cube"

const (
	cubeQuizNoDouble = "no-double"
	cubeQuizDouble   = "double"
	cubeQuizTake     = "take"
	cubeQuizDrop     = "drop"
)

const cubeMarketEps = 1e-9

// quizCubeNextResponse is GET /quiz/next?kind=cube (also mode=cube).
// It never includes the cube market: no noDouble, doubleTake, doublePass, or action.
type quizCubeNextResponse struct {
	ID     int64  `json:"id,omitempty"`
	XGID   string `json:"xgid"`
	Kind   string `json:"kind"`
	Prompt string `json:"prompt"`
}

func quizKind(r *http.Request) string {
	kind := strings.TrimSpace(r.URL.Query().Get("kind"))
	if kind == "" {
		kind = strings.TrimSpace(r.URL.Query().Get("mode"))
	}
	return kind
}

func (s *Server) quizCubeNext(w http.ResponseWriter) {
	if s.Store == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	position, err := s.Store.RandomQuizCubePosition()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if position == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	writeJSON(w, http.StatusOK, quizCubeNextResponse{
		ID:     position.ID,
		XGID:   position.XGID,
		Kind:   quizKindCube,
		Prompt: position.Prompt,
	})
}

func (s *Server) quizCubeAnswer(w http.ResponseWriter, req quizAnswerRequest) {
	if len(req.Plays) > 0 {
		writeErr(w, http.StatusBadRequest, "cube answer does not grade a move")
		return
	}
	action, err := parseCubeQuizAction(req.Action)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	board, prompt, err := s.quizCubeAnswerBoard(req, action)
	if err != nil {
		writeErr(w, quizCubeStatus(err), err.Error())
		return
	}
	if board.Dice[0] != 0 || board.Dice[1] != 0 || len(board.Remaining) != 0 {
		writeErr(w, http.StatusBadRequest, "cube decision is before the roll")
		return
	}
	if prompt == db.CubePromptDouble && action != cubeQuizNoDouble && action != cubeQuizDouble {
		writeErr(w, http.StatusBadRequest, fmt.Sprintf("invalid cube action %q: want no-double or double", action))
		return
	}
	if prompt == db.CubePromptTake && action != cubeQuizTake && action != cubeQuizDrop {
		writeErr(w, http.StatusBadRequest, fmt.Sprintf("invalid cube action %q: want take or drop", action))
		return
	}
	writeJSON(w, http.StatusOK, gradeCubeQuiz(bg.EvaluateCube(&board), prompt, action))
}

func (s *Server) quizCubeAnswerBoard(req quizAnswerRequest, action string) (bg.Board, string, error) {
	if req.ID > 0 && s.Store != nil {
		row, err := s.Store.QuizCubePositionByID(req.ID)
		if err != nil {
			return bg.Board{}, "", err
		}
		if row != nil && row.Active {
			board, err := cubeQuizBoard(row.XGID)
			if err != nil {
				return bg.Board{}, "", err
			}
			return board, row.Prompt, nil
		}
	}
	board, err := cubeQuizBoard(req.XGID)
	if err != nil {
		return bg.Board{}, "", err
	}
	prompt := db.CubePromptDouble
	if action == cubeQuizTake || action == cubeQuizDrop {
		prompt = db.CubePromptTake
	}
	return board, prompt, nil
}

func cubeQuizBoard(xgid string) (bg.Board, error) {
	board, err := bg.ParseXGID(xgid)
	if err != nil {
		return bg.Board{}, err
	}
	if board.Dice[0] != 0 || board.Dice[1] != 0 || len(board.Remaining) != 0 {
		return bg.Board{}, errors.New("cube decision is before the roll")
	}
	return board, nil
}

func parseCubeQuizAction(raw string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case cubeQuizNoDouble, "no double", "nodouble":
		return cubeQuizNoDouble, nil
	case cubeQuizDouble:
		return cubeQuizDouble, nil
	case cubeQuizTake:
		return cubeQuizTake, nil
	case cubeQuizDrop:
		return cubeQuizDrop, nil
	case "beaver", "beavers", "redouble":
		return "", bg.IllegalCube("beavers are not allowed")
	default:
		return "", fmt.Errorf("invalid cube action %q: want no-double, double, take, or drop", raw)
	}
}

type cubeQuizChoice struct {
	action string
	equity float64
}

func gradeCubeQuiz(d bg.CubeDecision, prompt, played string) quizAnswerResponse {
	choices := cubeQuizChoices(d, prompt)
	bestEq := choices[0].equity
	bestAction := choices[0].action
	for _, c := range choices[1:] {
		if c.equity > bestEq+cubeMarketEps {
			bestEq = c.equity
			bestAction = c.action
		}
	}
	var playedEq float64
	found := false
	for _, c := range choices {
		if c.action == played {
			playedEq = c.equity
			found = true
			break
		}
	}
	if !found {
		playedEq = bestEq
	}
	loss := bestEq - playedEq
	if loss < 0 {
		loss = 0
	}
	rank := 1
	if loss > cubeMarketEps {
		better := 0
		for _, c := range choices {
			if c.equity > playedEq+cubeMarketEps {
				better++
			}
		}
		rank = better + 1
	}
	return quizAnswerResponse{
		Rank:  rank,
		Loss:  loss,
		Grade: bg.GradeLabel(loss),
		Best:  bestAction,
	}
}

func cubeQuizChoices(d bg.CubeDecision, prompt string) []cubeQuizChoice {
	if prompt == db.CubePromptTake {
		return []cubeQuizChoice{
			{action: cubeQuizTake, equity: -d.DoubleTake},
			{action: cubeQuizDrop, equity: -d.DoublePass},
		}
	}
	doubling := d.DoubleTake
	if d.DoubleTake > d.DoublePass {
		doubling = d.DoublePass
	}
	return []cubeQuizChoice{
		{action: cubeQuizNoDouble, equity: d.NoDouble},
		{action: cubeQuizDouble, equity: doubling},
	}
}

func quizCubeStatus(err error) int {
	if errors.Is(err, bg.ErrIllegalCube) {
		return http.StatusBadRequest
	}
	if err == nil {
		return http.StatusOK
	}
	msg := err.Error()
	switch {
	case strings.Contains(msg, "invalid"), strings.Contains(msg, "pre-roll"), strings.Contains(msg, "before the roll"):
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}
