package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
)

// moneyTakeXGID is a Jacoby money race inside the take window. White is ahead
// (5 off, 5 on the 4-point and 5 on the 6-point) against Black's 5 off with 5
// on the 18 and 20. Not both-all-home, so EPC race eval applies. EvaluateCube
// is double-take.
const moneyTakeXGID = "XGID=----E-E-----------e-e-----:0:0:1:00:0:0:1:0:10"

func TestQuizCubeNextHidesMarket(t *testing.T) {
	assertMoneyTake(t)

	h := New(nil).Handler()
	empty := doJSON(t, h, http.MethodGet, "/api/v1/quiz/next?kind=cube", nil)
	if empty.Code != http.StatusNoContent || empty.Body.Len() != 0 {
		t.Fatalf("empty store %d %s", empty.Code, empty.Body.Bytes())
	}

	h = newHistoryHandler(t, nil)
	empty = doJSON(t, h, http.MethodGet, "/api/v1/quiz/next?kind=cube", nil)
	if empty.Code != http.StatusNoContent || empty.Body.Len() != 0 {
		t.Fatalf("empty bank %d %s", empty.Code, empty.Body.Bytes())
	}
	emptyMode := doJSON(t, h, http.MethodGet, "/api/v1/quiz/next?mode=cube", nil)
	if emptyMode.Code != http.StatusNoContent {
		t.Fatalf("mode=cube empty %d %s", emptyMode.Code, emptyMode.Body.Bytes())
	}

	h = newHistoryHandler(t, func(t *testing.T, database *db.DB) {
		t.Helper()
		if err := database.AddQuizCubePosition(moneyTakeXGID, db.CubePromptDouble); err != nil {
			t.Fatal(err)
		}
	})
	for _, path := range []string{"/api/v1/quiz/next?kind=cube", "/api/v1/quiz/next?mode=cube"} {
		rec := doJSON(t, h, http.MethodGet, path, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status %d %s", path, rec.Code, rec.Body.Bytes())
		}
		var raw map[string]json.RawMessage
		if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
			t.Fatal(err)
		}
		for _, key := range []string{"noDouble", "doubleTake", "doublePass", "action", "equityType"} {
			if _, ok := raw[key]; ok {
				t.Fatalf("%s leaked market field %s: %s", path, key, rec.Body.Bytes())
			}
		}
		if raw["xgid"] == nil || raw["kind"] == nil || raw["prompt"] == nil || raw["id"] == nil {
			t.Fatalf("%s body %s, want id, xgid, kind, prompt", path, rec.Body.Bytes())
		}
		var got quizCubeNextResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if got.ID == 0 || got.XGID != moneyTakeXGID || got.Kind != quizKindCube || got.Prompt != db.CubePromptDouble {
			t.Fatalf("%s got %+v", path, got)
		}
	}

	unknown := doJSON(t, h, http.MethodGet, "/api/v1/quiz/next?kind=rollout", nil)
	if unknown.Code != http.StatusBadRequest {
		t.Fatalf("kind=rollout %d %s", unknown.Code, unknown.Body.Bytes())
	}
}

func TestQuizCubeAnswerGradesMoneyTake(t *testing.T) {
	assertMoneyTake(t)
	h := New(nil).Handler()

	double := postQuiz(t, h, mustJSON(t, map[string]any{"xgid": moneyTakeXGID, "action": "double"}))
	if double.Code != http.StatusOK {
		t.Fatalf("double %d %s", double.Code, double.Body.Bytes())
	}
	var got quizAnswerResponse
	if err := json.Unmarshal(double.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Rank != 1 || got.Loss != 0 || got.Grade != "top" || got.Best != cubeQuizDouble {
		t.Fatalf("double grade %+v, want rank 1 loss 0 best double", got)
	}
	if got.Rating != nil || got.RatingChange != nil {
		t.Fatalf("cube grade should not rate: %+v", got)
	}

	noDouble := postQuiz(t, h, mustJSON(t, map[string]any{"xgid": moneyTakeXGID, "action": "no-double"}))
	if noDouble.Code != http.StatusOK {
		t.Fatalf("no-double %d %s", noDouble.Code, noDouble.Body.Bytes())
	}
	if err := json.Unmarshal(noDouble.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Rank != 2 || got.Loss <= 0 || got.Best != cubeQuizDouble {
		t.Fatalf("no-double grade %+v, want rank 2 and a loss versus double", got)
	}
	if got.Grade != bg.GradeLabel(got.Loss) {
		t.Fatalf("grade %q, want %q", got.Grade, bg.GradeLabel(got.Loss))
	}

	alias := postQuiz(t, h, mustJSON(t, map[string]any{"xgid": moneyTakeXGID, "action": "no double"}))
	if alias.Code != http.StatusOK {
		t.Fatalf("no double alias %d %s", alias.Code, alias.Body.Bytes())
	}

	h = newHistoryHandler(t, func(t *testing.T, database *db.DB) {
		t.Helper()
		if err := database.AddQuizCubePosition(moneyTakeXGID, db.CubePromptDouble); err != nil {
			t.Fatal(err)
		}
	})
	next := doJSON(t, h, http.MethodGet, "/api/v1/quiz/next?kind=cube", nil)
	if next.Code != http.StatusOK {
		t.Fatalf("next %d %s", next.Code, next.Body.Bytes())
	}
	var pos quizCubeNextResponse
	if err := json.Unmarshal(next.Body.Bytes(), &pos); err != nil {
		t.Fatal(err)
	}
	banked := postQuiz(t, h, mustJSON(t, map[string]any{
		"id":     pos.ID,
		"xgid":   "not-the-stored-row",
		"action": "double",
	}))
	if banked.Code != http.StatusOK {
		t.Fatalf("banked %d %s", banked.Code, banked.Body.Bytes())
	}
	if err := json.Unmarshal(banked.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Rank != 1 || got.Best != cubeQuizDouble {
		t.Fatalf("banked used posted xgid: %+v", got)
	}

	take := postQuiz(t, h, mustJSON(t, map[string]any{"xgid": moneyTakeXGID, "action": "take"}))
	if take.Code != http.StatusOK {
		t.Fatalf("take %d %s", take.Code, take.Body.Bytes())
	}
	if err := json.Unmarshal(take.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Rank != 1 || got.Loss != 0 || got.Best != cubeQuizTake {
		t.Fatalf("take grade %+v, want rank 1 best take", got)
	}
	drop := postQuiz(t, h, mustJSON(t, map[string]any{"xgid": moneyTakeXGID, "action": "drop"}))
	if drop.Code != http.StatusOK {
		t.Fatalf("drop %d %s", drop.Code, drop.Body.Bytes())
	}
	if err := json.Unmarshal(drop.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Rank != 2 || got.Loss <= 0 || got.Best != cubeQuizTake {
		t.Fatalf("drop grade %+v, want rank 2 versus take", got)
	}

	beaver := postQuiz(t, h, mustJSON(t, map[string]any{"xgid": moneyTakeXGID, "action": "beaver"}))
	if beaver.Code != http.StatusBadRequest {
		t.Fatalf("beaver %d %s", beaver.Code, beaver.Body.Bytes())
	}
	if !strings.Contains(beaver.Body.String(), "beavers are not allowed") {
		t.Fatalf("beaver body %s", beaver.Body.Bytes())
	}

	rolled := "XGID=----E-E-----------e-e-----:0:0:1:31:0:0:1:0:10"
	pre := postQuiz(t, h, mustJSON(t, map[string]any{"xgid": rolled, "action": "double"}))
	if pre.Code != http.StatusBadRequest || !strings.Contains(pre.Body.String(), "before the roll") {
		t.Fatalf("rolled %d %s", pre.Code, pre.Body.Bytes())
	}

	both := postQuiz(t, h, mustJSON(t, map[string]any{
		"xgid":   moneyTakeXGID,
		"action": "double",
		"plays":  []bg.Play{{From: 8, To: 5}},
	}))
	if both.Code != http.StatusBadRequest || !strings.Contains(both.Body.String(), "does not grade a move") {
		t.Fatalf("plays %d %s", both.Code, both.Body.Bytes())
	}

	wrong := postQuiz(t, h, mustJSON(t, map[string]any{
		"id":     pos.ID,
		"action": "take",
	}))
	if wrong.Code != http.StatusBadRequest || !strings.Contains(wrong.Body.String(), "no-double or double") {
		t.Fatalf("take on double prompt %d %s", wrong.Code, wrong.Body.Bytes())
	}
}

func assertMoneyTake(t *testing.T) {
	t.Helper()
	b, err := bg.ParseXGID(moneyTakeXGID)
	if err != nil {
		t.Fatal(err)
	}
	if b.Dice[0] != 0 || b.Dice[1] != 0 {
		t.Fatalf("reference is not pre-roll: %v", b.Dice)
	}
	if b.MatchLength != 0 || !b.Jacoby() {
		t.Fatalf("want Jacoby money, match %d jacoby %v", b.MatchLength, b.Jacoby())
	}
	got := bg.EvaluateCube(&b)
	if got.Action != bg.ActionDoubleTake {
		t.Fatalf("action %s, want %s (nd %.3f dt %.3f dp %.3f)", got.Action, bg.ActionDoubleTake, got.NoDouble, got.DoubleTake, got.DoublePass)
	}
}
