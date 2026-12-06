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
		path    string
		status  int
		wantErr string
		check   func(*testing.T, openingTrainerResponse)
	}{
		{
			name:   "3-1",
			path:   "/api/v1/trainer/opening?d1=3&d2=1",
			status: http.StatusOK,
			check: func(t *testing.T, got openingTrainerResponse) {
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
					t.Fatalf("opening 3-1 missing 8/5 6/5, got %+v", got.LegalMoves)
				}
			},
		},
		{
			name:   "3-1 swapped dice",
			path:   "/api/v1/trainer/opening?d1=1&d2=3",
			status: http.StatusOK,
			check: func(t *testing.T, got openingTrainerResponse) {
				if got.Dice != [2]int{3, 1} || got.Index != 1 {
					t.Fatalf("swapped %+v", got)
				}
			},
		},
		{
			name:   "index 0 is 2-1 with alternatives",
			path:   "/api/v1/trainer/opening?index=0",
			status: http.StatusOK,
			check: func(t *testing.T, got openingTrainerResponse) {
				if got.Dice != [2]int{2, 1} || got.Index != 0 {
					t.Fatalf("index 0 %+v", got)
				}
				if len(got.Alternatives) != 1 || len(got.Alternatives[0]) != 2 {
					t.Fatalf("alternatives %+v", got.Alternatives)
				}
			},
		},
		{
			name:   "default is index 0",
			path:   "/api/v1/trainer/opening",
			status: http.StatusOK,
			check: func(t *testing.T, got openingTrainerResponse) {
				if got.Index != 0 || got.Dice != [2]int{2, 1} {
					t.Fatalf("default %+v", got)
				}
			},
		},
		{name: "doubles", path: "/api/v1/trainer/opening?d1=3&d2=3", status: http.StatusBadRequest, wantErr: "opening dice must be two different values from 1 to 6"},
		{name: "bad index", path: "/api/v1/trainer/opening?index=15", status: http.StatusBadRequest, wantErr: "opening index must be 0–14"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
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
			var got openingTrainerResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			tc.check(t, got)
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
