package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Elliot727/pip-backend/internal/bg"
)

var analyzeTimeout = 5 * time.Second

const equityTypeCubeless = "cubeless-money"
const equityTypeCubeMoney = "cubeful-money"
const equityTypeCubeMatch = "cubeful-match"

const analyzeModeCube = "cube"

var errPlayedIllegal = errors.New("played move is not legal")

type analyzeCandidate struct {
	Plays      []bg.Play `json:"plays"`
	Notation   string    `json:"notation"`
	Equity     float64   `json:"equity"`
	Loss       float64   `json:"loss"`
	Win        float64   `json:"win"`
	Gammon     float64   `json:"gammon"`
	Backgammon float64   `json:"backgammon"`
	Grade      string    `json:"grade"`
}

type analyzeResponse struct {
	EquityType   string             `json:"equityType"`
	Candidates   []analyzeCandidate `json:"candidates"`
	BestIndex    int                `json:"bestIndex"`
	PlayedIndex  *int               `json:"playedIndex,omitempty"`
	Rating       *float64           `json:"rating,omitempty"`
	RatingChange *float64           `json:"ratingChange,omitempty"`
	Rated        *bool              `json:"rated,omitempty"`
	// equityGap is the best-to-second-best equity gap before any limit cut.
	equityGap float64 `json:"-"`
	// choices is the number of legal moves before any limit cut.
	choices int `json:"-"`
}

// cubeDecisionResponse is the cube-mode body. Equities are for the side to move.
// Money values are in units of the current stake (a pass is 1). Match values
// are that side's match-winning chance.
type cubeDecisionResponse struct {
	EquityType string  `json:"equityType"`
	NoDouble   float64 `json:"noDouble"`
	DoubleTake float64 `json:"doubleTake"`
	DoublePass float64 `json:"doublePass"`
	Action     string  `json:"action"`
	X          float64 `json:"x"`
	TakePoint  float64 `json:"takePoint"`
	CashPoint  float64 `json:"cashPoint"`
}

type playedReq struct {
	Plays []bg.Play `json:"plays"`
}

// analyze ranks checker plays for one position.
//
// Depth picks an existing ladder id. Omitted (or empty) depth is static
// ranking. Live lastGrade uses RankedSearchMoves for the opponent bot
// (the same ranking as this endpoint with that ladder id). Random stays static.
// A recognized id ranks with that bot's search. Cubeless equity, W/G/BG, and
// GradeBands stay the same. An unknown id is 400. The handler deadline is 5s
// so a deeper request cannot sit on the server.
func (s *Server) analyze(w http.ResponseWriter, r *http.Request) {
	acct, ok := s.signedInAccount(w, r)
	if !ok {
		return
	}
	raw, err := io.ReadAll(r.Body)
	if bodyTooLarge(err) {
		writeBodyTooLarge(w)
		return
	}
	if err != nil || len(raw) == 0 {
		writeErr(w, http.StatusBadRequest, "invalid json")
		return
	}
	board, played, limit, depth, mode, ranked, err := parseAnalyzeRequest(raw)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if mode == analyzeModeCube {
		d := bg.EvaluateCube(&board)
		kind := equityTypeCubeMoney
		if board.MatchLength > 0 {
			kind = equityTypeCubeMatch
		}
		writeJSON(w, http.StatusOK, cubeDecisionResponse{
			EquityType: kind,
			NoDouble:   d.NoDouble,
			DoubleTake: d.DoubleTake,
			DoublePass: d.DoublePass,
			Action:     d.Action,
			X:          d.X,
			TakePoint:  d.TakePoint,
			CashPoint:  d.CashPoint,
		})
		return
	}
	if depth != "" {
		if _, err := bg.ParseDifficulty(depth); err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		if !runHeavy(w, r, "analyze") {
			return
		}
		defer releaseHeavy()
	}

	ctx, cancel := context.WithTimeout(r.Context(), analyzeTimeout)
	defer cancel()
	type result struct {
		resp  analyzeResponse
		cache string
		err   error
	}
	// Ranking runs under the deadline. The buffer lets it finish after a
	// timeout without blocking the handler goroutine.
	done := make(chan result, 1)
	go func() {
		resp, cache, err := assembleAnalysisCached(ctx, board, played, limit, depth)
		done <- result{resp, cache, err}
	}()
	select {
	case <-ctx.Done():
		w.Header().Set(pipCacheHeader, pipCacheMiss)
		writeErr(w, http.StatusGatewayTimeout, "analysis timed out")
	case res := <-done:
		if res.err != nil {
			w.Header().Set(pipCacheHeader, pipCacheMiss)
			if errors.Is(res.err, context.DeadlineExceeded) || errors.Is(res.err, context.Canceled) {
				writeErr(w, http.StatusGatewayTimeout, "analysis timed out")
				return
			}
			writeErr(w, http.StatusBadRequest, res.err.Error())
			return
		}
		if ranked && played != nil && res.resp.PlayedIndex != nil {
			playedLine := res.resp.Candidates[*res.resp.PlayedIndex]
			next, change, rated, err := s.gradeQuiz(acct, board, playedLine.Notation, playedLine.Loss, res.resp.equityGap, res.resp.choices)
			if err != nil {
				writeErr(w, quizStatus(err), err.Error())
				return
			}
			res.resp.Rating = &next
			res.resp.RatingChange = &change
			res.resp.Rated = &rated
		}
		w.Header().Set(pipCacheHeader, res.cache)
		writeJSON(w, http.StatusOK, res.resp)
	}
}

func parseAnalyzeRequest(raw []byte) (bg.Board, *bg.Move, int, string, string, bool, error) {
	var env struct {
		Position    *positionReq `json:"position"`
		XGID        string       `json:"xgid"`
		Dice        *[2]int      `json:"dice"`
		Played      *playedReq   `json:"played"`
		Limit       *int         `json:"limit"`
		Depth       *string      `json:"depth"`
		Mode        *string      `json:"mode"`
		Ranked      *bool        `json:"ranked"`
		Points      []int        `json:"points"`
		BarWhite    int          `json:"barWhite"`
		BarBlack    int          `json:"barBlack"`
		OffWhite    int          `json:"offWhite"`
		OffBlack    int          `json:"offBlack"`
		Turn        string       `json:"turn"`
		CubeValue   int          `json:"cubeValue"`
		CubeOwner   string       `json:"cubeOwner"`
		MatchLength int          `json:"matchLength"`
		ScoreWhite  int          `json:"scoreWhite"`
		ScoreBlack  int          `json:"scoreBlack"`
		Crawford    bool         `json:"crawford"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return bg.Board{}, nil, 0, "", "", false, errors.New("invalid json")
	}
	mode := ""
	if env.Mode != nil {
		mode = strings.TrimSpace(*env.Mode)
	}
	cubeMode := mode == analyzeModeCube
	if mode != "" && !cubeMode {
		return bg.Board{}, nil, 0, "", "", false, errors.New("mode must be cube")
	}

	xgid := strings.TrimSpace(env.XGID)
	flat := env.Points != nil || env.Turn != "" || env.BarWhite != 0 || env.BarBlack != 0 || env.OffWhite != 0 || env.OffBlack != 0
	sources := 0
	if env.Position != nil {
		sources++
	}
	if flat {
		sources++
	}
	if xgid != "" {
		sources++
	}
	if sources == 0 {
		return bg.Board{}, nil, 0, "", "", false, errors.New("need position or xgid")
	}
	if sources > 1 {
		return bg.Board{}, nil, 0, "", "", false, errors.New("provide position or xgid, not both")
	}

	var board bg.Board
	var err error
	switch {
	case xgid != "":
		board, err = bg.ParseXGID(xgid)
		if err != nil {
			return bg.Board{}, nil, 0, "", "", false, err
		}
		if env.Dice != nil {
			if cubeMode && env.Dice[0] == 0 && env.Dice[1] == 0 {
				board.Dice = [2]int8{}
				board.Remaining = nil
			} else if !diceOK(*env.Dice) {
				return bg.Board{}, nil, 0, "", "", false, errors.New("dice must be 1–6")
			} else {
				board.SetDice(int8(env.Dice[0]), int8(env.Dice[1]))
			}
		} else if !cubeMode && (board.Dice[0] < 1 || board.Dice[1] < 1) {
			return bg.Board{}, nil, 0, "", "", false, errors.New("dice must be 1–6")
		}
	case env.Position != nil:
		pos := *env.Position
		if env.Dice != nil {
			pos.Dice = *env.Dice
		}
		board, err = parsePosition(pos, cubeMode)
	default:
		pos := positionReq{
			Points:      env.Points,
			BarWhite:    env.BarWhite,
			BarBlack:    env.BarBlack,
			OffWhite:    env.OffWhite,
			OffBlack:    env.OffBlack,
			Turn:        env.Turn,
			CubeValue:   env.CubeValue,
			CubeOwner:   env.CubeOwner,
			MatchLength: env.MatchLength,
			ScoreWhite:  env.ScoreWhite,
			ScoreBlack:  env.ScoreBlack,
			Crawford:    env.Crawford,
		}
		if env.Dice != nil {
			pos.Dice = *env.Dice
		}
		board, err = parsePosition(pos, cubeMode)
	}
	if err != nil {
		return bg.Board{}, nil, 0, "", "", false, err
	}
	if cubeMode && (board.Dice[0] >= 1 || board.Dice[1] >= 1) {
		return bg.Board{}, nil, 0, "", "", false, errors.New("cube decision is before the roll")
	}

	limit := 0
	if env.Limit != nil {
		if *env.Limit < 0 {
			return bg.Board{}, nil, 0, "", "", false, errors.New("limit must be non-negative")
		}
		limit = *env.Limit
	}
	var played *bg.Move
	if env.Played != nil {
		if cubeMode {
			return bg.Board{}, nil, 0, "", "", false, errors.New("cube mode does not grade a move")
		}
		played = &bg.Move{Plays: env.Played.Plays}
	}
	depth := ""
	if env.Depth != nil {
		depth = *env.Depth
	}
	ranked := env.Ranked != nil && *env.Ranked
	return board, played, limit, depth, mode, ranked, nil
}

func diceOK(d [2]int) bool {
	return d[0] >= 1 && d[0] <= 6 && d[1] >= 1 && d[1] <= 6
}

// assembleAnalysis builds the cubeless response. limit <= 0 returns every
// candidate. A played move outside limit is still included, in rank order.
// Empty depth is RankedStaticMoves. A ladder id is RankedSearchMoves.
func assembleAnalysis(ctx context.Context, b bg.Board, played *bg.Move, limit int, depth string) (analyzeResponse, error) {
	resp, _, err := assembleAnalysisCached(ctx, b, played, limit, depth)
	return resp, err
}

var rankAnalyze = rankAnalyzeCandidates

func rankAnalyzeCandidates(ctx context.Context, b bg.Board, depth string) ([]bg.CandidateAnalysis, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if depth == "" {
		return bg.RankedStaticMoves(b), nil
	}
	d, err := bg.ParseDifficulty(depth)
	if err != nil {
		return nil, err
	}
	ranked, err := bg.RankedSearchMoves(ctx, b, d)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return ranked, nil
}

func canonicalAnalyzeDepth(depth string) (string, error) {
	if depth == "" {
		return "", nil
	}
	d, err := bg.ParseDifficulty(depth)
	if err != nil {
		return "", err
	}
	return d.String(), nil
}

func assembleAnalysisCached(ctx context.Context, b bg.Board, played *bg.Move, limit int, depth string) (analyzeResponse, string, error) {
	if err := ctx.Err(); err != nil {
		return analyzeResponse{}, pipCacheMiss, err
	}
	depthID, err := canonicalAnalyzeDepth(depth)
	if err != nil {
		return analyzeResponse{}, pipCacheMiss, err
	}
	key := analyzeCacheKey{xgid: bg.EncodeXGID(&b), depth: depthID, limit: limit}
	cache := getAnalyzeCache()
	if ranked, ok := cache.get(key); ok {
		resp, err := analysisFromRanked(b, played, limit, ranked)
		return resp, pipCacheHit, err
	}
	ranked, err := rankAnalyze(ctx, b, depth)
	if err != nil {
		return analyzeResponse{}, pipCacheMiss, err
	}
	if err := ctx.Err(); err != nil {
		return analyzeResponse{}, pipCacheMiss, err
	}
	if analyzeCacheStoresDepth(depthID) {
		cache.put(key, ranked)
	}
	resp, err := analysisFromRanked(b, played, limit, ranked)
	return resp, pipCacheMiss, err
}

func analysisFromRanked(b bg.Board, played *bg.Move, limit int, ranked []bg.CandidateAnalysis) (analyzeResponse, error) {
	end := len(ranked)
	if limit > 0 && limit < end {
		end = limit
	}
	playedAt := -1
	if played != nil {
		if len(ranked) == 0 {
			return analyzeResponse{}, errPlayedIllegal
		}
		idx, ok := bg.CandidateIndex(b, ranked, *played)
		if !ok {
			return analyzeResponse{}, errPlayedIllegal
		}
		if idx >= end {
			end = idx + 1
		}
		playedAt = idx
	}

	resp := analyzeResponse{
		EquityType: equityTypeCubeless,
		Candidates: make([]analyzeCandidate, 0, end),
		BestIndex:  -1,
		choices:    len(ranked),
	}
	if len(ranked) > 1 {
		resp.equityGap = ranked[1].Loss
	}
	if end == 0 {
		return resp, nil
	}
	resp.BestIndex = 0
	shown := ranked[:end]
	bestEq := sideEquity(shown[0].Equity, b.Turn)
	for _, c := range shown {
		eq := sideEquity(c.Equity, b.Turn)
		loss := bestEq - eq
		win, gammon, backgammon := sideOutcomes(c.Probs, b.Turn)
		plays := c.Move.Plays
		if plays == nil {
			plays = []bg.Play{}
		}
		resp.Candidates = append(resp.Candidates, analyzeCandidate{
			Plays:      plays,
			Notation:   moveNotation(c.Move, b.Turn),
			Equity:     eq,
			Loss:       loss,
			Win:        win,
			Gammon:     gammon,
			Backgammon: backgammon,
			Grade:      bg.GradeLabel(loss),
		})
	}
	if playedAt >= 0 {
		idx := playedAt
		resp.PlayedIndex = &idx
	}
	return resp, nil
}

func sideEquity(whiteEq float64, side bg.Color) float64 {
	if side == bg.Black {
		return -whiteEq
	}
	return whiteEq
}

func sideOutcomes(p bg.Probs, side bg.Color) (win, gammon, backgammon float64) {
	if side == bg.Black {
		return 1 - p.Win, p.LoseGammon, p.LoseBg
	}
	return p.Win, p.Gammon, p.Bg
}

func moveNotation(m bg.Move, side bg.Color) string {
	if len(m.Plays) == 0 {
		return ""
	}
	parts := make([]string, len(m.Plays))
	for i, p := range m.Plays {
		parts[i] = fromPoint(p.From, side) + "/" + toPoint(p.To, side)
	}
	return strings.Join(parts, " ")
}

func fromPoint(pt int8, side bg.Color) string {
	if pt == 0 {
		return "bar"
	}
	return pointLabel(pt, side)
}

func toPoint(pt int8, side bg.Color) string {
	if pt == 0 {
		return "off"
	}
	return pointLabel(pt, side)
}

func pointLabel(pt int8, side bg.Color) string {
	n := int(pt)
	if side == bg.Black {
		n = 25 - n
	}
	return strconv.Itoa(n)
}
