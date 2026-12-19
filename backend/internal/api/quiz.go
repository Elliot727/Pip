package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/gamelog"
)

// quizAnswerRequest is POST /api/v1/quiz/answer. Plays use the same shape as /apply.
// ID, when set, is the quiz_position id from GET /quiz/next?source=ranked,
// or the quiz_cube_position id from GET /quiz/next?kind=cube.
// Action is a cube trainer answer: no-double, double, take, or drop.
type quizAnswerRequest struct {
	ID     int64     `json:"id"`
	XGID   string    `json:"xgid"`
	Dice   *[2]int   `json:"dice"`
	Plays  []bg.Play `json:"plays"`
	Action string    `json:"action"`
}

// quizAnswerResponse is where the played turn sits in the /analyze ranking.
// Rating is omitted when the answer is not an active bank position.
// Rated is false when this player already answered the same xgid+dice.
type quizAnswerResponse struct {
	Rank         int      `json:"rank"`
	Loss         float64  `json:"loss"`
	Grade        string   `json:"grade"`
	Best         string   `json:"best"`
	Rating       *float64 `json:"rating,omitempty"`
	RatingChange *float64 `json:"ratingChange,omitempty"`
	Rated        *bool    `json:"rated,omitempty"`
}

// quizAnswer grades one full turn with the cubeless static ranking.
// It does not read or write a session. The persistent rating and attempt log
// change only when the answer is an active quiz_position row: either the
// posted id, or the same (xgid, dice). Any other position is graded and left
// unrated.
func (s *Server) quizAnswer(w http.ResponseWriter, r *http.Request) {
	acct, ok := s.signedInAccount(w, r)
	if !ok {
		return
	}
	var req quizAnswerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeDecodeErr(w, err)
		return
	}
	if strings.TrimSpace(req.Action) != "" {
		s.quizCubeAnswer(w, req)
		return
	}
	board, inBank, status, err := s.quizAnswerBoard(req)
	if err != nil {
		writeErr(w, status, err.Error())
		return
	}
	if _, err := positionAfterPlays(board, req.Plays); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	ranked, err := assembleAnalysis(r.Context(), board, &bg.Move{Plays: req.Plays}, 0, "")
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			writeErr(w, http.StatusGatewayTimeout, "analysis timed out")
			return
		}
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if ranked.PlayedIndex == nil || len(ranked.Candidates) == 0 || ranked.BestIndex < 0 {
		writeErr(w, http.StatusBadRequest, errPlayedIllegal.Error())
		return
	}
	played := ranked.Candidates[*ranked.PlayedIndex]
	resp := quizAnswerResponse{
		Rank:  *ranked.PlayedIndex + 1,
		Loss:  played.Loss,
		Grade: played.Grade,
		Best:  ranked.Candidates[ranked.BestIndex].Notation,
	}
	if !inBank {
		writeJSON(w, http.StatusOK, resp)
		return
	}
	next, change, rated, err := s.gradeQuiz(acct, board, played.Notation, played.Loss, ranked.equityGap, ranked.choices)
	if err != nil {
		writeErr(w, quizStatus(err), err.Error())
		return
	}
	resp.Rating = &next
	resp.RatingChange = &change
	resp.Rated = &rated
	writeJSON(w, http.StatusOK, resp)
}

// quizAnswerBoard loads the position to grade. An active bank id is graded
// from the stored row. Otherwise the posted xgid and dice are graded, and
// rated is true only when that pair is an active bank row. status is the
// HTTP status for err.
func (s *Server) quizAnswerBoard(req quizAnswerRequest) (board bg.Board, rated bool, status int, err error) {
	if req.ID > 0 && s.Store != nil {
		row, lookupErr := s.Store.QuizPositionByID(req.ID)
		if lookupErr != nil {
			return bg.Board{}, false, http.StatusInternalServerError, lookupErr
		}
		if row != nil && row.Active {
			board, err = quizBoard(row.XGID, &row.Dice)
			if err != nil {
				return bg.Board{}, false, http.StatusBadRequest, err
			}
			return board, true, 0, nil
		}
	}
	board, err = quizBoard(req.XGID, req.Dice)
	if err != nil {
		return bg.Board{}, false, http.StatusBadRequest, err
	}
	if s.Store == nil || req.Dice == nil {
		return board, false, 0, nil
	}
	row, lookupErr := s.Store.ActiveQuizPosition(req.XGID, *req.Dice)
	if lookupErr != nil {
		return bg.Board{}, false, http.StatusInternalServerError, lookupErr
	}
	return board, row != nil, 0, nil
}

// quizBoard loads an XGID and applies the request dice through parsePosition,
// the same checker and dice checks /analyze uses.
func quizBoard(xgid string, dice *[2]int) (bg.Board, error) {
	board, err := bg.ParseXGID(xgid)
	if err != nil {
		return bg.Board{}, err
	}
	pos := positionFromBoard(board)
	if dice != nil {
		pos.Dice = *dice
	}
	return parsePosition(pos, false)
}

// quizNextResponse is one saved position to drill.
// ID is set for a ranked bank row and omitted for a history decision.
type quizNextResponse struct {
	ID   int64  `json:"id,omitempty"`
	XGID string `json:"xgid"`
	Dice [2]int `json:"dice"`
}

// quizNext returns a random curated ranked-bank position, a cube-trainer
// position when kind=cube or mode=cube, or one indexed history decision when
// source=mine, bot, or mixed is requested.
// source=mine is a human decision, source=bot is a bot decision, and
// source=mixed draws from both. An optional tag keeps decisions whose coach
// tag matches. Ranked draws accept optional ?tier=core|advanced and
// ?family=holding|backgame|prime|blitz|race|opening; omitted filters use the
// whole bank, including untagged seedquiz rows. Colour themes are not packs.
// Checker bodies are {xgid, dice} and never include the answer. Cube bodies
// are {id, xgid, kind, prompt} and never include the market. No matching
// position is 204 with an empty body. Any other source, an unknown tier, or
// an unknown family is 400. Family on a saved-game source is 400. Valid
// sources are mine, bot, mixed, and ranked.
func (s *Server) quizNext(w http.ResponseWriter, r *http.Request) {
	kind := quizKind(r)
	if kind == quizKindCube {
		s.quizCubeNext(w)
		return
	}
	if kind != "" {
		writeErr(w, http.StatusBadRequest, fmt.Sprintf("invalid kind %q: want cube", kind))
		return
	}
	source := strings.TrimSpace(r.URL.Query().Get("source"))
	family, err := parseQuizFamily(r.URL.Query().Get("family"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if family != "" && source != "ranked" {
		writeErr(w, http.StatusBadRequest, "family is only for ranked")
		return
	}
	switch source {
	case "ranked":
		tier := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("tier")))
		switch tier {
		case "", "core", "advanced":
		default:
			writeErr(w, http.StatusBadRequest, fmt.Sprintf("invalid tier %q: want core or advanced", tier))
			return
		}
		if s.Store == nil {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		position, err := s.Store.RandomQuizPosition(tier, family)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		if position == nil {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		writeJSON(w, http.StatusOK, quizNextResponse{ID: position.ID, XGID: position.XGID, Dice: position.Dice})
		return
	case "mine", "bot", "mixed":
	default:
		writeErr(w, http.StatusBadRequest, fmt.Sprintf("invalid source %q: want mine, bot, mixed, or ranked", source))
		return
	}
	tag := strings.TrimSpace(r.URL.Query().Get("tag"))
	if s.Store == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	got, err := s.Store.RandomQuizHistory(source, tag)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if got == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	writeJSON(w, http.StatusOK, quizNextResponse{XGID: got.XGID, Dice: got.Dice})
}

func parseQuizFamily(raw string) (string, error) {
	family := strings.ToLower(strings.TrimSpace(raw))
	if err := db.ValidateQuizFamily(family, true); err != nil {
		return "", err
	}
	return family, nil
}

func playsFromLog(e gamelog.Event) []bg.Play {
	if len(e.Plays) == 0 {
		return nil
	}
	plays := make([]bg.Play, len(e.Plays))
	for i, p := range e.Plays {
		plays[i] = bg.Play{From: int8(p.From), To: int8(p.To)}
	}
	return plays
}
