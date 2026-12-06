package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/game"
)

func TestOpeningTrainer(t *testing.T) {
	h := New(game.NewStore(nil)).Handler()
	tests := []struct {
		name    string
		query   string
		status  int
		wantErr string
	}{
		{name: "3-1", query: "d1=3&d2=1", status: http.StatusOK},
		{name: "doubles", query: "d1=3&d2=3", status: http.StatusBadRequest, wantErr: "opening dice must be two different values from 1 to 6"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/v1/trainer/opening?"+tc.query, nil)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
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
				if resp.Error != tc.wantErr {
					t.Fatalf("error %q, want %q", resp.Error, tc.wantErr)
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
				t.Fatalf("opening 3-1 missing 8/5 6/5, got %+v", got.LegalMoves)
			}
		})
	}
}

func TestSpectateRandomBots(t *testing.T) {
	h := New(game.NewStore(nil)).Handler()
	tests := []struct {
		name  string
		white string
		black string
	}{
		{name: "random vs random", white: "random", black: "random"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := doJSON(t, h, http.MethodPost, "/api/v1/spectate", map[string]string{
				"whiteDifficulty": tc.white,
				"blackDifficulty": tc.black,
			})
			if rec.Code != http.StatusOK {
				t.Fatalf("status %d, body %s", rec.Code, rec.Body.Bytes())
			}
			var got bg.SpectatorMatch
			decodeJSON(t, rec, &got)
			if got.WhiteName != bg.DiffRandom.Label() || got.BlackName != bg.DiffRandom.Label() {
				t.Fatalf("names %q %q", got.WhiteName, got.BlackName)
			}
			if got.Winner != bg.White.String() && got.Winner != bg.Black.String() {
				t.Fatalf("winner %q", got.Winner)
			}
			if len(got.Frames) == 0 {
				t.Fatal("no frames")
			}
		})
	}
}
