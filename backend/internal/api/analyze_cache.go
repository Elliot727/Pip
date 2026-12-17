package api

import (
	"container/list"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/Elliot727/pip-backend/internal/bg"
)

const (
	pipCacheHit             = "hit"
	pipCacheMiss            = "miss"
	pipCacheHeader          = "X-Pip-Cache"
	pipAnalyzeCacheEnv      = "PIP_ANALYZE_CACHE"
	defaultAnalyzeCacheSize = 256
)

// analyzeCacheKey is one ranked-candidate entry. Played is not part of the
// key: different played moves share the list and get a different playedIndex
// afterwards. Limit is part of the key as specified by PIP-208.
//
// Rollout and ply3-rollout are cached. RankedSearchMoves skips Monte Carlo for
// those ids so /analyze ranking is deterministic (unlike unseeded bot Choose).
// /analyze has no seed field; skip storing a depth if ranking ever becomes
// non-deterministic without a seed (see analyzeCacheStoresDepth).
type analyzeCacheKey struct {
	xgid  string
	depth string
	limit int
}

type analyzeCacheEntry struct {
	key    analyzeCacheKey
	ranked []bg.CandidateAnalysis
}

type analyzeLRU struct {
	mu  sync.Mutex
	max int
	ll  *list.List
	tab map[analyzeCacheKey]*list.Element
}

var (
	analyzeCacheMu    sync.Mutex
	analyzeCache      *analyzeLRU
	analyzeCacheReady bool
)

func analyzeCacheSize() int {
	raw := strings.TrimSpace(os.Getenv(pipAnalyzeCacheEnv))
	if raw == "" {
		return defaultAnalyzeCacheSize
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 0 {
		return defaultAnalyzeCacheSize
	}
	return n
}

// analyzeCacheStoresDepth is whether a completed rank for this canonical
// depth id may be stored. RankedSearchMoves skips Monte Carlo for every
// ladder id, including rollout and ply3-rollout, so those ranks are
// deterministic. Unseeded bot Choose is not this path. /analyze has no
// seed field; skip storing if ranking ever uses unseeded Monte Carlo.
func analyzeCacheStoresDepth(depthID string) bool {
	_ = depthID
	return true
}

func newAnalyzeLRU(n int) *analyzeLRU {
	if n <= 0 {
		return nil
	}
	return &analyzeLRU{
		max: n,
		ll:  list.New(),
		tab: make(map[analyzeCacheKey]*list.Element),
	}
}

func getAnalyzeCache() *analyzeLRU {
	analyzeCacheMu.Lock()
	defer analyzeCacheMu.Unlock()
	if !analyzeCacheReady {
		analyzeCache = newAnalyzeLRU(analyzeCacheSize())
		analyzeCacheReady = true
	}
	return analyzeCache
}

func resetAnalyzeCache() {
	analyzeCacheMu.Lock()
	defer analyzeCacheMu.Unlock()
	analyzeCache = newAnalyzeLRU(analyzeCacheSize())
	analyzeCacheReady = true
}

func (c *analyzeLRU) get(key analyzeCacheKey) ([]bg.CandidateAnalysis, bool) {
	if c == nil {
		return nil, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	el, ok := c.tab[key]
	if !ok {
		return nil, false
	}
	c.ll.MoveToFront(el)
	return cloneCandidates(el.Value.(*analyzeCacheEntry).ranked), true
}

func (c *analyzeLRU) put(key analyzeCacheKey, ranked []bg.CandidateAnalysis) {
	if c == nil {
		return
	}
	cloned := cloneCandidates(ranked)
	c.mu.Lock()
	defer c.mu.Unlock()
	if el, ok := c.tab[key]; ok {
		el.Value.(*analyzeCacheEntry).ranked = cloned
		c.ll.MoveToFront(el)
		return
	}
	el := c.ll.PushFront(&analyzeCacheEntry{key: key, ranked: cloned})
	c.tab[key] = el
	if c.ll.Len() > c.max {
		oldest := c.ll.Back()
		if oldest == nil {
			return
		}
		c.ll.Remove(oldest)
		delete(c.tab, oldest.Value.(*analyzeCacheEntry).key)
	}
}

func (c *analyzeLRU) len() int {
	if c == nil {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.ll.Len()
}

func cloneCandidates(in []bg.CandidateAnalysis) []bg.CandidateAnalysis {
	if in == nil {
		return []bg.CandidateAnalysis{}
	}
	out := make([]bg.CandidateAnalysis, len(in))
	copy(out, in)
	for i := range out {
		if in[i].Move.Plays != nil {
			out[i].Move.Plays = append([]bg.Play(nil), in[i].Move.Plays...)
		}
	}
	return out
}
