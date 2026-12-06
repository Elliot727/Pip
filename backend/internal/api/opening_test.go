package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
)

func TestOpeningTrainer(t *testing.T) {
	h := New(nil).Handler()

	t.Run("3-1 by dice", func(t *testing.T) {
		got := getOpening(t, h, "/api/v1/trainer/opening?d1=3&d2=1")
		if got.Dice != [2]int{3, 1} || got.Index != 1 || got.Count != 15 {
			t.Fatalf("meta %+v", got)
		}
		if len(got.Preferred) != 2 || got.Preferred[0] != (bg.Play{From: 8, To: 5}) || got.Preferred[1] != (bg.Play{From: 6, To: 5}) {
			t.Fatalf("preferred %+v", got.Preferred)
		}
		if got.Note == "" {
			t.Fatal("missing note")
		}
		if !hasOpeningRun(got.LegalMoves) {
			t.Fatalf("legal moves missing 8/5 6/5, got %+v", got.LegalMoves)
		}
	})

	t.Run("3-1 swapped dice", func(t *testing.T) {
		got := getOpening(t, h, "/api/v1/trainer/opening?d1=1&d2=3")
		if got.Dice != [2]int{3, 1} || got.Index != 1 {
			t.Fatalf("swapped %+v", got)
		}
	})

	t.Run("index 0 is 2-1 with alternatives", func(t *testing.T) {
		got := getOpening(t, h, "/api/v1/trainer/opening?index=0")
		if got.Dice != [2]int{2, 1} || got.Index != 0 {
			t.Fatalf("index 0 %+v", got)
		}
		if len(got.Alternatives) != 1 || len(got.Alternatives[0]) != 2 {
			t.Fatalf("alternatives %+v", got.Alternatives)
		}
	})

	t.Run("default is index 0", func(t *testing.T) {
		got := getOpening(t, h, "/api/v1/trainer/opening")
		if got.Index != 0 || got.Dice != [2]int{2, 1} {
			t.Fatalf("default %+v", got)
		}
	})

	t.Run("doubles 400", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/trainer/opening?d1=3&d2=3", nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status %d, want 400, body %s", rec.Code, rec.Body.Bytes())
		}
	})

	t.Run("bad index 400", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/trainer/opening?index=15", nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status %d, want 400, body %s", rec.Code, rec.Body.Bytes())
		}
	})
}

func getOpening(t *testing.T, h http.Handler, path string) openingTrainerResponse {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("%s status %d, body %s", path, rec.Code, rec.Body.Bytes())
	}
	var got openingTrainerResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	return got
}
