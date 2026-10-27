package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"strings"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/gamelog"
)

// quizAnswerRequest is POST /api/v1/quiz/answer. Plays use the same shape as /apply.
type quizAnswerRequest struct {
	XGID  string    `json:"xgid"`
	Dice  *[2]int   `json:"dice"`
	Plays []bg.Play `json:"plays"`
}

// quizAnswerResponse is where the played turn sits in the /analyze ranking.
type quizAnswerResponse struct {
	Rank  int     `json:"rank"`
	Loss  float64 `json:"loss"`
	Grade string  `json:"grade"`
	Best  string  `json:"best"`
}

// quizAnswer grades one full turn with the cubeless static ranking.
// It does not read or write a session.
func (s *Server) quizAnswer(w http.ResponseWriter, r *http.Request) {
	var req quizAnswerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json")
		return
	}
	board, err := quizBoard(req.XGID, req.Dice)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if _, err := positionAfterPlays(board, req.Plays); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	ranked, err := assembleAnalysis(r.Context(), board, &bg.Move{Plays: req.Plays}, 0)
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
	writeJSON(w, http.StatusOK, quizAnswerResponse{
		Rank:  *ranked.PlayedIndex + 1,
		Loss:  played.Loss,
		Grade: played.Grade,
		Best:  ranked.Candidates[ranked.BestIndex].Notation,
	})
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
type quizNextResponse struct {
	XGID string `json:"xgid"`
	Dice [2]int `json:"dice"`
}

// quizNext returns a random past position from the caller's history.
// Only source=mine is accepted. The position is a human decision whose stored
// loss is at or above the blunder-bank cutoff (doubtful, same as lossMilli >= 20).
// A position with one legal play is never served. No eligible position is 204.
func (s *Server) quizNext(w http.ResponseWriter, r *http.Request) {
	source := strings.TrimSpace(r.URL.Query().Get("source"))
	if source != "mine" {
		writeErr(w, http.StatusBadRequest, fmt.Sprintf("invalid source %q: want mine", source))
		return
	}
	cands, err := s.mineQuizPositions()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if len(cands) == 0 {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	writeJSON(w, http.StatusOK, cands[rand.IntN(len(cands))])
}

func (s *Server) mineQuizPositions() ([]quizNextResponse, error) {
	if s.Store == nil {
		return nil, nil
	}
	var out []quizNextResponse
	var cursor string
	for {
		q := db.HistoryQuery{MinGrade: "doubtful", Limit: db.HistoryMaxLimit}
		if cursor != "" {
			created, id, err := db.ParseHistoryCursor(cursor)
			if err != nil {
				return nil, err
			}
			q.HasCursor = true
			q.CursorAt = created
			q.CursorID = id
		}
		games, next, err := s.Store.ListHistory(q)
		if err != nil {
			return nil, err
		}
		for _, g := range games {
			detail, err := s.Store.GetHistory(g.ID)
			if err != nil {
				return nil, err
			}
			if detail == nil || detail.Log == nil {
				continue
			}
			out = append(out, quizPositions(detail.Log)...)
		}
		if next == "" || next == cursor {
			break
		}
		cursor = next
	}
	return out, nil
}

// atBlunderBank is the frontend blunder-bank cutoff: lossMilli >= 20,
// which GradeFromMilli calls doubtful or worse.
func atBlunderBank(m uint16) bool {
	switch db.GradeFromMilli(m) {
	case "doubtful", "error", "blunder":
		return true
	default:
		return false
	}
}

// quizPositions replays a gamelog from the opening and keeps human decisions
// at or above the blunder-bank cutoff when the side to move has more than one
// legal play. Each logged turn must match a legal result from the replayed
// board, the same way /apply matches. The first mismatch drops the whole game:
// an XGID load is saved without its starting position, and forced plays from
// the opening would otherwise invent a position the player never saw.
func quizPositions(log *gamelog.Log) []quizNextResponse {
	if log == nil {
		return nil
	}
	b := bg.NewStartingBoard()
	var out []quizNextResponse
	for _, e := range log.Events {
		if e.Kind != gamelog.KindTurn && e.Kind != gamelog.KindPass {
			continue
		}
		b.Turn = gamelog.ColorFromSide(e.Side)
		if e.D1 >= 1 && e.D1 <= 6 && e.D2 >= 1 && e.D2 <= 6 {
			b.SetDice(int8(e.D1), int8(e.D2))
		}
		next, err := positionAfterPlays(b, playsFromLog(e))
		if err != nil {
			return nil
		}
		if e.Kind == gamelog.KindTurn && e.Side == gamelog.SideWhite && e.Decision && atBlunderBank(e.LossMilli) && len(b.LegalMoves()) > 1 {
			snap := b.Clone()
			out = append(out, quizNextResponse{
				XGID: bg.EncodeXGID(&snap),
				Dice: [2]int{int(e.D1), int(e.D2)},
			})
		}
		b = next
	}
	return out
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

func applyLoggedPlays(b *bg.Board, e gamelog.Event) {
	plays := playsFromLog(e)
	if len(plays) == 0 {
		b.Remaining = nil
		return
	}
	b.ApplyMoveForced(bg.Move{Plays: plays})
}
