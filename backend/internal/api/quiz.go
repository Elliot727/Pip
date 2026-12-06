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
type quizAnswerResponse struct {
	Rank         int      `json:"rank"`
	Loss         float64  `json:"loss"`
	Grade        string   `json:"grade"`
	Best         string   `json:"best"`
	Rating       *float64 `json:"rating,omitempty"`
	RatingChange *float64 `json:"ratingChange,omitempty"`
}

// quizAnswer grades one full turn with the cubeless static ranking.
// It does not read or write a session. The persistent rating and attempt log
// change only when the answer is an active quiz_position row: either the
// posted id, or the same (xgid, dice). Any other position is graded and left
// unrated.
func (s *Server) quizAnswer(w http.ResponseWriter, r *http.Request) {
	var req quizAnswerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json")
		return
	}
	if strings.TrimSpace(req.Action) != "" {
		s.quizCubeAnswer(w, req)
		return
	}
	board, rated, status, err := s.quizAnswerBoard(req)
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
	if !rated {
		writeJSON(w, http.StatusOK, resp)
		return
	}
	next, change, err := s.gradeQuiz(board, played.Notation, played.Loss, ranked.equityGap, ranked.choices)
	if err != nil {
		writeErr(w, quizStatus(err), err.Error())
		return
	}
	resp.Rating = &next
	resp.RatingChange = &change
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
// position when kind=cube or mode=cube, or a legacy saved decision when
// source=mine, bot, or mixed is requested.
// source=mine is a human decision, source=bot is a bot decision, and
// source=mixed draws from both. An optional tag keeps decisions whose coach
// tag matches. Ranked draws accept optional ?tier=core|advanced; omitted
// tier uses the whole bank. Checker bodies are {xgid, dice} and never include
// the answer. Cube bodies are {id, xgid, kind, prompt} and never include the
// market. No matching position is 204 with an empty body. Any other source
// or an unknown tier is 400. Valid sources are mine, bot, mixed, and ranked.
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
		position, err := s.Store.RandomQuizPosition(tier)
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
	cands, err := s.quizCandidates(source, tag)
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

func (s *Server) quizCandidates(source, tag string) ([]quizNextResponse, error) {
	if s.Store == nil {
		return nil, nil
	}
	var out []quizNextResponse
	var cursor string
	for {
		// History's minimum grade counts human decisions only. Bot and mixed
		// read every saved game so a bot decision is not dropped.
		q := db.HistoryQuery{Limit: db.HistoryMaxLimit}
		if source == "mine" {
			q.MinGrade = "doubtful"
		}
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
			out = append(out, quizPositions(detail.Log, source, tag)...)
		}
		if next == "" || next == cursor {
			break
		}
		cursor = next
	}
	return out, nil
}

// atBlunderBank is the blunder-bank cutoff: doubtful or worse.
func atBlunderBank(m uint16) bool {
	switch db.GradeFromMilli(m) {
	case "doubtful", "error", "blunder":
		return true
	default:
		return false
	}
}

// quizPositions replays a gamelog from the opening and keeps decisions for
// source at or above the blunder-bank cutoff when the side to move has more
// than one legal play. mine is White, bot is Black, mixed is both. tag, when
// set, keeps a decision whose coach tag matches. Each logged turn must match
// a legal result from the replayed board, the same way /apply matches. The
// first mismatch drops the whole game: an XGID load is saved without its
// starting position, and forced plays from the opening would otherwise invent
// a position the player never saw.
func quizPositions(log *gamelog.Log, source, tag string) []quizNextResponse {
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
		if e.Kind == gamelog.KindTurn && quizSide(source, e.Side) && e.Decision && atBlunderBank(e.LossMilli) && len(b.LegalMoves()) > 1 && quizTagOK(b, e, tag) {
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

func quizSide(source string, side uint8) bool {
	switch source {
	case "bot":
		return side == gamelog.SideBlack
	case "mixed":
		return side == gamelog.SideWhite || side == gamelog.SideBlack
	default:
		return side == gamelog.SideWhite
	}
}

// quizTagOK reports whether tag matches this decision. An empty tag matches.
// The tag is taken from the best play when the log stored candidates, and
// from the played move otherwise. It is not part of the response.
func quizTagOK(b bg.Board, e gamelog.Event, tag string) bool {
	if tag == "" {
		return true
	}
	plays := playsFromLog(e)
	if len(e.Candidates) > 0 && len(e.Candidates[0].Plays) > 0 {
		plays = make([]bg.Play, len(e.Candidates[0].Plays))
		for i, p := range e.Candidates[0].Plays {
			plays[i] = bg.Play{From: int8(p.From), To: int8(p.To)}
		}
	}
	for _, got := range moveTags(b, [2]int{int(e.D1), int(e.D2)}, plays) {
		if strings.EqualFold(got, tag) {
			return true
		}
	}
	return false
}

// moveTags are the coach labels for this play: hit, prime, race, bear off,
// anchor, and the rest. They match the labels the history coach uses.
func moveTags(before bg.Board, dice [2]int, plays []bg.Play) []string {
	side := before.Turn
	opp := side.Opp()
	tags := map[string]struct{}{}
	add := func(tag string) { tags[tag] = struct{}{} }
	if dice[0] == dice[1] {
		add("DOUBLES")
	}
	if racePosition(before) {
		add("RACE")
	}
	if readyToBear(before, side) {
		add("BEAR OFF")
	}
	primeBefore := longestPrime(before, side)
	deep := deepestPoint(before, side)
	after := before.Clone()
	for _, p := range plays {
		if p.From == 0 {
			add("ENTER FROM BAR")
		}
		if p.To == 0 {
			add("BEAR OFF")
		}
		if p.To != 0 && after.CheckersOn(int(p.To), opp) == 1 {
			add("HIT")
		}
		if int(p.From) == deep && before.CheckersOn(deep, side) >= 2 && p.To != 0 {
			add("SPLIT")
		}
		if (side == bg.White && p.From >= 19 && p.To <= 18) || (side == bg.Black && p.From <= 6 && p.To >= 7) {
			add("ESCAPE")
		}
		after.ApplyMoveForced(bg.Move{Plays: []bg.Play{p}})
	}
	for p := 1; p <= 24; p++ {
		madeBefore := before.CheckersOn(p, side) >= 2
		madeAfter := after.CheckersOn(p, side) >= 2
		if !madeBefore && madeAfter {
			add("MAKE A POINT")
			if oppHome(p, side) {
				add("ANCHOR")
			}
		}
		if madeBefore && !madeAfter {
			add("BREAK A POINT")
		}
	}
	beforeBlots := blotCount(before, side)
	afterBlots := blotCount(after, side)
	if _, hit := tags["HIT"]; afterBlots < beforeBlots && !hit {
		add("SAFETY")
	}
	for _, p := range plays {
		if p.To != 0 && after.CheckersOn(int(p.To), side) == 1 && !homePoint(int(p.To), side) {
			add("BUILD")
			break
		}
	}
	if primeAfter := longestPrime(after, side); primeAfter >= 3 && primeAfter > primeBefore {
		add("PRIME")
	}
	if leavesShot(after, side) && (!leavesShot(before, side) || afterBlots > beforeBlots) {
		add("LEAVE A SHOT")
	}
	out := make([]string, 0, len(tags))
	for tag := range tags {
		out = append(out, tag)
	}
	return out
}

func homePoint(p int, side bg.Color) bool {
	if side == bg.White {
		return p >= 1 && p <= 6
	}
	return p >= 19 && p <= 24
}

func oppHome(p int, side bg.Color) bool {
	return homePoint(p, side.Opp())
}

func blotCount(b bg.Board, side bg.Color) int {
	n := 0
	for p := 1; p <= 24; p++ {
		if b.CheckersOn(p, side) == 1 {
			n++
		}
	}
	return n
}

func longestPrime(b bg.Board, side bg.Color) int {
	best, run := 0, 0
	for p := 1; p <= 24; p++ {
		if b.CheckersOn(p, side) >= 2 {
			run++
			if run > best {
				best = run
			}
			continue
		}
		run = 0
	}
	return best
}

func deepestPoint(b bg.Board, side bg.Color) int {
	if side == bg.White {
		best := 0
		for p := 1; p <= 24; p++ {
			if b.CheckersOn(p, side) > 0 && p > best {
				best = p
			}
		}
		return best
	}
	best := 25
	for p := 1; p <= 24; p++ {
		if b.CheckersOn(p, side) > 0 && p < best {
			best = p
		}
	}
	return best
}

func racePosition(b bg.Board) bool {
	if b.BarWhite != 0 || b.BarBlack != 0 {
		return false
	}
	highestWhite, lowestBlack := 0, 25
	for p := 1; p <= 24; p++ {
		if b.Points[p] > 0 && p > highestWhite {
			highestWhite = p
		}
		if b.Points[p] < 0 && p < lowestBlack {
			lowestBlack = p
		}
	}
	return highestWhite < lowestBlack
}

func readyToBear(b bg.Board, side bg.Color) bool {
	if b.Bar(side) > 0 || b.Off(side) >= 15 {
		return false
	}
	for p := 1; p <= 24; p++ {
		if b.CheckersOn(p, side) > 0 && !homePoint(p, side) {
			return false
		}
	}
	return true
}

func leavesShot(b bg.Board, side bg.Color) bool {
	opp := side.Opp()
	for blot := 1; blot <= 24; blot++ {
		if b.CheckersOn(blot, side) != 1 {
			continue
		}
		if b.Bar(opp) > 0 {
			entry := blot
			if opp == bg.White {
				entry = 25 - blot
			}
			if entry >= 1 && entry <= 6 {
				return true
			}
		}
		for from := 1; from <= 24; from++ {
			if b.CheckersOn(from, opp) == 0 {
				continue
			}
			distance := blot - from
			if opp == bg.White {
				distance = from - blot
			}
			if distance >= 1 && distance <= 6 {
				return true
			}
		}
	}
	return false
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
