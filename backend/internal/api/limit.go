package api

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"runtime"
	"strconv"
	"time"
)

const (
	heavyWait       = 250 * time.Millisecond
	heavyRetryAfter = "2"
	heavyBusyMsg    = "server busy, try again"
	heavyWeight     = 1
)

// errBusy is returned when the heavy-work cap is full after heavyWait.
var errBusy = errors.New(heavyBusyMsg)

// heavy caps concurrent CPU-heavy work: analyze with a non-empty depth,
// spectate, imports, and (when they land) PIP-154 analysis jobs.
var heavy = newHeavyLimiter(int64(heavyCapacity()))

// testOnHeavyHeld is invoked after a successful acquire. Tests use it as a
// blocking fake so a second request can observe a full limiter.
var testOnHeavyHeld func()

type heavyLimiter struct {
	tokens chan struct{}
	max    int
}

func newHeavyLimiter(n int64) *heavyLimiter {
	if n < 1 {
		n = 1
	}
	max := int(n)
	l := &heavyLimiter{tokens: make(chan struct{}, max), max: max}
	for i := 0; i < max; i++ {
		l.tokens <- struct{}{}
	}
	return l
}

func heavyCapacity() int {
	if v := os.Getenv("PIP_MAX_HEAVY"); v != "" {
		n, err := strconv.Atoi(v)
		if err == nil && n > 0 {
			return n
		}
	}
	n := runtime.NumCPU() / 2
	if n < 1 {
		return 1
	}
	return n
}

func (l *heavyLimiter) acquire(ctx context.Context, weight int) error {
	if weight < 1 {
		weight = 1
	}
	if weight > l.max {
		return errBusy
	}
	wait, cancel := context.WithTimeout(ctx, heavyWait)
	defer cancel()
	got := 0
	for got < weight {
		select {
		case <-l.tokens:
			got++
		case <-wait.Done():
			l.release(got)
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return errBusy
		}
	}
	return nil
}

func (l *heavyLimiter) release(weight int) {
	if weight < 1 {
		return
	}
	for i := 0; i < weight; i++ {
		select {
		case l.tokens <- struct{}{}:
		default:
			return
		}
	}
}

func acquireHeavy(ctx context.Context) error {
	return heavy.acquire(ctx, heavyWeight)
}

func releaseHeavy() {
	heavy.release(heavyWeight)
}

// runHeavy takes one heavy slot. Callers must releaseHeavy on every path
// after a true return, including timeout and client cancel after hold.
func runHeavy(w http.ResponseWriter, r *http.Request, name string) bool {
	err := acquireHeavy(r.Context())
	if err == nil {
		if testOnHeavyHeld != nil {
			testOnHeavyHeld()
		}
		return true
	}
	if r.Context().Err() != nil {
		return false
	}
	log.Printf("heavy work rejected: %s", name)
	w.Header().Set("Retry-After", heavyRetryAfter)
	writeErr(w, http.StatusServiceUnavailable, heavyBusyMsg)
	return false
}
