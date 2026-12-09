package api

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/game"
)

func resetHeavyForTest(t *testing.T, n int) {
	t.Helper()
	t.Setenv("PIP_MAX_HEAVY", strconv.Itoa(n))
	old := heavy
	heavy = newHeavyLimiter(int64(n))
	t.Cleanup(func() {
		testOnHeavyHeld = nil
		heavy = old
	})
}

func openingAnalyzeBody(depth string) map[string]any {
	b := bg.NewStartingBoard()
	b.Turn = bg.White
	b.SetDice(3, 1)
	body := map[string]any{
		"xgid": bg.EncodeXGID(&b),
		"dice": []int{3, 1},
	}
	if depth != "" {
		body["depth"] = depth
	}
	return body
}

func TestLimitCapacityDefault(t *testing.T) {
	t.Setenv("PIP_MAX_HEAVY", "")
	want := runtime.NumCPU() / 2
	if want < 1 {
		want = 1
	}
	if got := heavyCapacity(); got != want {
		t.Fatalf("capacity %d, want %d", got, want)
	}
}

func TestLimitCapacityFromEnv(t *testing.T) {
	t.Setenv("PIP_MAX_HEAVY", "4")
	if got := heavyCapacity(); got != 4 {
		t.Fatalf("capacity %d, want 4", got)
	}
	t.Setenv("PIP_MAX_HEAVY", "0")
	if got := heavyCapacity(); got < 1 {
		t.Fatalf("capacity %d, want at least 1", got)
	}
	t.Setenv("PIP_MAX_HEAVY", "nope")
	want := runtime.NumCPU() / 2
	if want < 1 {
		want = 1
	}
	if got := heavyCapacity(); got != want {
		t.Fatalf("invalid env capacity %d, want %d", got, want)
	}
}

func TestLimitAcquireRelease(t *testing.T) {
	resetHeavyForTest(t, 1)
	if err := acquireHeavy(context.Background()); err != nil {
		t.Fatal(err)
	}
	releaseHeavy()
	if err := acquireHeavy(context.Background()); err != nil {
		t.Fatal(err)
	}
	releaseHeavy()
}

func TestLimitWaitThenBusy(t *testing.T) {
	resetHeavyForTest(t, 1)
	if err := acquireHeavy(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer releaseHeavy()
	start := time.Now()
	err := acquireHeavy(context.Background())
	if err != errBusy {
		t.Fatalf("err %v, want busy", err)
	}
	if elapsed := time.Since(start); elapsed < heavyWait {
		t.Fatalf("waited %s, want at least %s", elapsed, heavyWait)
	}
}

func TestLimitReleaseOnClientCancel(t *testing.T) {
	resetHeavyForTest(t, 1)
	if err := acquireHeavy(context.Background()); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- acquireHeavy(ctx)
	}()
	time.Sleep(20 * time.Millisecond)
	cancel()
	err := <-done
	if err != context.Canceled {
		t.Fatalf("err %v, want canceled", err)
	}
	releaseHeavy()
	if err := acquireHeavy(context.Background()); err != nil {
		t.Fatalf("slot leaked after cancel: %v", err)
	}
	releaseHeavy()
}

func TestLimitBusyReturns503WhileMoveSucceeds(t *testing.T) {
	resetHeavyForTest(t, 1)
	started := make(chan struct{})
	block := make(chan struct{})
	testOnHeavyHeld = func() {
		close(started)
		<-block
	}

	var logBuf bytes.Buffer
	log.SetOutput(&logBuf)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	h := New(game.NewStore(nil)).Handler()
	board := bg.NewStartingBoard()
	board.Turn = bg.Black
	board.SetDice(3, 1)
	rec := doJSON(t, h, http.MethodPost, "/api/v1/game/xgid", map[string]any{
		"xgid":       bg.EncodeXGID(&board),
		"difficulty": "random",
		"humanColor": "black",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("load %d %s", rec.Code, rec.Body.String())
	}
	var st struct {
		ID         string    `json:"id"`
		LegalMoves []bg.Move `json:"legalMoves"`
	}
	decodeJSON(t, rec, &st)
	if st.ID == "" || len(st.LegalMoves) == 0 {
		t.Fatalf("loaded %+v", st)
	}

	var first *httptest.ResponseRecorder
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		first = doJSON(t, h, http.MethodPost, "/api/v1/analyze", openingAnalyzeBody("basic"))
	}()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("first heavy request never acquired")
	}

	busy := doJSON(t, h, http.MethodPost, "/api/v1/analyze", openingAnalyzeBody("basic"))
	if busy.Code != http.StatusServiceUnavailable {
		t.Fatalf("second analyze %d %s, want 503", busy.Code, busy.Body.String())
	}
	if got := busy.Header().Get("Retry-After"); got != heavyRetryAfter {
		t.Fatalf("Retry-After %q, want %s", got, heavyRetryAfter)
	}
	var body struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(busy.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Error != heavyBusyMsg {
		t.Fatalf("error %q, want %q", body.Error, heavyBusyMsg)
	}
	if !strings.Contains(logBuf.String(), "analyze") {
		t.Fatalf("log %q, want rejected analyze", logBuf.String())
	}

	spec := doJSON(t, h, http.MethodPost, "/api/v1/spectate", map[string]any{
		"whiteDifficulty": "random",
		"blackDifficulty": "random",
	})
	if spec.Code != http.StatusServiceUnavailable {
		t.Fatalf("spectate %d %s, want 503", spec.Code, spec.Body.String())
	}

	static := doJSON(t, h, http.MethodPost, "/api/v1/analyze", openingAnalyzeBody(""))
	if static.Code != http.StatusOK {
		t.Fatalf("static analyze %d %s", static.Code, static.Body.String())
	}

	cube := doJSON(t, h, http.MethodPost, "/api/v1/analyze", map[string]any{
		"xgid": "XGID=-b----E-C---eE---c-e----B-:0:0:1:00:0:0:0:0:10",
		"mode": "cube",
	})
	if cube.Code != http.StatusOK {
		t.Fatalf("cube analyze %d %s", cube.Code, cube.Body.String())
	}

	move := doJSON(t, h, http.MethodPost, "/api/v1/game/"+st.ID+"/move", map[string]any{
		"plays": st.LegalMoves[0].Plays,
	})
	if move.Code != http.StatusOK {
		t.Fatalf("live move %d %s", move.Code, move.Body.String())
	}

	close(block)
	wg.Wait()
	if first.Code != http.StatusOK {
		t.Fatalf("first analyze %d %s", first.Code, first.Body.String())
	}
}

func TestLimitReleaseOnSuccess(t *testing.T) {
	resetHeavyForTest(t, 1)
	h := New(nil).Handler()
	rec := doJSON(t, h, http.MethodPost, "/api/v1/analyze", openingAnalyzeBody("basic"))
	if rec.Code != http.StatusOK {
		t.Fatalf("analyze %d %s", rec.Code, rec.Body.String())
	}
	if err := acquireHeavy(context.Background()); err != nil {
		t.Fatalf("slot leaked after success: %v", err)
	}
	releaseHeavy()
}

func TestLimitReleaseOnError(t *testing.T) {
	resetHeavyForTest(t, 1)
	_, h := newHandler(t)
	raw, err := os.ReadFile(filepath.Join("testdata", "imports", "malformed.mat"))
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/import/mat", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "text/plain")
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("import %d %s, want 400", rec.Code, rec.Body.String())
	}
	if err := acquireHeavy(context.Background()); err != nil {
		t.Fatalf("slot leaked after error: %v", err)
	}
	releaseHeavy()
}

func TestLimitReleaseOnTimeout(t *testing.T) {
	resetHeavyForTest(t, 1)
	ctx, cancel := context.WithCancel(context.Background())
	testOnHeavyHeld = func() { cancel() }
	h := New(nil).Handler()
	rec := postAnalyze(t, h, mustJSON(t, openingAnalyzeBody("basic")), ctx)
	if rec.Code != http.StatusGatewayTimeout && rec.Code != http.StatusOK {
		t.Fatalf("analyze %d %s", rec.Code, rec.Body.String())
	}
	if err := acquireHeavy(context.Background()); err != nil {
		t.Fatalf("slot leaked after timeout/cancel: %v", err)
	}
	releaseHeavy()
}

func TestLimitReleaseOnPanic(t *testing.T) {
	resetHeavyForTest(t, 1)
	h := recoverer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !runHeavy(w, r, "panic") {
			return
		}
		defer releaseHeavy()
		panic("boom")
	}))
	req := httptest.NewRequest(http.MethodPost, "/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if err := acquireHeavy(context.Background()); err != nil {
		t.Fatalf("slot leaked after panic: %v", err)
	}
	releaseHeavy()
}
