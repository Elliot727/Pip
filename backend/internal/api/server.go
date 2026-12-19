package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/game"
	"github.com/Elliot727/pip-backend/internal/rating"
)

type Server struct {
	Store       *game.Store
	RequireAuth bool
}

// Version is the build id shown on GET /health. main sets it from ldflags.
var Version = "dev"

var startedAt = time.Now()

func New(store *game.Store) *Server {
	return &Server{Store: store}
}

// NewAuthenticated constructs the production server. New remains permissive
// for package-level callers and legacy tooling; the binary always uses this
// constructor so workspace routes require a signed-in account.
func NewAuthenticated(store *game.Store) *Server {
	return &Server{Store: store, RequireAuth: true}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", s.health)
	mux.HandleFunc("POST /api/auth/signup", s.signup)
	mux.HandleFunc("POST /api/auth/signin", s.signin)
	mux.HandleFunc("POST /api/auth/signout", s.signout)
	mux.HandleFunc("GET /api/auth/me", s.me)
	mux.HandleFunc("POST /api/auth/import-local", s.importLocal)
	mux.HandleFunc("GET /api/profiles/me", s.profileMe)
	mux.HandleFunc("PATCH /api/profiles/me", s.patchProfileMe)
	mux.HandleFunc("GET /api/profiles/{handle}", s.profileByHandle)
	mux.HandleFunc("POST /api/v1/game/start", s.start)
	mux.HandleFunc("GET /api/v1/game/{id}", s.get)
	mux.HandleFunc("POST /api/v1/game/{id}/move", s.move)
	mux.HandleFunc("POST /api/v1/game/{id}/double", s.double)
	mux.HandleFunc("POST /api/v1/game/{id}/roll", s.roll)
	mux.HandleFunc("POST /api/v1/game/{id}/take", s.take)
	mux.HandleFunc("POST /api/v1/game/{id}/drop", s.drop)
	mux.HandleFunc("POST /api/v1/game/{id}/resign", s.resign)
	mux.HandleFunc("POST /api/v1/game/xgid", s.loadXGID)
	mux.HandleFunc("POST /api/v1/xgid/encode", s.encodeXGID)
	mux.HandleFunc("POST /api/v1/position/parse", s.positionParse)
	mux.HandleFunc("POST /api/v1/position/encode", s.positionEncode)
	mux.HandleFunc("POST /api/v1/apply", s.apply)
	mux.HandleFunc("GET /api/v1/history", s.historyList)
	mux.HandleFunc("GET /api/v1/history/details", s.historyDetails)
	mux.HandleFunc("GET /api/v1/history/{id}", s.historyGet)
	mux.HandleFunc("POST /api/v1/import/xg", s.importXG)
	mux.HandleFunc("POST /api/v1/import/mat", s.importMAT)
	mux.HandleFunc("GET /api/v1/ratings", s.ratings)
	mux.HandleFunc("GET /api/v1/ratings/human/history", s.humanRatingHistory)
	mux.HandleFunc("GET /api/v1/bots", s.bots)
	mux.HandleFunc("GET /api/v1/config/grades", s.grades)
	mux.HandleFunc("GET /api/v1/trainer/opening", s.openingTrainer)
	mux.HandleFunc("POST /api/v1/moves", s.legalMoves)
	mux.HandleFunc("POST /api/v1/analyze", s.analyze)
	mux.HandleFunc("POST /api/v1/quiz/answer", s.quizAnswer)
	mux.HandleFunc("GET /api/v1/quiz/next", s.quizNext)
	mux.HandleFunc("GET /api/v1/quiz/rating", s.quizRating)
	mux.HandleFunc("POST /api/v1/spectate", s.spectate)
	return accessLog(recoverer(withRequestID(limitRequestBody(cors(s.requireWorkspaceSignIn(jsonMux(mux)))))))
}

type spectateReq struct {
	WhiteDifficulty string `json:"whiteDifficulty"`
	BlackDifficulty string `json:"blackDifficulty"`
	// Seed fixes the dice stream and Random/Rollout choices when present.
	Seed *int64 `json:"seed"`
	// MatchLength 0 or omitted is a money game. A positive value is one
	// match game at 0–0 (1–25, the MET table). 7 is the usual length to send.
	// Crawford is on.
	MatchLength *int `json:"matchLength"`
}

func (s *Server) spectate(w http.ResponseWriter, r *http.Request) {
	var req spectateReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeDecodeErr(w, err)
		return
	}
	white, err := bg.ParseDifficulty(req.WhiteDifficulty)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	black, err := bg.ParseDifficulty(req.BlackDifficulty)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	matchLength := 0
	if req.MatchLength != nil {
		matchLength = *req.MatchLength
	}
	if err := bg.ValidMatchLength(matchLength); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if !runHeavy(w, r, "spectate") {
		return
	}
	defer releaseHeavy()
	writeJSON(w, http.StatusOK, bg.PlaySpectatorMatch(bg.Bot{Diff: white}, bg.Bot{Diff: black}, bg.SpectatorOpts{
		Seed:        req.Seed,
		MatchLength: matchLength,
	}))
}

type openingTrainerResponse struct {
	Dice         [2]int      `json:"dice"`
	Index        int         `json:"index"`
	Count        int         `json:"count"`
	LegalMoves   []bg.Move   `json:"legalMoves"`
	Preferred    []bg.Play   `json:"preferred"`
	Alternatives [][]bg.Play `json:"alternatives,omitempty"`
	Note         string      `json:"note"`
}

func (s *Server) openingTrainer(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	var (
		lesson bg.OpeningLesson
		index  int
		ok     bool
	)
	switch {
	case q.Has("d1") || q.Has("d2"):
		d1, err1 := strconv.Atoi(q.Get("d1"))
		d2, err2 := strconv.Atoi(q.Get("d2"))
		if err1 != nil || err2 != nil || d1 < 1 || d1 > 6 || d2 < 1 || d2 > 6 || d1 == d2 {
			writeErr(w, http.StatusBadRequest, "opening dice must be two different values from 1 to 6")
			return
		}
		lesson, index, ok = bg.LookupOpening(d1, d2)
		if !ok {
			writeErr(w, http.StatusBadRequest, "opening dice must be two different values from 1 to 6")
			return
		}
	default:
		index = 0
		if raw := q.Get("index"); raw != "" {
			n, err := strconv.Atoi(raw)
			if err != nil {
				writeErr(w, http.StatusBadRequest, "opening index must be 0–14")
				return
			}
			index = n
		}
		lesson, ok = bg.OpeningByIndex(index)
		if !ok {
			writeErr(w, http.StatusBadRequest, "opening index must be 0–14")
			return
		}
	}
	b := bg.NewStartingBoard()
	b.Turn = bg.White
	b.SetDice(int8(lesson.D1), int8(lesson.D2))
	writeJSON(w, http.StatusOK, openingTrainerResponse{
		Dice:         [2]int{lesson.D1, lesson.D2},
		Index:        index,
		Count:        len(bg.MoneyOpenings),
		LegalMoves:   b.LegalMoves(),
		Preferred:    lesson.Preferred,
		Alternatives: lesson.Alternatives,
		Note:         lesson.Note,
	})
}

func (s *Server) legalMoves(w http.ResponseWriter, r *http.Request) {
	var req positionReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeDecodeErr(w, err)
		return
	}
	b, err := parsePosition(req, false)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"legalMoves": b.LegalMoves()})
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	dbStatus := "ok"
	httpStatus := http.StatusOK
	status := "ok"
	sessions := 0
	if s.Store != nil {
		sessions = s.Store.SessionCount()
		ctx, cancel := context.WithTimeout(r.Context(), time.Second)
		defer cancel()
		if err := s.Store.Ping(ctx); err != nil {
			dbStatus = "error"
			httpStatus = http.StatusServiceUnavailable
			status = "degraded"
		}
	}
	writeJSON(w, httpStatus, map[string]any{
		"status":    status,
		"db":        dbStatus,
		"sessions":  sessions,
		"version":   Version,
		"uptimeSec": int(time.Since(startedAt).Seconds()),
	})
}

func (s *Server) grades(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, bg.GradeBands)
}

type startReq struct {
	Difficulty string `json:"difficulty"`
	// Seed fixes the dice stream when present. Omitted (or null) chooses a random seed.
	Seed *int64 `json:"seed"`
	// MatchLength 0 or omitted is a money game. A positive value starts a match
	// of that length (1–25, the MET table). 7 is the usual length to send.
	// Crawford is on.
	MatchLength *int `json:"matchLength"`
	// HumanColor is white (default) or black.
	HumanColor string `json:"humanColor"`
	// Style is an eval mix on the chosen ladder bot: prime, race, or contact.
	// Omitted or standard is the default eval.
	Style string `json:"style"`
}

func (s *Server) start(w http.ResponseWriter, r *http.Request) {
	acct, ok := s.signedInAccount(w, r)
	if !ok {
		return
	}
	var req startReq
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&req); bodyTooLarge(err) {
			writeBodyTooLarge(w)
			return
		}
	}
	diff, err := bg.ParseDifficulty(req.Difficulty)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	matchLength := 0
	if req.MatchLength != nil {
		matchLength = *req.MatchLength
	}
	if err := bg.ValidMatchLength(matchLength); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	human, err := game.ParseHumanColor(req.HumanColor)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	style, err := bg.ParseStyle(req.Style)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	sess, err := s.Store.StartForAccount(acct.ID, diff, req.Seed, matchLength, human, style)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.Store.Public(sess))
}

func (s *Server) get(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	acct, ok := s.signedInAccount(w, r)
	if !ok {
		return
	}
	var sess *game.Session
	var err error
	if acct.ID == "" {
		sess, err = s.Store.Get(id)
	} else {
		sess, err = s.Store.GetForAccount(acct.ID, id)
	}
	if err != nil {
		status := http.StatusNotFound
		if s.goneFromMemory(id) {
			status = http.StatusGone
		}
		writeErr(w, status, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.Store.Public(sess))
}

func (s *Server) goneFromMemory(id string) bool {
	detail, err := s.Store.GetHistory(id)
	return err == nil && detail != nil
}

type moveReq struct {
	Plays []bg.Play `json:"plays"`
}

func (s *Server) move(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	acct, ok := s.signedInAccount(w, r)
	if !ok {
		return
	}
	var lookupErr error
	if acct.ID == "" {
		_, lookupErr = s.Store.Get(id)
	} else {
		_, lookupErr = s.Store.GetForAccount(acct.ID, id)
	}
	if lookupErr != nil {
		writeErr(w, http.StatusNotFound, "game not found")
		return
	}
	var req moveReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeDecodeErr(w, err)
		return
	}
	sess, err := s.Store.ApplyHuman(id, bg.Move{Plays: req.Plays})
	if err != nil {
		status := http.StatusBadRequest
		switch {
		case errors.Is(err, bg.ErrIllegalCube):
			status = http.StatusConflict
		case strings.Contains(err.Error(), "not found"):
			status = http.StatusNotFound
		}
		writeErr(w, status, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.Store.Public(sess))
}

func (s *Server) double(w http.ResponseWriter, r *http.Request) {
	s.cubeAction(w, r, s.Store.Double)
}

func (s *Server) roll(w http.ResponseWriter, r *http.Request) {
	s.cubeAction(w, r, s.Store.Roll)
}

func (s *Server) take(w http.ResponseWriter, r *http.Request) {
	s.cubeAction(w, r, s.Store.Take)
}

func (s *Server) drop(w http.ResponseWriter, r *http.Request) {
	s.cubeAction(w, r, s.Store.Drop)
}

func (s *Server) cubeAction(w http.ResponseWriter, r *http.Request, fn func(string) (*game.Session, error)) {
	acct, ok := s.signedInAccount(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")
	var lookupErr error
	if acct.ID == "" {
		_, lookupErr = s.Store.Get(id)
	} else {
		_, lookupErr = s.Store.GetForAccount(acct.ID, id)
	}
	if lookupErr != nil {
		writeErr(w, http.StatusNotFound, "game not found")
		return
	}
	sess, err := fn(id)
	if err != nil {
		status := http.StatusBadRequest
		switch {
		case errors.Is(err, game.ErrFinished), errors.Is(err, bg.ErrIllegalCube):
			status = http.StatusConflict
		case strings.Contains(err.Error(), "not found"):
			status = http.StatusNotFound
		}
		writeErr(w, status, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.Store.Public(sess))
}

type resignReq struct {
	// Level is 1 single, 2 gammon, 3 backgammon. Omitted is a single.
	Level *int `json:"level"`
}

func (s *Server) resign(w http.ResponseWriter, r *http.Request) {
	acct, ok := s.signedInAccount(w, r)
	if !ok {
		return
	}
	var lookupErr error
	if acct.ID == "" {
		_, lookupErr = s.Store.Get(r.PathValue("id"))
	} else {
		_, lookupErr = s.Store.GetForAccount(acct.ID, r.PathValue("id"))
	}
	if lookupErr != nil {
		writeErr(w, http.StatusNotFound, "game not found")
		return
	}
	var req resignReq
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil && !errors.Is(err, io.EOF) {
			writeDecodeErr(w, err)
			return
		}
	}
	level := 1
	if req.Level != nil {
		level = *req.Level
	}
	sess, err := s.Store.Resign(r.PathValue("id"), level)
	if err != nil {
		status := http.StatusBadRequest
		switch {
		case errors.Is(err, game.ErrFinished):
			status = http.StatusConflict
		case strings.Contains(err.Error(), "not found"):
			status = http.StatusNotFound
		}
		writeErr(w, status, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.Store.Public(sess))
}

type xgidReq struct {
	XGID       string `json:"xgid"`
	Difficulty string `json:"difficulty"`
	// HumanColor is white (default) or black.
	HumanColor string `json:"humanColor"`
	// Style is an eval mix on the chosen ladder bot: prime, race, or contact.
	Style string `json:"style"`
}

func (s *Server) loadXGID(w http.ResponseWriter, r *http.Request) {
	acct, ok := s.signedInAccount(w, r)
	if !ok {
		return
	}
	var req xgidReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeDecodeErr(w, err)
		return
	}
	diff, err := bg.ParseDifficulty(req.Difficulty)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	human, err := game.ParseHumanColor(req.HumanColor)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	style, err := bg.ParseStyle(req.Style)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	sess, err := s.Store.LoadXGIDForAccount(acct.ID, req.XGID, diff, human, style)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, game.ErrPersist) {
			status = http.StatusInternalServerError
		}
		writeErr(w, status, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.Store.Public(sess))
}

type encodeReq struct {
	// optional: encode from live game id
	ID string `json:"id"`
}

func (s *Server) encodeXGID(w http.ResponseWriter, r *http.Request) {
	acct, ok := s.signedInAccount(w, r)
	if !ok {
		return
	}
	var req encodeReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		if bodyTooLarge(err) {
			writeBodyTooLarge(w)
			return
		}
		writeErr(w, http.StatusBadRequest, "need {\"id\": \"<game id>\"}")
		return
	}
	if req.ID == "" {
		writeErr(w, http.StatusBadRequest, "need {\"id\": \"<game id>\"}")
		return
	}
	var sess *game.Session
	var err error
	if acct.ID == "" {
		sess, err = s.Store.Get(req.ID)
	} else {
		sess, err = s.Store.GetForAccount(acct.ID, req.ID)
	}
	if err != nil {
		writeErr(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"xgid": sess.XGID()})
}

type positionParseReq struct {
	XGID string `json:"xgid"`
}

// positionParse turns an XGID into a position. It does not open a session.
func (s *Server) positionParse(w http.ResponseWriter, r *http.Request) {
	var req positionParseReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeDecodeErr(w, err)
		return
	}
	b, err := bg.ParseXGID(req.XGID)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"position": positionFromBoard(b),
		"pipWhite": b.PipCount(bg.White),
		"pipBlack": b.PipCount(bg.Black),
	})
}

// positionEncode turns a position into an XGID. It does not open a session.
func (s *Server) positionEncode(w http.ResponseWriter, r *http.Request) {
	var req positionReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeDecodeErr(w, err)
		return
	}
	b, err := parsePosition(req, true)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"xgid": bg.EncodeXGID(&b)})
}

func (s *Server) historyList(w http.ResponseWriter, r *http.Request) {
	acct, ok := s.signedInAccount(w, r)
	if !ok {
		return
	}
	q, err := parseHistoryQuery(r.URL.Query())
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	var list []db.GameSummary
	var next string
	if acct.ID == "" {
		list, next, err = s.Store.ListHistory(q)
	} else {
		list, next, err = s.Store.ListHistoryForAccount(acct.ID, q)
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if list == nil {
		list = []db.GameSummary{}
	}
	writeJSON(w, http.StatusOK, historyListResponse{Games: list, NextCursor: next})
}

func (s *Server) historyDetails(w http.ResponseWriter, r *http.Request) {
	acct, ok := s.signedInAccount(w, r)
	if !ok {
		return
	}
	q, err := parseHistoryQuery(r.URL.Query())
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if strings.TrimSpace(r.URL.Query().Get("limit")) == "" {
		q.Limit = db.HistoryDetailsDefaultLimit
	}
	var list []db.GameDetail
	var next string
	if acct.ID == "" {
		list, next, err = s.Store.ListHistoryDetails(q)
	} else {
		list, next, err = s.Store.ListHistoryDetailsForAccount(acct.ID, q)
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if list == nil {
		list = []db.GameDetail{}
	}
	writeJSON(w, http.StatusOK, historyDetailsResponse{Games: list, NextCursor: next})
}

func (s *Server) historyGet(w http.ResponseWriter, r *http.Request) {
	acct, ok := s.signedInAccount(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")
	var detail *db.GameDetail
	var err error
	if acct.ID == "" {
		detail, err = s.Store.GetHistory(id)
	} else {
		detail, err = s.Store.GetHistoryForAccount(acct.ID, id)
	}
	if err != nil {
		writeErr(w, http.StatusNotFound, err.Error())
		return
	}
	if detail == nil {
		writeErr(w, http.StatusNotFound, "history unavailable")
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

func (s *Server) humanRatingHistory(w http.ResponseWriter, r *http.Request) {
	acct, ok := s.signedInAccount(w, r)
	if !ok {
		return
	}
	limit, err := parseListLimit(r.URL.Query().Get("limit"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	var list []db.RatingHistory
	if acct.ID == "" {
		list, err = s.Store.HumanRatingHistory(limit)
	} else {
		list, err = s.Store.HumanRatingHistoryForAccount(acct.ID, limit)
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if list == nil {
		list = []db.RatingHistory{}
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) ratings(w http.ResponseWriter, r *http.Request) {
	acct, ok := s.signedInAccount(w, r)
	if !ok {
		return
	}
	var sum *db.RatingSummary
	var err error
	if acct.ID == "" {
		sum, err = s.Store.Ratings()
	} else {
		sum, err = s.Store.RatingsForAccount(acct.ID)
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if sum.Players == nil {
		sum.Players = []db.PlayerRating{}
	}
	if sum.Pairs == nil {
		sum.Pairs = []db.PairStat{}
	}
	writeJSON(w, http.StatusOK, sum)
}

type botInfo struct {
	ID     string  `json:"id"`
	Label  string  `json:"label"`
	Rating float64 `json:"rating"`
	RD     float64 `json:"rd"`
}

func (s *Server) bots(w http.ResponseWriter, r *http.Request) {
	stored := map[string]db.PlayerRating{}
	sum, err := s.Store.Ratings()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if sum != nil {
		for _, p := range sum.Players {
			stored[p.ID] = p
		}
	}
	out := make([]botInfo, 0, int(bg.DiffMax))
	for d := bg.DiffRandom; d <= bg.DiffMax; d++ {
		info := botInfo{ID: d.String(), Label: d.Label()}
		if p, ok := stored[rating.BotID(d)]; ok {
			info.Rating = p.Rating
			info.RD = p.RD
		} else {
			seed := rating.SeedRating(rating.BotID(d))
			info.Rating = seed.R
			info.RD = seed.RD
		}
		out = append(out, info)
	}
	writeJSON(w, http.StatusOK, out)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeErrCode(w, status, msg, "")
}

func writeErrCode(w http.ResponseWriter, status int, msg, code string) {
	body := struct {
		Error     string `json:"error"`
		Code      string `json:"code,omitempty"`
		RequestID string `json:"requestId,omitempty"`
	}{Error: msg, Code: code, RequestID: w.Header().Get("X-Request-Id")}
	writeJSON(w, status, body)
}

// jsonMux rewrites ServeMux's default text 404/405 into JSON. mux.Handler
// returns an empty pattern for both unknown routes and wrong methods, so we
// intercept WriteHeader instead. Handlers that already wrote JSON (game not
// found, and so on) keep their body; Allow on 405 is left in place.
func jsonMux(mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mux.ServeHTTP(&muxJSONStatus{ResponseWriter: w}, r)
	})
}

type muxJSONStatus struct {
	http.ResponseWriter
	wrote bool
}

func (m *muxJSONStatus) WriteHeader(code int) {
	if m.wrote {
		m.ResponseWriter.WriteHeader(code)
		return
	}
	if !strings.Contains(m.Header().Get("Content-Type"), "application/json") {
		switch code {
		case http.StatusNotFound:
			m.wrote = true
			writeErrCode(m.ResponseWriter, code, "unknown route", "route_not_found")
			return
		case http.StatusMethodNotAllowed:
			m.wrote = true
			writeErrCode(m.ResponseWriter, code, "method not allowed", "method_not_allowed")
			return
		}
	}
	m.ResponseWriter.WriteHeader(code)
}

func (m *muxJSONStatus) Write(p []byte) (int, error) {
	if m.wrote {
		return len(p), nil
	}
	return m.ResponseWriter.Write(p)
}

func defaultCORSOrigins() []string {
	return []string{"http://localhost:5173", "http://127.0.0.1:5173"}
}

func corsOrigins() []string {
	raw := strings.TrimSpace(os.Getenv("PIP_CORS_ORIGIN"))
	if raw == "" {
		return defaultCORSOrigins()
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		return defaultCORSOrigins()
	}
	return out
}

// CORSMode is the allowlist (or "*") printed on startup.
func CORSMode() string {
	return strings.Join(corsOrigins(), ", ")
}

// corsOrigin returns the Access-Control-Allow-Origin value for a request.
// Empty means omit the header. "*" only when PIP_CORS_ORIGIN is set to it.
func corsOrigin(requestOrigin string) string {
	allowed := corsOrigins()
	for _, a := range allowed {
		if a == "*" {
			return "*"
		}
	}
	if requestOrigin == "" {
		return ""
	}
	for _, a := range allowed {
		if requestOrigin == a {
			return requestOrigin
		}
	}
	return ""
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Vary", "Origin")
		if origin := corsOrigin(r.Header.Get("Origin")); origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			if origin != "*" {
				w.Header().Set("Access-Control-Allow-Credentials", "true")
			}
		}
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Request-Id")
		w.Header().Set("Access-Control-Expose-Headers", "X-Request-Id, Retry-After")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func accessLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sw, r)
		log.Printf("%s %s %d %dms %s", r.Method, r.URL.Path, sw.status, time.Since(start).Milliseconds(), sw.Header().Get("X-Request-Id"))
	})
}
