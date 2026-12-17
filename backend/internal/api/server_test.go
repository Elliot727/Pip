package api

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/game"
	"github.com/Elliot727/pip-backend/internal/rating"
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
				var got struct {
					Error     string `json:"error"`
					RequestID string `json:"requestId"`
				}
				if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
					t.Fatal(err)
				}
				if got.Error != tt.wantErr {
					t.Fatalf("error %q, want %q", got.Error, tt.wantErr)
				}
				if got.RequestID == "" {
					t.Fatal("missing requestId")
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

func TestRejectUnknownDifficulty(t *testing.T) {
	h := New(game.NewStore(nil)).Handler()
	cases := []struct {
		name string
		path string
		body string
	}{
		{name: "start", path: "/api/v1/game/start", body: `{"difficulty":"ply9"}`},
		{name: "spectate white", path: "/api/v1/spectate", body: `{"whiteDifficulty":"ply9","blackDifficulty":"random"}`},
		{name: "spectate black", path: "/api/v1/spectate", body: `{"whiteDifficulty":"","blackDifficulty":"ply9"}`},
		{name: "xgid", path: "/api/v1/game/xgid", body: `{"xgid":"unused","difficulty":"ply9"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(tc.body))
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status %d, want 400, body %s", rec.Code, rec.Body.Bytes())
			}
			var resp struct {
				Error string `json:"error"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
				t.Fatal(err)
			}
			for _, id := range bg.DifficultyIDs() {
				if !strings.Contains(resp.Error, id) {
					t.Errorf("error %q missing %s", resp.Error, id)
				}
			}
		})
	}
}

func TestBotsLadder(t *testing.T) {
	t.Run("defaults without a database", func(t *testing.T) {
		h := New(game.NewStore(nil)).Handler()
		assertBots(t, getBots(t, h), nil)
	})

	t.Run("uses stored rating", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "pip.db")
		database, err := db.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = database.Close() })

		sqlDB, err := sql.Open("sqlite", path)
		if err != nil {
			t.Fatal(err)
		}
		defer sqlDB.Close()
		res, err := sqlDB.Exec(`UPDATE rating SET rating=?, rd=? WHERE id=?`, 1111.5, 22.0, rating.BotID(bg.DiffPly2Full))
		if err != nil {
			t.Fatal(err)
		}
		n, err := res.RowsAffected()
		if err != nil {
			t.Fatal(err)
		}
		if n != 1 {
			t.Fatalf("updated %d rows, want 1", n)
		}

		stored := map[string]db.PlayerRating{}
		sum, err := game.NewStore(database).Ratings()
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range sum.Players {
			stored[p.ID] = p
		}
		if stored[rating.BotID(bg.DiffPly2Full)].Rating != 1111.5 {
			t.Fatalf("db rating %v, want 1111.5", stored[rating.BotID(bg.DiffPly2Full)].Rating)
		}
		assertBots(t, getBots(t, New(game.NewStore(database)).Handler()), stored)
	})
}

func getBots(t *testing.T, h http.Handler) []botInfo {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/bots", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, body %s", rec.Code, rec.Body.Bytes())
	}
	var got []botInfo
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	return got
}

func assertBots(t *testing.T, got []botInfo, stored map[string]db.PlayerRating) {
	t.Helper()
	if len(got) != 14 {
		t.Fatalf("len %d, want 14", len(got))
	}
	for i, b := range got {
		d := bg.Difficulty(i + 1)
		if b.ID != d.String() || b.Label != d.Label() {
			t.Fatalf("bot %d = %+v, want id %s label %s", i, b, d.String(), d.Label())
		}
		wantR, wantRD := rating.SeedRating(rating.BotID(d)).R, rating.SeedRating(rating.BotID(d)).RD
		if p, ok := stored[rating.BotID(d)]; ok {
			wantR, wantRD = p.Rating, p.RD
		}
		if b.Rating != wantR || b.RD != wantRD {
			t.Fatalf("%s rating %v rd %v, want %v rd %v", b.ID, b.Rating, b.RD, wantR, wantRD)
		}
	}
}

func TestCORSOriginEnv(t *testing.T) {
	t.Setenv("PIP_CORS_ORIGIN", "http://localhost:5173")
	h := New(nil).Handler()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, want 200, body %s", rec.Code, rec.Body.Bytes())
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:5173" {
		t.Fatalf("Allow-Origin %q, want http://localhost:5173", got)
	}
}

func TestCORSDefaultAllowlist(t *testing.T) {
	t.Setenv("PIP_CORS_ORIGIN", "")
	h := New(nil).Handler()
	req := httptest.NewRequest(http.MethodOptions, "/health", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status %d, want 204", rec.Code)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:5173" {
		t.Fatalf("Allow-Origin %q, want http://localhost:5173", got)
	}
	if got := rec.Header().Get("Vary"); got != "Origin" {
		t.Fatalf("Vary %q, want Origin", got)
	}
}

func TestCORSDefault127Origin(t *testing.T) {
	t.Setenv("PIP_CORS_ORIGIN", "")
	h := New(nil).Handler()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	req.Header.Set("Origin", "http://127.0.0.1:5173")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, want 200, body %s", rec.Code, rec.Body.Bytes())
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "http://127.0.0.1:5173" {
		t.Fatalf("Allow-Origin %q, want http://127.0.0.1:5173", got)
	}
}

func TestCORSRejectsOtherOrigin(t *testing.T) {
	t.Setenv("PIP_CORS_ORIGIN", "")
	h := New(nil).Handler()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	req.Header.Set("Origin", "https://example.com")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, want 200, body %s", rec.Code, rec.Body.Bytes())
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("Allow-Origin %q, want empty", got)
	}
}

func TestCORSStarOnlyWhenExplicit(t *testing.T) {
	t.Setenv("PIP_CORS_ORIGIN", "*")
	h := New(nil).Handler()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	req.Header.Set("Origin", "https://example.com")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, want 200, body %s", rec.Code, rec.Body.Bytes())
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "*" {
		t.Fatalf("Allow-Origin %q, want *", got)
	}
}

func TestCORSCommaSeparated(t *testing.T) {
	t.Setenv("PIP_CORS_ORIGIN", "https://pip.local, http://192.168.1.10:5173")
	h := New(nil).Handler()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	req.Header.Set("Origin", "http://192.168.1.10:5173")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "http://192.168.1.10:5173" {
		t.Fatalf("Allow-Origin %q, want echoed LAN origin", got)
	}

	req2 := httptest.NewRequest(http.MethodGet, "/health", nil)
	req2.Header.Set("Origin", "https://example.com")
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req2)
	if got := rec2.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("Allow-Origin %q, want empty", got)
	}
}

func TestCORSModeDefault(t *testing.T) {
	t.Setenv("PIP_CORS_ORIGIN", "")
	want := "http://localhost:5173, http://127.0.0.1:5173"
	if got := CORSMode(); got != want {
		t.Fatalf("CORSMode %q, want %q", got, want)
	}
}

func TestNotFoundUnknownRoute(t *testing.T) {
	h := New(nil).Handler()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/nope", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status %d, want 404, body %s", rec.Code, rec.Body.Bytes())
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
		t.Fatalf("Content-Type %q, want JSON", ct)
	}
	var got struct {
		Error     string `json:"error"`
		Code      string `json:"code"`
		RequestID string `json:"requestId"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Error != "unknown route" || got.Code != "route_not_found" {
		t.Fatalf("body %+v, want unknown route / route_not_found", got)
	}
	if got.RequestID == "" {
		t.Fatal("missing requestId")
	}
}

func TestNotFoundGameUnchanged(t *testing.T) {
	h := New(game.NewStore(nil)).Handler()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/game/missing-game", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status %d, want 404, body %s", rec.Code, rec.Body.Bytes())
	}
	var got struct {
		Error string `json:"error"`
		Code  string `json:"code"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Error != "game not found" {
		t.Fatalf("error %q, want game not found", got.Error)
	}
	if got.Code != "" {
		t.Fatalf("code %q, want empty", got.Code)
	}
}

func TestMethodNotAllowedJSON(t *testing.T) {
	h := New(nil).Handler()
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/history/x", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status %d, want 405, body %s", rec.Code, rec.Body.Bytes())
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
		t.Fatalf("Content-Type %q, want JSON", ct)
	}
	allow := rec.Header().Get("Allow")
	if !strings.Contains(allow, http.MethodGet) {
		t.Fatalf("Allow %q, want GET", allow)
	}
	var got struct {
		Error     string `json:"error"`
		Code      string `json:"code"`
		RequestID string `json:"requestId"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Error != "method not allowed" || got.Code != "method_not_allowed" {
		t.Fatalf("body %+v, want method not allowed / method_not_allowed", got)
	}
	if got.RequestID == "" {
		t.Fatal("missing requestId")
	}
	if strings.Contains(rec.Body.String(), "Method Not Allowed") {
		t.Fatalf("plain-text mux body leaked: %s", rec.Body.Bytes())
	}
}

func TestMethodOptionsStill204(t *testing.T) {
	h := New(nil).Handler()
	req := httptest.NewRequest(http.MethodOptions, "/api/v1/nope", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status %d, want 204, body %s", rec.Code, rec.Body.Bytes())
	}
}

func TestAccessLog(t *testing.T) {
	var buf bytes.Buffer
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	h := New(nil).Handler()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, want 200", rec.Code)
	}
	got := buf.String()
	if !strings.Contains(got, "GET /health 200") || !strings.Contains(got, "ms") {
		t.Fatalf("log %q missing GET /health 200 …ms", got)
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
