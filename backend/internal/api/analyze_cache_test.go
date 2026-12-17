package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/game"
)

func resetAnalyzeCacheForTest(t *testing.T, size int) {
	t.Helper()
	t.Cleanup(resetAnalyzeCache)
	t.Setenv(pipAnalyzeCacheEnv, strconv.Itoa(size))
	resetAnalyzeCache()
}

func setRankAnalyzeForTest(t *testing.T, fn func(context.Context, bg.Board, string) ([]bg.CandidateAnalysis, error)) {
	t.Helper()
	prev := rankAnalyze
	rankAnalyze = fn
	t.Cleanup(func() { rankAnalyze = prev })
}

func cacheHeader(rec *httptest.ResponseRecorder) string {
	return rec.Header().Get(pipCacheHeader)
}

func TestAnalyzeCacheHitMatchesBody(t *testing.T) {
	resetAnalyzeCacheForTest(t, 256)
	h := New(nil).Handler()
	raw := mustJSON(t, nestedOpening())

	first := postAnalyze(t, h, raw, context.Background())
	if first.Code != http.StatusOK {
		t.Fatalf("first status %d %s", first.Code, first.Body.Bytes())
	}
	if cacheHeader(first) != pipCacheMiss {
		t.Fatalf("first header %q, want miss", cacheHeader(first))
	}

	second := postAnalyze(t, h, raw, context.Background())
	if second.Code != http.StatusOK {
		t.Fatalf("second status %d %s", second.Code, second.Body.Bytes())
	}
	if cacheHeader(second) != pipCacheHit {
		t.Fatalf("second header %q, want hit", cacheHeader(second))
	}
	if first.Body.String() != second.Body.String() {
		t.Fatalf("bodies differ\n%s\n%s", first.Body.String(), second.Body.String())
	}
}

func TestAnalyzeCacheDeadlineNotStored(t *testing.T) {
	resetAnalyzeCacheForTest(t, 256)
	prevTimeout := analyzeTimeout
	analyzeTimeout = 50 * time.Millisecond
	t.Cleanup(func() { analyzeTimeout = prevTimeout })

	var calls atomic.Int32
	setRankAnalyzeForTest(t, func(ctx context.Context, b bg.Board, depth string) ([]bg.CandidateAnalysis, error) {
		if calls.Add(1) == 1 {
			<-ctx.Done()
			return nil, ctx.Err()
		}
		return rankAnalyzeCandidates(ctx, b, depth)
	})

	h := New(nil).Handler()
	raw := mustJSON(t, nestedOpening())

	first := postAnalyze(t, h, raw, context.Background())
	if first.Code != http.StatusGatewayTimeout {
		t.Fatalf("first status %d %s", first.Code, first.Body.Bytes())
	}
	if cacheHeader(first) != pipCacheMiss {
		t.Fatalf("timeout header %q, want miss", cacheHeader(first))
	}

	second := postAnalyze(t, h, raw, context.Background())
	if second.Code != http.StatusOK {
		t.Fatalf("second status %d %s", second.Code, second.Body.Bytes())
	}
	if cacheHeader(second) != pipCacheMiss {
		t.Fatalf("retry header %q, want miss (timeout must not be stored)", cacheHeader(second))
	}
	if calls.Load() != 2 {
		t.Fatalf("ranker calls %d, want 2", calls.Load())
	}
}

func TestAnalyzeCachePlayedSharesEntry(t *testing.T) {
	resetAnalyzeCacheForTest(t, 256)
	var calls atomic.Int32
	setRankAnalyzeForTest(t, func(ctx context.Context, b bg.Board, depth string) ([]bg.CandidateAnalysis, error) {
		calls.Add(1)
		return rankAnalyzeCandidates(ctx, b, depth)
	})

	board := bg.NewStartingBoard()
	board.Turn = bg.White
	board.SetDice(3, 1)
	ranked := bg.RankedStaticMoves(board)
	if len(ranked) < 2 {
		t.Fatalf("opening candidates %d, want at least 2", len(ranked))
	}

	h := New(nil).Handler()
	best := nestedOpening()
	best["played"] = map[string]any{"plays": ranked[0].Move.Plays}
	other := nestedOpening()
	other["played"] = map[string]any{"plays": ranked[1].Move.Plays}

	first := postAnalyze(t, h, mustJSON(t, best), context.Background())
	if first.Code != http.StatusOK {
		t.Fatalf("first status %d %s", first.Code, first.Body.Bytes())
	}
	if cacheHeader(first) != pipCacheMiss {
		t.Fatalf("first header %q, want miss", cacheHeader(first))
	}

	second := postAnalyze(t, h, mustJSON(t, other), context.Background())
	if second.Code != http.StatusOK {
		t.Fatalf("second status %d %s", second.Code, second.Body.Bytes())
	}
	if cacheHeader(second) != pipCacheHit {
		t.Fatalf("second header %q, want hit", cacheHeader(second))
	}
	if calls.Load() != 1 {
		t.Fatalf("ranker calls %d, want 1 shared entry", calls.Load())
	}

	a := decodeAnalyze(t, first)
	b := decodeAnalyze(t, second)
	if a.PlayedIndex == nil || b.PlayedIndex == nil {
		t.Fatalf("playedIndex missing: first=%v second=%v", a.PlayedIndex, b.PlayedIndex)
	}
	if *a.PlayedIndex != 0 || *b.PlayedIndex != 1 {
		t.Fatalf("playedIndex %d and %d, want 0 and 1", *a.PlayedIndex, *b.PlayedIndex)
	}
}

func TestAnalyzeCacheLRUEviction(t *testing.T) {
	c := newAnalyzeLRU(2)
	k1 := analyzeCacheKey{xgid: "a"}
	k2 := analyzeCacheKey{xgid: "b"}
	k3 := analyzeCacheKey{xgid: "c"}
	c.put(k1, []bg.CandidateAnalysis{{Equity: 1}})
	c.put(k2, []bg.CandidateAnalysis{{Equity: 2}})
	c.put(k3, []bg.CandidateAnalysis{{Equity: 3}})
	if _, ok := c.get(k1); ok {
		t.Fatal("oldest key should be evicted")
	}
	got2, ok2 := c.get(k2)
	got3, ok3 := c.get(k3)
	if !ok2 || !ok3 || got2[0].Equity != 2 || got3[0].Equity != 3 {
		t.Fatalf("remaining %+v %+v", got2, got3)
	}
	if c.len() != 2 {
		t.Fatalf("len %d, want 2", c.len())
	}

	c.put(analyzeCacheKey{xgid: "d"}, []bg.CandidateAnalysis{{Equity: 4}})
	if _, ok := c.get(k2); ok {
		t.Fatal("unreferenced key should be evicted after refresh of k3")
	}
}

func TestAnalyzeCacheHTTPEviction(t *testing.T) {
	resetAnalyzeCacheForTest(t, 2)
	h := New(nil).Handler()
	postDice := func(d1, d2 int) *httptest.ResponseRecorder {
		t.Helper()
		body := nestedOpening()
		body["position"].(map[string]any)["dice"] = []int{d1, d2}
		return postAnalyze(t, h, mustJSON(t, body), context.Background())
	}

	first := postDice(3, 1)
	second := postDice(5, 4)
	third := postDice(6, 6)
	if first.Code != http.StatusOK || second.Code != http.StatusOK || third.Code != http.StatusOK {
		t.Fatalf("status %d %d %d", first.Code, second.Code, third.Code)
	}
	if cacheHeader(first) != pipCacheMiss || cacheHeader(second) != pipCacheMiss || cacheHeader(third) != pipCacheMiss {
		t.Fatalf("headers %q %q %q", cacheHeader(first), cacheHeader(second), cacheHeader(third))
	}

	evicted := postDice(3, 1)
	if cacheHeader(evicted) != pipCacheMiss {
		t.Fatalf("evicted header %q, want miss", cacheHeader(evicted))
	}
	kept := postDice(6, 6)
	if cacheHeader(kept) != pipCacheHit {
		t.Fatalf("kept header %q, want hit", cacheHeader(kept))
	}
}

func TestAnalyzeCacheConcurrent(t *testing.T) {
	resetAnalyzeCacheForTest(t, 256)
	h := New(nil).Handler()
	raw31 := mustJSON(t, nestedOpening())
	body54 := nestedOpening()
	body54["position"].(map[string]any)["dice"] = []int{5, 4}
	raw54 := mustJSON(t, body54)

	var wg sync.WaitGroup
	errs := make(chan string, 64)
	for i := 0; i < 32; i++ {
		wg.Add(1)
		raw := raw31
		if i%2 == 1 {
			raw = raw54
		}
		go func(body []byte) {
			defer wg.Done()
			rec := postAnalyze(t, h, body, context.Background())
			if rec.Code != http.StatusOK {
				errs <- rec.Body.String()
				return
			}
			got := cacheHeader(rec)
			if got != pipCacheHit && got != pipCacheMiss {
				errs <- "header " + got
			}
		}(raw)
	}
	wg.Wait()
	close(errs)
	for msg := range errs {
		t.Error(msg)
	}
}

func TestAnalyzeCacheRankedQuizRecordsOneAttemptPerAnswer(t *testing.T) {
	resetAnalyzeCacheForTest(t, 256)
	database, err := db.Open(filepath.Join(t.TempDir(), "pip.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	h := New(game.NewStore(database)).Handler()

	body := nestedOpening()
	body["ranked"] = true
	body["played"] = map[string]any{"plays": []bg.Play{{From: 8, To: 5}, {From: 6, To: 5}}}
	raw := mustJSON(t, body)

	first := postAnalyze(t, h, raw, context.Background())
	if first.Code != http.StatusOK {
		t.Fatalf("first status %d %s", first.Code, first.Body.Bytes())
	}
	if cacheHeader(first) != pipCacheMiss {
		t.Fatalf("first header %q, want miss", cacheHeader(first))
	}
	if n := countAttempts(t, database); n != 1 {
		t.Fatalf("attempts %d, want 1", n)
	}

	second := postAnalyze(t, h, raw, context.Background())
	if second.Code != http.StatusOK {
		t.Fatalf("second status %d %s", second.Code, second.Body.Bytes())
	}
	if cacheHeader(second) != pipCacheHit {
		t.Fatalf("second header %q, want hit", cacheHeader(second))
	}
	secondResp := decodeAnalyze(t, second)
	if secondResp.Rated == nil || *secondResp.Rated || secondResp.RatingChange == nil || *secondResp.RatingChange != 0 {
		t.Fatalf("cached repeat %+v", secondResp)
	}
	if n := countAttempts(t, database); n != 1 {
		t.Fatalf("attempts %d, want no second row for the same position", n)
	}
}

func TestAnalyzeCacheDisabled(t *testing.T) {
	resetAnalyzeCacheForTest(t, 0)
	h := New(nil).Handler()
	raw := mustJSON(t, nestedOpening())
	first := postAnalyze(t, h, raw, context.Background())
	second := postAnalyze(t, h, raw, context.Background())
	if first.Code != http.StatusOK || second.Code != http.StatusOK {
		t.Fatalf("status %d %d", first.Code, second.Code)
	}
	if cacheHeader(first) != pipCacheMiss || cacheHeader(second) != pipCacheMiss {
		t.Fatalf("headers %q %q, want miss miss when disabled", cacheHeader(first), cacheHeader(second))
	}
	if first.Body.String() != second.Body.String() {
		t.Fatalf("bodies differ\n%s\n%s", first.Body.String(), second.Body.String())
	}
}

func TestAnalyzeCacheCubeOmitsHeader(t *testing.T) {
	resetAnalyzeCacheForTest(t, 256)
	h := New(nil).Handler()
	b := bg.NewStartingBoard()
	rec := postAnalyze(t, h, mustJSON(t, map[string]any{
		"xgid": bg.EncodeXGID(&b),
		"mode": "cube",
	}), context.Background())
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d %s", rec.Code, rec.Body.Bytes())
	}
	if got := cacheHeader(rec); got != "" {
		t.Fatalf("cube header %q, want empty", got)
	}
}

func TestAnalyzeCacheRankErrorNotStored(t *testing.T) {
	resetAnalyzeCacheForTest(t, 256)
	var calls atomic.Int32
	setRankAnalyzeForTest(t, func(ctx context.Context, b bg.Board, depth string) ([]bg.CandidateAnalysis, error) {
		if calls.Add(1) == 1 {
			return nil, errPlayedIllegal
		}
		return rankAnalyzeCandidates(ctx, b, depth)
	})
	h := New(nil).Handler()
	raw := mustJSON(t, nestedOpening())

	first := postAnalyze(t, h, raw, context.Background())
	if first.Code != http.StatusBadRequest {
		t.Fatalf("first status %d %s", first.Code, first.Body.Bytes())
	}
	if cacheHeader(first) != pipCacheMiss {
		t.Fatalf("error header %q, want miss", cacheHeader(first))
	}

	second := postAnalyze(t, h, raw, context.Background())
	if second.Code != http.StatusOK {
		t.Fatalf("second status %d %s", second.Code, second.Body.Bytes())
	}
	if cacheHeader(second) != pipCacheMiss {
		t.Fatalf("retry header %q, want miss (errors must not be stored)", cacheHeader(second))
	}
	if calls.Load() != 2 {
		t.Fatalf("ranker calls %d, want 2", calls.Load())
	}
}

func TestAnalyzeCacheRolloutIsStored(t *testing.T) {
	resetAnalyzeCacheForTest(t, 256)
	var calls atomic.Int32
	setRankAnalyzeForTest(t, func(ctx context.Context, b bg.Board, depth string) ([]bg.CandidateAnalysis, error) {
		calls.Add(1)
		return rankAnalyzeCandidates(ctx, b, "")
	})
	h := New(nil).Handler()
	for _, depth := range []string{"rollout", "ply3-rollout"} {
		t.Run(depth, func(t *testing.T) {
			resetAnalyzeCache()
			calls.Store(0)
			body := nestedOpening()
			body["depth"] = depth
			raw := mustJSON(t, body)
			first := postAnalyze(t, h, raw, context.Background())
			second := postAnalyze(t, h, raw, context.Background())
			if first.Code != http.StatusOK || second.Code != http.StatusOK {
				t.Fatalf("status %d %d %s %s", first.Code, second.Code, first.Body.Bytes(), second.Body.Bytes())
			}
			if cacheHeader(first) != pipCacheMiss || cacheHeader(second) != pipCacheHit {
				t.Fatalf("headers %q %q (RankedSearchMoves skips Monte Carlo, so unseeded rollout ranks are stored)", cacheHeader(first), cacheHeader(second))
			}
			if first.Body.String() != second.Body.String() {
				t.Fatalf("bodies differ\n%s\n%s", first.Body.String(), second.Body.String())
			}
			if calls.Load() != 1 {
				t.Fatalf("ranker calls %d, want 1", calls.Load())
			}
		})
	}
}

func TestAnalyzeCacheStoresDepth(t *testing.T) {
	if !analyzeCacheStoresDepth("") || !analyzeCacheStoresDepth("rollout") || !analyzeCacheStoresDepth("ply3-rollout") {
		t.Fatal("deterministic analyze depths must be stored; RankedSearchMoves skips unseeded Monte Carlo")
	}
}

func TestAnalyzeCacheDepthAliasSharesEntry(t *testing.T) {
	resetAnalyzeCacheForTest(t, 256)
	var calls atomic.Int32
	setRankAnalyzeForTest(t, func(ctx context.Context, b bg.Board, depth string) ([]bg.CandidateAnalysis, error) {
		calls.Add(1)
		return rankAnalyzeCandidates(ctx, b, depth)
	})
	h := New(nil).Handler()
	basic := nestedOpening()
	basic["depth"] = "basic"
	alias := nestedOpening()
	alias["depth"] = "basic0"

	first := postAnalyze(t, h, mustJSON(t, basic), context.Background())
	second := postAnalyze(t, h, mustJSON(t, alias), context.Background())
	if first.Code != http.StatusOK || second.Code != http.StatusOK {
		t.Fatalf("status %d %d", first.Code, second.Code)
	}
	if cacheHeader(first) != pipCacheMiss || cacheHeader(second) != pipCacheHit {
		t.Fatalf("headers %q %q", cacheHeader(first), cacheHeader(second))
	}
	if calls.Load() != 1 {
		t.Fatalf("ranker calls %d, want 1", calls.Load())
	}
	if first.Body.String() != second.Body.String() {
		t.Fatalf("bodies differ\n%s\n%s", first.Body.String(), second.Body.String())
	}
}
