package api

import (
	"bytes"
	"encoding/json"
	"io"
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

func bodyLimitSink(w http.ResponseWriter, r *http.Request) {
	_, err := io.Copy(io.Discard, r.Body)
	if bodyTooLarge(err) {
		writeBodyTooLarge(w)
		return
	}
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type countingReader struct {
	remain int
	n      int
}

func (c *countingReader) Read(p []byte) (int, error) {
	if c.remain <= 0 {
		return 0, io.EOF
	}
	if len(p) > c.remain {
		p = p[:c.remain]
	}
	for i := range p {
		p[i] = 'x'
	}
	c.remain -= len(p)
	c.n += len(p)
	return len(p), nil
}

func (c *countingReader) Close() error { return nil }

func postLimited(t *testing.T, h http.Handler, body io.ReadCloser) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/analyze", body)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestBodyLimitDefaultAllows64KiB(t *testing.T) {
	h := limitJSONBody(http.HandlerFunc(bodyLimitSink))
	rec := postLimited(t, h, io.NopCloser(bytes.NewReader(bytes.Repeat([]byte("x"), jsonBodyMaxBytes))))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status %d body %s, want 204", rec.Code, rec.Body.Bytes())
	}
}

func TestBodyLimitDefaultRejectsOver64KiB(t *testing.T) {
	h := limitJSONBody(http.HandlerFunc(bodyLimitSink))
	count := &countingReader{remain: 1 << 20}
	rec := postLimited(t, h, count)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status %d body %s, want 413", rec.Code, rec.Body.Bytes())
	}
	var body struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Error != "request too large" {
		t.Fatalf("error %q", body.Error)
	}
	if count.n > jsonBodyMaxBytes+4096 {
		t.Fatalf("read %d bytes of a 1MiB body, want about %d", count.n, jsonBodyMaxBytes)
	}
}

func TestBodyLimitImportAllows1MiB(t *testing.T) {
	h := limitImportBody(http.HandlerFunc(bodyLimitSink))
	rec := postLimited(t, h, io.NopCloser(bytes.NewReader(bytes.Repeat([]byte("x"), importMaxBytes))))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status %d body %s, want 204", rec.Code, rec.Body.Bytes())
	}
}

func TestBodyLimitImportRejectsOver1MiB(t *testing.T) {
	h := limitImportBody(http.HandlerFunc(bodyLimitSink))
	count := &countingReader{remain: importMaxBytes + 1}
	rec := postLimited(t, h, count)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status %d body %s, want 413", rec.Code, rec.Body.Bytes())
	}
	if count.n > importMaxBytes+4096 {
		t.Fatalf("read %d bytes, want about %d", count.n, importMaxBytes)
	}
}

func TestBodyLimitAnalyzeHandler(t *testing.T) {
	store, _ := newHandler(t)
	h := New(store).Handler()
	count := &countingReader{remain: 1 << 20}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/analyze", count)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status %d body %s, want 413", rec.Code, rec.Body.Bytes())
	}
	var body struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Error != "request too large" {
		t.Fatalf("error %q", body.Error)
	}
	if count.n > jsonBodyMaxBytes+4096 {
		t.Fatalf("read %d bytes of a 1MiB analyze body, want about %d", count.n, jsonBodyMaxBytes)
	}
}

func TestBodyLimitImportHandler(t *testing.T) {
	_, h := newHandler(t)
	raw, err := os.ReadFile(filepath.Join("testdata", "xg", "opening-31.txt"))
	if err != nil {
		t.Fatal(err)
	}
	ok := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/import/xg", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "text/plain")
	h.ServeHTTP(ok, req)
	if ok.Code != http.StatusOK {
		t.Fatalf("small import %d %s", ok.Code, ok.Body.Bytes())
	}

	count := &countingReader{remain: importMaxBytes + 1}
	over := httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/v1/import/xg", count)
	req.Header.Set("Content-Type", "text/plain")
	h.ServeHTTP(over, req)
	if over.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status %d body %s, want 413", over.Code, over.Body.Bytes())
	}
}
