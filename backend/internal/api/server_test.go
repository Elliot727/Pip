package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
)

func startingMovesBody() map[string]any {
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

func TestLegalMovesPositionValidation(t *testing.T) {
	h := New(nil).Handler()
	tests := []struct {
		name    string
		mutate  func(map[string]any)
		status  int
		wantErr string
	}{
		{
			name: "points length",
			mutate: func(body map[string]any) {
				points := body["points"].([]int)
				body["points"] = points[:24]
			},
			status:  http.StatusBadRequest,
			wantErr: "points must have length 25",
		},
		{
			name: "more than 15 checkers",
			mutate: func(body map[string]any) {
				body["offWhite"] = 1
			},
			status:  http.StatusBadRequest,
			wantErr: "white has more than 15 checkers",
		},
		{
			name: "black over 15 checkers",
			mutate: func(body map[string]any) {
				body["offBlack"] = 1
			},
			status:  http.StatusBadRequest,
			wantErr: "black has more than 15 checkers",
		},
		{
			name: "points longer than 25",
			mutate: func(body map[string]any) {
				points := body["points"].([]int)
				body["points"] = append(points, 0)
			},
			status:  http.StatusBadRequest,
			wantErr: "points must have length 25",
		},
		{
			name: "non-zero points[0]",
			mutate: func(body map[string]any) {
				points := body["points"].([]int)
				points[0] = 1
			},
			status:  http.StatusBadRequest,
			wantErr: "points[0] must be zero",
		},
		{
			name: "dice of 0",
			mutate: func(body map[string]any) {
				body["dice"] = []int{0, 1}
			},
			status:  http.StatusBadRequest,
			wantErr: "dice must be 1–6",
		},
		{
			name: "no roll",
			mutate: func(body map[string]any) {
				body["dice"] = []int{0, 0}
			},
			status:  http.StatusBadRequest,
			wantErr: "dice must be 1–6",
		},
		{
			name: "negative bar/off counts",
			mutate: func(body map[string]any) {
				body["barWhite"] = -1
			},
			status:  http.StatusBadRequest,
			wantErr: "bar and off counts must be non-negative",
		},
		{
			name: "turn not white or black",
			mutate: func(body map[string]any) {
				body["turn"] = "red"
			},
			status:  http.StatusBadRequest,
			wantErr: "turn must be white or black",
		},
		{
			name: "dice outside 1-6",
			mutate: func(body map[string]any) {
				body["dice"] = []int{7, 1}
			},
			status:  http.StatusBadRequest,
			wantErr: "dice must be 1–6",
		},
		{
			name:   "valid starting position",
			status: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := startingMovesBody()
			if tt.mutate != nil {
				tt.mutate(body)
			}
			raw, err := json.Marshal(body)
			if err != nil {
				t.Fatal(err)
			}
			req := httptest.NewRequest(http.MethodPost, "/api/v1/moves", bytes.NewReader(raw))
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != tt.status {
				t.Fatalf("status %d, want %d, body %s", rec.Code, tt.status, rec.Body.Bytes())
			}
			if tt.wantErr != "" {
				want := "{\"error\":\"" + tt.wantErr + "\"}\n"
				if rec.Body.String() != want {
					t.Fatalf("body %q, want %q", rec.Body.String(), want)
				}
				return
			}

			var got struct {
				LegalMoves []bg.Move `json:"legalMoves"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if !hasOpeningRun(got.LegalMoves) {
				t.Fatalf("starting 3-1 missing 8/5 6/5, got %+v", got.LegalMoves)
			}
		})
	}
}

func hasOpeningRun(moves []bg.Move) bool {
	for _, m := range moves {
		var from8, from6 bool
		for _, p := range m.Plays {
			if p.From == 8 && p.To == 5 {
				from8 = true
			}
			if p.From == 6 && p.To == 5 {
				from6 = true
			}
		}
		if from8 && from6 {
			return true
		}
	}
	return false
}
