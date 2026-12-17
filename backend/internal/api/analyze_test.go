package api

import (
	"bytes"
	"context"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/game"
	"github.com/Elliot727/pip-backend/internal/rating"
)

func TestCandidateLossesAreOrdered(t *testing.T) {
	b := bg.NewStartingBoard()
	b.Turn = bg.White
	b.SetDice(3, 1)
	resp, err := assembleAnalysis(context.Background(), b, nil, 0, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Candidates) < 2 {
		t.Fatalf("candidates %d, want at least 2", len(resp.Candidates))
	}
	best := resp.Candidates[0].Equity
	for i, c := range resp.Candidates {
		if math.Abs(c.Loss-(best-c.Equity)) > 1e-12 {
			t.Fatalf("candidate %d loss %v, want best-equity %v", i, c.Loss, best-c.Equity)
		}
		if c.Grade != bg.GradeLabel(c.Loss) {
			t.Fatalf("candidate %d grade %q, want %q", i, c.Grade, bg.GradeLabel(c.Loss))
		}
		if i == 0 {
			if c.Loss != 0 {
				t.Fatalf("best loss %v, want 0", c.Loss)
			}
			continue
		}
		if c.Loss < resp.Candidates[i-1].Loss {
			t.Fatalf("loss decreased at %d: %v then %v", i, resp.Candidates[i-1].Loss, c.Loss)
		}
	}
}

func TestAnalyze(t *testing.T) {
	h := New(nil).Handler()
	opening := nestedOpening()
	blocked := nestedBlocked()

	b := bg.NewStartingBoard()
	b.Turn = bg.White
	xgid := bg.EncodeXGID(&b)

	cases := []struct {
		name    string
		body    any
		raw     string
		status  int
		wantErr string
		check   func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name:   "opening 3-1 top is 8/5 6/5",
			body:   opening,
			status: http.StatusOK,
			check: func(t *testing.T, rec *httptest.ResponseRecorder) {
				resp := decodeAnalyze(t, rec)
				if resp.EquityType != equityTypeCubeless {
					t.Fatalf("equityType %q", resp.EquityType)
				}
				if len(resp.Candidates) == 0 || resp.Candidates[0].Notation != "8/5 6/5" {
					t.Fatalf("top %q, want 8/5 6/5", notationAt(resp, 0))
				}
				if resp.BestIndex != 0 {
					t.Fatalf("bestIndex %d", resp.BestIndex)
				}
				if resp.PlayedIndex != nil {
					t.Fatal("playedIndex set without played")
				}
			},
		},
		{
			name: "xgid opening 3-1 top is 8/5 6/5",
			body: map[string]any{
				"xgid":  xgid,
				"dice":  []int{3, 1},
				"depth": "basic",
			},
			status: http.StatusOK,
			check: func(t *testing.T, rec *httptest.ResponseRecorder) {
				resp := decodeAnalyze(t, rec)
				if len(resp.Candidates) == 0 || resp.Candidates[0].Notation != "8/5 6/5" {
					t.Fatalf("top %q, want 8/5 6/5", notationAt(resp, 0))
				}
			},
		},
		{
			name:   "no legal move is empty",
			body:   blocked,
			status: http.StatusOK,
			check: func(t *testing.T, rec *httptest.ResponseRecorder) {
				resp := decodeAnalyze(t, rec)
				if len(resp.Candidates) != 0 {
					t.Fatalf("candidates %+v, want none", resp.Candidates)
				}
				if resp.EquityType != equityTypeCubeless {
					t.Fatalf("equityType %q", resp.EquityType)
				}
			},
		},
		{
			name:   "same input is deterministic",
			body:   opening,
			status: http.StatusOK,
			check: func(t *testing.T, rec *httptest.ResponseRecorder) {
				again := postAnalyze(t, h, mustJSON(t, opening), context.Background())
				if again.Code != http.StatusOK {
					t.Fatalf("second status %d body %s", again.Code, again.Body.Bytes())
				}
				if rec.Body.String() != again.Body.String() {
					t.Fatalf("outputs differ\n%s\n%s", rec.Body.String(), again.Body.String())
				}
			},
		},
		{
			name: "bad position is 400",
			body: func() map[string]any {
				body := flatOpening()
				points := body["points"].([]int)
				body["points"] = points[:24]
				return body
			}(),
			status:  http.StatusBadRequest,
			wantErr: "points must have length 25",
		},
		{
			name:    "invalid json is 400",
			raw:     "{",
			status:  http.StatusBadRequest,
			wantErr: "invalid json",
		},
		{
			name: "unknown depth is 400",
			body: func() map[string]any {
				body := nestedOpening()
				body["depth"] = "ply9"
				return body
			}(),
			status:  http.StatusBadRequest,
			wantErr: "unknown difficulty",
		},
		{
			name: "played outside limit is included",
			body: func() map[string]any {
				body := nestedOpening()
				body["limit"] = 1
				body["played"] = map[string]any{
					"plays": []map[string]int{{"from": 13, "to": 10}, {"from": 24, "to": 23}},
				}
				return body
			}(),
			status: http.StatusOK,
			check: func(t *testing.T, rec *httptest.ResponseRecorder) {
				resp := decodeAnalyze(t, rec)
				if len(resp.Candidates) < 2 {
					t.Fatalf("candidates %d, want played beyond limit included", len(resp.Candidates))
				}
				if resp.Candidates[0].Notation != "8/5 6/5" {
					t.Fatalf("top %q", resp.Candidates[0].Notation)
				}
				if resp.PlayedIndex == nil || *resp.PlayedIndex <= 0 || *resp.PlayedIndex >= len(resp.Candidates) {
					t.Fatalf("playedIndex %v len %d", resp.PlayedIndex, len(resp.Candidates))
				}
				got := resp.Candidates[*resp.PlayedIndex]
				if got.Notation != "13/10 24/23" && got.Notation != "24/23 13/10" {
					t.Fatalf("played notation %q", got.Notation)
				}
				if got.Loss <= 0 || got.Grade != bg.GradeLabel(got.Loss) {
					t.Fatalf("played loss %v grade %q", got.Loss, got.Grade)
				}
			},
		},
		{
			name:   "black opening 3-1 ranks 8/5 6/5 first",
			body:   nestedBlackOpening(),
			status: http.StatusOK,
			check: func(t *testing.T, rec *httptest.ResponseRecorder) {
				resp := decodeAnalyze(t, rec)
				if len(resp.Candidates) < 2 {
					t.Fatalf("candidates %d, want a ranking", len(resp.Candidates))
				}
				if resp.BestIndex != 0 {
					t.Fatalf("bestIndex %d", resp.BestIndex)
				}
				top := resp.Candidates[0]
				if len(top.Plays) != 2 || top.Plays[0] != (bg.Play{From: 17, To: 20}) || top.Plays[1] != (bg.Play{From: 19, To: 20}) {
					t.Fatalf("top plays %+v, want 17/20 19/20", top.Plays)
				}
				if top.Notation != "8/5 6/5" {
					t.Fatalf("top %q, want 8/5 6/5", top.Notation)
				}
				if top.Loss != 0 {
					t.Fatalf("best loss %v, want 0", top.Loss)
				}
				best := top.Equity
				for i, c := range resp.Candidates {
					if c.Notation != blackMoveNotation(c.Plays) {
						t.Fatalf("candidate %d notation %q, want %q for %+v", i, c.Notation, blackMoveNotation(c.Plays), c.Plays)
					}
					if math.Abs(c.Loss-(best-c.Equity)) > 1e-9 {
						t.Fatalf("candidate %d loss %v, want %v", i, c.Loss, best-c.Equity)
					}
					if i == 0 {
						continue
					}
					prev := resp.Candidates[i-1]
					if c.Equity > prev.Equity+1e-12 {
						t.Fatalf("equity rose at %d: %v then %v", i, prev.Equity, c.Equity)
					}
					if c.Loss+1e-12 < prev.Loss {
						t.Fatalf("loss fell at %d: %v then %v", i, prev.Loss, c.Loss)
					}
				}
			},
		},
		{
			name:   "canceled context times out",
			body:   opening,
			status: http.StatusGatewayTimeout,
			check: func(t *testing.T, rec *httptest.ResponseRecorder) {
				var resp struct {
					Error string `json:"error"`
				}
				if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
					t.Fatal(err)
				}
				if resp.Error != "analysis timed out" {
					t.Fatalf("error %q", resp.Error)
				}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var raw []byte
			if tc.raw != "" {
				raw = []byte(tc.raw)
			} else {
				raw = mustJSON(t, tc.body)
			}
			ctx := context.Background()
			if tc.name == "canceled context times out" {
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(context.Background())
				cancel()
			}
			rec := postAnalyze(t, h, raw, ctx)
			if rec.Code != tc.status {
				t.Fatalf("status %d, want %d, body %s", rec.Code, tc.status, rec.Body.Bytes())
			}
			if tc.wantErr != "" {
				var resp struct {
					Error string `json:"error"`
				}
				if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(resp.Error, tc.wantErr) {
					t.Fatalf("error %q, want substring %q", resp.Error, tc.wantErr)
				}
			}
			if tc.check != nil {
				tc.check(t, rec)
			}
		})
	}
}

func nestedOpening() map[string]any {
	return map[string]any{
		"position": flatOpening(),
	}
}

func flatOpening() map[string]any {
	b := bg.NewStartingBoard()
	points := make([]int, 25)
	for i := 1; i <= 24; i++ {
		points[i] = int(b.Points[i])
	}
	return map[string]any{
		"points":   points,
		"barWhite": 0,
		"barBlack": 0,
		"offWhite": 0,
		"offBlack": 0,
		"turn":     "white",
		"dice":     []int{3, 1},
	}
}

func nestedBlackOpening() map[string]any {
	body := flatOpening()
	body["turn"] = "black"
	return map[string]any{
		"position": body,
	}
}

// blackMoveNotation is Black's point labels for a play list: bar/off stay,
// and every other point is 25 minus the internal index.
func blackMoveNotation(plays []bg.Play) string {
	parts := make([]string, len(plays))
	for i, p := range plays {
		parts[i] = blackPoint(p.From, true) + "/" + blackPoint(p.To, false)
	}
	return strings.Join(parts, " ")
}

func blackPoint(pt int8, from bool) string {
	if pt == 0 {
		if from {
			return "bar"
		}
		return "off"
	}
	return strconv.Itoa(25 - int(pt))
}

func nestedBlocked() map[string]any {
	points := make([]int, 25)
	for p := 19; p <= 24; p++ {
		points[p] = -2
	}
	points[12] = -3
	return map[string]any{
		"position": map[string]any{
			"points":   points,
			"barWhite": 1,
			"barBlack": 0,
			"offWhite": 14,
			"offBlack": 0,
			"turn":     "white",
			"dice":     []int{3, 1},
		},
	}
}

func postAnalyze(t *testing.T, h http.Handler, raw []byte, ctx context.Context) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/analyze", bytes.NewReader(raw)).WithContext(ctx)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func decodeAnalyze(t *testing.T, rec *httptest.ResponseRecorder) analyzeResponse {
	t.Helper()
	var resp analyzeResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	return resp
}

func TestAnalyzeCubeMode(t *testing.T) {
	h := New(nil).Handler()
	opening := "XGID=-b----E-C---eE---c-e----B-:0:0:1:00:0:0:0:0:10"
	tooGood := "XGID=bBBCCCB-----e----e-c------:1:1:1:00:0:0:0:0:10"
	match := "XGID=-b----E-C---dE---c-e----B-:0:0:1:00:1:2:0:3:10"

	rec := postAnalyze(t, h, mustJSON(t, map[string]any{"xgid": opening, "mode": "cube"}), context.Background())
	if rec.Code != http.StatusOK {
		t.Fatalf("opening %d %s", rec.Code, rec.Body.String())
	}
	var cube cubeDecisionResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &cube); err != nil {
		t.Fatal(err)
	}
	if cube.EquityType != equityTypeCubeMoney || cube.Action != bg.ActionNoDouble || cube.DoublePass != 1 {
		t.Fatalf("opening market %+v", cube)
	}
	if math.Abs(cube.X-bg.JanowskiCubeLife) > 1e-12 || cube.TakePoint <= 0 || cube.CashPoint <= cube.TakePoint {
		t.Fatalf("opening x/take/cash %+v", cube)
	}
	if _, err := json.Marshal(cube); err != nil {
		t.Fatal(err)
	}

	rec = postAnalyze(t, h, mustJSON(t, map[string]any{"xgid": tooGood, "mode": "cube"}), context.Background())
	if rec.Code != http.StatusOK {
		t.Fatalf("too good %d %s", rec.Code, rec.Body.String())
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &cube); err != nil {
		t.Fatal(err)
	}
	if cube.Action != bg.ActionTooGood || cube.EquityType != equityTypeCubeMoney || cube.DoublePass != 1 {
		t.Fatalf("too good market %+v", cube)
	}

	rec = postAnalyze(t, h, mustJSON(t, map[string]any{"xgid": match, "mode": "cube"}), context.Background())
	if rec.Code != http.StatusOK {
		t.Fatalf("match %d %s", rec.Code, rec.Body.String())
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &cube); err != nil {
		t.Fatal(err)
	}
	if cube.EquityType != equityTypeCubeMatch || cube.Action != bg.ActionDoubleTake || math.Abs(cube.DoublePass-0.5) > 1e-9 {
		t.Fatalf("match market %+v", cube)
	}

	rec = postAnalyze(t, h, mustJSON(t, map[string]any{"xgid": opening, "dice": []int{3, 1}, "mode": "cube"}), context.Background())
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("dice status %d %s", rec.Code, rec.Body.String())
	}
	rec = postAnalyze(t, h, mustJSON(t, map[string]any{"xgid": opening, "mode": "rollout"}), context.Background())
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("mode status %d %s", rec.Code, rec.Body.String())
	}

	board, err := bg.ParseXGID(match)
	if err != nil {
		t.Fatal(err)
	}
	nested := postAnalyze(t, h, mustJSON(t, map[string]any{
		"position": positionFromBoard(board),
		"mode":     "cube",
	}), context.Background())
	if nested.Code != http.StatusOK {
		t.Fatalf("json nested %d %s", nested.Code, nested.Body.String())
	}
	if err := json.Unmarshal(nested.Body.Bytes(), &cube); err != nil {
		t.Fatal(err)
	}
	if cube.EquityType != equityTypeCubeMatch || cube.Action != bg.ActionDoubleTake || math.Abs(cube.DoublePass-0.5) > 1e-9 {
		t.Fatalf("json nested market %+v", cube)
	}

	flat := positionFromBoard(board)
	flatBody := map[string]any{
		"points":      flat.Points,
		"barWhite":    flat.BarWhite,
		"barBlack":    flat.BarBlack,
		"offWhite":    flat.OffWhite,
		"offBlack":    flat.OffBlack,
		"turn":        flat.Turn,
		"dice":        []int{0, 0},
		"cubeValue":   flat.CubeValue,
		"cubeOwner":   flat.CubeOwner,
		"matchLength": flat.MatchLength,
		"scoreWhite":  flat.ScoreWhite,
		"scoreBlack":  flat.ScoreBlack,
		"crawford":    flat.Crawford,
		"mode":        "cube",
	}
	flatRec := postAnalyze(t, h, mustJSON(t, flatBody), context.Background())
	if flatRec.Code != http.StatusOK {
		t.Fatalf("json flat %d %s", flatRec.Code, flatRec.Body.String())
	}
	if err := json.Unmarshal(flatRec.Body.Bytes(), &cube); err != nil {
		t.Fatal(err)
	}
	if cube.EquityType != equityTypeCubeMatch || cube.Action != bg.ActionDoubleTake || math.Abs(cube.DoublePass-0.5) > 1e-9 {
		t.Fatalf("json flat market %+v", cube)
	}
}

func TestAnalyzeQuizRating(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pip.db")
	database, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	before, err := database.QuizRating(rating.HumanID)
	if err != nil {
		t.Fatal(err)
	}
	if before != rating.DefaultQuizRating {
		t.Fatalf("new player rating %v, want %v", before, rating.DefaultQuizRating)
	}
	h := New(game.NewStore(database)).Handler()

	plain := postAnalyze(t, h, mustJSON(t, nestedOpening()), context.Background())
	if plain.Code != http.StatusOK {
		t.Fatalf("status %d %s", plain.Code, plain.Body.Bytes())
	}
	if strings.Contains(plain.Body.String(), `"rating"`) {
		t.Fatalf("ungraded analyze returned a rating: %s", plain.Body.String())
	}

	body := nestedOpening()
	body["played"] = map[string]any{
		"plays": []bg.Play{{From: 8, To: 5}, {From: 6, To: 5}},
	}
	unranked := postAnalyze(t, h, mustJSON(t, body), context.Background())
	if unranked.Code != http.StatusOK {
		t.Fatalf("status %d %s", unranked.Code, unranked.Body.Bytes())
	}
	if strings.Contains(unranked.Body.String(), `"rating"`) {
		t.Fatalf("played without ranked returned a rating: %s", unranked.Body.String())
	}
	if n := countAttempts(t, database); n != 0 {
		t.Fatalf("attempts %d, want 0", n)
	}
	if got, err := database.QuizRating(rating.HumanID); err != nil || got != before {
		t.Fatalf("rating %v err %v, want unchanged %v", got, err, before)
	}

	body["ranked"] = true
	rec := postAnalyze(t, h, mustJSON(t, body), context.Background())
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d %s", rec.Code, rec.Body.Bytes())
	}
	resp := decodeAnalyze(t, rec)
	if resp.EquityType != equityTypeCubeless || resp.BestIndex != 0 || resp.PlayedIndex == nil || *resp.PlayedIndex != 0 {
		t.Fatalf("ranking %+v", resp)
	}
	played := resp.Candidates[*resp.PlayedIndex]
	if played.Notation != "8/5 6/5" || played.Loss != 0 || played.Grade != "top" {
		t.Fatalf("played %+v", played)
	}
	if resp.Rating == nil || resp.RatingChange == nil || resp.Rated == nil || !*resp.Rated {
		t.Fatalf("missing rating fields %+v", resp)
	}
	if *resp.RatingChange < 0 || *resp.Rating < before {
		t.Fatalf("top move lowered rating to %v (%v)", *resp.Rating, *resp.RatingChange)
	}

	board := bg.NewStartingBoard()
	board.Turn = bg.White
	board.SetDice(3, 1)
	ranked := bg.RankedStaticMoves(board)
	gap := 0.0
	if len(ranked) > 1 {
		gap = ranked[1].Loss
	}
	want, wantChange, err := rating.UpdateQuizRating(before, rating.PositionDifficulty(gap), played.Loss, len(ranked))
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(*resp.Rating-want) > 1e-9 || math.Abs(*resp.RatingChange-wantChange) > 1e-9 {
		t.Fatalf("rating %v change %v, want %v %v", *resp.Rating, *resp.RatingChange, want, wantChange)
	}

	attempts, err := database.ListQuizAttempts(rating.HumanID)
	if err != nil {
		t.Fatal(err)
	}
	if len(attempts) != 1 {
		t.Fatalf("attempts %+v, want one row for one graded answer", attempts)
	}
	got := attempts[0]
	if got.Dice != "3,1" || got.Move != played.Notation || got.EquityLoss != played.Loss || got.RatingBefore != before || math.Abs(got.RatingAfter-*resp.Rating) > 1e-9 || got.PlayedAt == 0 || !strings.HasPrefix(got.XGID, "XGID=") {
		t.Fatalf("attempt %+v", got)
	}

	again := postAnalyze(t, h, mustJSON(t, body), context.Background())
	if again.Code != http.StatusOK {
		t.Fatalf("second status %d %s", again.Code, again.Body.Bytes())
	}
	againResp := decodeAnalyze(t, again)
	if againResp.Rated == nil || *againResp.Rated || againResp.RatingChange == nil || *againResp.RatingChange != 0 {
		t.Fatalf("repeat %+v", againResp)
	}
	if n := countAttempts(t, database); n != 1 {
		t.Fatalf("attempts %d, want no second row", n)
	}

	stored, err := database.QuizRating(rating.HumanID)
	if err != nil {
		t.Fatal(err)
	}
	if againResp.Rating == nil || math.Abs(*againResp.Rating-stored) > 1e-9 {
		t.Fatalf("repeat rating %v, stored %v", againResp.Rating, stored)
	}
	forced := postAnalyze(t, h, mustJSON(t, forcedRankedBody(t)), context.Background())
	if forced.Code != http.StatusOK {
		t.Fatalf("forced status %d %s", forced.Code, forced.Body.Bytes())
	}
	forcedResp := decodeAnalyze(t, forced)
	if forcedResp.Rating == nil || forcedResp.RatingChange == nil || forcedResp.Rated == nil || !*forcedResp.Rated || *forcedResp.RatingChange != 0 || math.Abs(*forcedResp.Rating-stored) > 1e-9 {
		t.Fatalf("forced response rating %v change %v rated %v, stored %v", forcedResp.Rating, forcedResp.RatingChange, forcedResp.Rated, stored)
	}
	attempts, err = database.ListQuizAttempts(rating.HumanID)
	if err != nil {
		t.Fatal(err)
	}
	if len(attempts) != 2 {
		t.Fatalf("attempts %d, want opening plus forced", len(attempts))
	}
	last := attempts[1]
	if last.RatingBefore != last.RatingAfter || math.Abs(last.RatingAfter-stored) > 1e-9 {
		t.Fatalf("forced attempt %+v, stored %v", last, stored)
	}

	quizRec := postQuiz(t, h, mustJSON(t, quizBody(quizOpeningXGID(), [2]int{3, 1}, []bg.Play{{From: 8, To: 5}, {From: 6, To: 5}})))
	if quizRec.Code != http.StatusOK {
		t.Fatalf("quiz status %d %s", quizRec.Code, quizRec.Body.Bytes())
	}
	if strings.Contains(quizRec.Body.String(), `"rating"`) {
		t.Fatalf("non-bank quiz answer returned a rating: %s", quizRec.Body.String())
	}
	var quizResp quizAnswerResponse
	if err := json.Unmarshal(quizRec.Body.Bytes(), &quizResp); err != nil {
		t.Fatal(err)
	}
	if quizResp.Rank < 1 || quizResp.Grade == "" || quizResp.Rating != nil || quizResp.RatingChange != nil {
		t.Fatalf("quiz response %+v", quizResp)
	}
	if n := countAttempts(t, database); n != 2 {
		t.Fatalf("attempts %d, want no row for a position outside the bank", n)
	}

	final, err := database.QuizRating(rating.HumanID)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(final-stored) > 1e-9 {
		t.Fatalf("quiz rating %v, want unchanged %v", final, stored)
	}
	if err := database.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = reopened.Close() })
	saved, err := reopened.QuizRating(rating.HumanID)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(saved-final) > 1e-9 {
		t.Fatalf("saved %v, want %v", saved, final)
	}
	if n := countAttempts(t, reopened); n != 2 {
		t.Fatalf("reopened attempts %d", n)
	}
}

func TestAnalyzeRankedRepeatUnrated(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pip.db")
	database, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	h := New(game.NewStore(database)).Handler()
	before, err := database.QuizRating(rating.HumanID)
	if err != nil {
		t.Fatal(err)
	}

	best := rankedOpeningBody([]bg.Play{{From: 8, To: 5}, {From: 6, To: 5}})
	worse := rankedOpeningBody([]bg.Play{{From: 13, To: 10}, {From: 24, To: 23}})
	prev := before
	cases := []struct {
		name         string
		body         map[string]any
		wantRated    bool
		wantAttempts int
	}{
		{name: "first best", body: best, wantRated: true, wantAttempts: 1},
		{name: "same best again", body: best, wantRated: false, wantAttempts: 1},
		{name: "different move same position", body: worse, wantRated: false, wantAttempts: 1},
		{name: "different position", body: forcedRankedBody(t), wantRated: true, wantAttempts: 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := postAnalyze(t, h, mustJSON(t, tc.body), context.Background())
			if rec.Code != http.StatusOK {
				t.Fatalf("status %d %s", rec.Code, rec.Body.Bytes())
			}
			resp := decodeAnalyze(t, rec)
			if resp.Rating == nil || resp.RatingChange == nil || resp.Rated == nil || *resp.Rated != tc.wantRated {
				t.Fatalf("rating=%v change=%v rated=%v, want rated %v", resp.Rating, resp.RatingChange, resp.Rated, tc.wantRated)
			}
			if tc.wantRated && tc.wantAttempts == 1 {
				if *resp.RatingChange == 0 || *resp.Rating == prev {
					t.Fatalf("first should change rating: %v %v (was %v)", *resp.Rating, *resp.RatingChange, prev)
				}
			}
			if !tc.wantRated {
				if *resp.RatingChange != 0 || math.Abs(*resp.Rating-prev) > 1e-9 {
					t.Fatalf("repeat rating %v change %v, want unchanged %v", *resp.Rating, *resp.RatingChange, prev)
				}
			}
			if n := countAttempts(t, database); n != tc.wantAttempts {
				t.Fatalf("attempts %d, want %d", n, tc.wantAttempts)
			}
			stored, err := database.QuizRating(rating.HumanID)
			if err != nil || math.Abs(stored-*resp.Rating) > 1e-9 {
				t.Fatalf("stored %v response %v err %v", stored, *resp.Rating, err)
			}
			prev = *resp.Rating
		})
	}
}

func rankedOpeningBody(plays []bg.Play) map[string]any {
	body := nestedOpening()
	body["played"] = map[string]any{"plays": plays}
	body["ranked"] = true
	return body
}

func countAttempts(t *testing.T, database *db.DB) int {
	t.Helper()
	attempts, err := database.ListQuizAttempts(rating.HumanID)
	if err != nil {
		t.Fatal(err)
	}
	return len(attempts)
}

func forcedRankedBody(t *testing.T) map[string]any {
	t.Helper()
	board := bg.Board{BarWhite: 1, OffWhite: 14}
	board.Points[24] = -2
	board.Turn = bg.White
	board.SetDice(3, 1)
	moves := bg.RankedStaticMoves(board)
	if len(moves) != 1 || len(moves[0].Move.Plays) == 0 {
		t.Fatalf("forced position has %d moves", len(moves))
	}
	return map[string]any{
		"xgid":   bg.EncodeXGID(&board),
		"dice":   []int{3, 1},
		"ranked": true,
		"played": map[string]any{"plays": moves[0].Move.Plays},
	}
}

func notationAt(resp analyzeResponse, i int) string {
	if i >= len(resp.Candidates) {
		return ""
	}
	return resp.Candidates[i].Notation
}

func TestAnalyzeHonorsDepth(t *testing.T) {
	h := New(nil).Handler()
	b := bg.NewStartingBoard()
	b.Turn = bg.White
	body := map[string]any{
		"xgid": bg.EncodeXGID(&b),
		"dice": []int{5, 4},
	}

	omitted := postAnalyze(t, h, mustJSON(t, body), context.Background())
	if omitted.Code != http.StatusOK {
		t.Fatalf("omitted status %d %s", omitted.Code, omitted.Body.Bytes())
	}
	static := decodeAnalyze(t, omitted)
	if static.EquityType != equityTypeCubeless {
		t.Fatalf("omitted equityType %q", static.EquityType)
	}
	if notationAt(static, 0) != "24/20 20/15" {
		t.Fatalf("omitted top %q, want 24/20 20/15", notationAt(static, 0))
	}

	body["depth"] = "ply1-full"
	withDepth := postAnalyze(t, h, mustJSON(t, body), context.Background())
	if withDepth.Code != http.StatusOK {
		t.Fatalf("ply1-full status %d %s", withDepth.Code, withDepth.Body.Bytes())
	}
	ply := decodeAnalyze(t, withDepth)
	if ply.EquityType != equityTypeCubeless {
		t.Fatalf("ply1-full equityType %q", ply.EquityType)
	}
	if notationAt(ply, 0) != "13/8 13/9" {
		t.Fatalf("ply1-full top %q, want 13/8 13/9", notationAt(ply, 0))
	}
	if notationAt(ply, 0) == notationAt(static, 0) {
		t.Fatal("ply1-full matched omitted static ranking")
	}
	if ply.BestIndex != 0 || ply.Candidates[0].Loss != 0 {
		t.Fatalf("ply1-full bestIndex %d loss %v", ply.BestIndex, ply.Candidates[0].Loss)
	}
	for i, c := range ply.Candidates {
		if c.Grade != bg.GradeLabel(c.Loss) {
			t.Fatalf("candidate %d grade %q, want %q for loss %v", i, c.Grade, bg.GradeLabel(c.Loss), c.Loss)
		}
	}
}
