package api

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/game"
)

func TestMiddlewarePanicReturns500(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /panic", func(http.ResponseWriter, *http.Request) { panic("test-panic") })
	mux.HandleFunc("GET /ok", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	var buf bytes.Buffer
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	h := accessLog(recoverer(withRequestID(mux)))
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/panic", nil)
	req.Header.Set("X-Request-Id", "test-req-1")
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status %d, want 500, body %s", rec.Code, rec.Body.Bytes())
	}
	if got := rec.Header().Get("X-Request-Id"); got != "test-req-1" {
		t.Fatalf("header %q, want test-req-1", got)
	}
	var body struct {
		Error     string `json:"error"`
		RequestID string `json:"requestId"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Error != "internal error" || body.RequestID != "test-req-1" {
		t.Fatalf("body %+v", body)
	}
	got := buf.String()
	if !strings.Contains(got, "test-req-1") || !strings.Contains(got, "GET /panic 500") {
		t.Fatalf("log %q missing request id or access line", got)
	}
	if !strings.Contains(got, "panic test-req-1 GET /panic") {
		t.Fatalf("log %q missing panic line", got)
	}

	ok := httptest.NewRecorder()
	h.ServeHTTP(ok, httptest.NewRequest(http.MethodGet, "/ok", nil))
	if ok.Code != http.StatusNoContent {
		t.Fatalf("server stopped serving: %d", ok.Code)
	}
}

func TestMiddlewareRequestIDGenerated(t *testing.T) {
	h := withRequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if requestIDFrom(r) == "" {
			t.Fatal("missing request id in context")
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	id := rec.Header().Get("X-Request-Id")
	if incomingRequestID(id) == "" {
		t.Fatalf("generated id %q is not a sane request id", id)
	}
}

func TestMiddlewareRejectsBadIncomingID(t *testing.T) {
	h := withRequestID(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Request-Id", "not/a/valid id")
	h.ServeHTTP(rec, req)
	id := rec.Header().Get("X-Request-Id")
	if id == "not/a/valid id" || incomingRequestID(id) == "" {
		t.Fatalf("kept bad id %q", id)
	}
}

func TestHealthOK(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pip.db")
	database, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	Version = "testhash"
	t.Cleanup(func() { Version = "dev" })

	h := New(game.NewStore(database)).Handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.Bytes())
	}
	if rec.Header().Get("X-Request-Id") == "" {
		t.Fatal("missing X-Request-Id")
	}
	var body struct {
		Status    string `json:"status"`
		DB        string `json:"db"`
		Sessions  int    `json:"sessions"`
		Version   string `json:"version"`
		UptimeSec int    `json:"uptimeSec"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Status != "ok" || body.DB != "ok" || body.Version != "testhash" || body.UptimeSec < 0 {
		t.Fatalf("health %+v", body)
	}
}

func TestHealthClosedDB(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pip.db")
	database, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	store := game.NewStore(database)
	h := New(store).Handler()
	if err := database.Close(); err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status %d, want 503, body %s", rec.Code, rec.Body.Bytes())
	}
	var body struct {
		Status string `json:"status"`
		DB     string `json:"db"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Status != "degraded" || body.DB != "error" {
		t.Fatalf("health %+v", body)
	}
}
