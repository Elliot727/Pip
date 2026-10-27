package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
)

func TestGradesEndpoint(t *testing.T) {
	h := New(nil).Handler()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/config/grades", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.Bytes())
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("content-type %q", got)
	}

	var raw []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
		t.Fatal(err)
	}
	if len(raw) != len(bg.GradeBands) {
		t.Fatalf("len %d want %d", len(raw), len(bg.GradeBands))
	}
	for i, band := range bg.GradeBands {
		if raw[i]["label"] != band.Label {
			t.Errorf("band %d label %#v want %q", i, raw[i]["label"], band.Label)
		}
		got, ok := raw[i]["maxLoss"]
		if !ok {
			t.Fatalf("band %d missing maxLoss", i)
		}
		if band.MaxLoss == nil {
			if got != nil {
				t.Errorf("band %d maxLoss = %#v, want null", i, got)
			}
			continue
		}
		num, ok := got.(float64)
		if !ok || num != *band.MaxLoss {
			t.Errorf("band %d maxLoss = %#v, want %v", i, got, *band.MaxLoss)
		}
	}
}
