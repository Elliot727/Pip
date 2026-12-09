package game

import (
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Elliot727/pip-backend/internal/bg"
)

func TestConcurrencyStartPlaySweep(t *testing.T) {
	store := NewStore(nil)
	stop := make(chan struct{})
	var sweepers sync.WaitGroup
	sweepers.Add(1)
	go func() {
		defer sweepers.Done()
		for {
			store.Sweep()
			select {
			case <-stop:
				return
			default:
			}
		}
	}()

	start := make(chan struct{})
	var workers sync.WaitGroup
	for i := 0; i < 8; i++ {
		workers.Add(1)
		go func(n int) {
			defer workers.Done()
			<-start
			seed := int64(n + 1)
			sess, err := store.Start(bg.DiffRandom, &seed, 0, bg.White, bg.StyleStandard)
			if err != nil {
				t.Errorf("start: %v", err)
				return
			}
			id := sess.ID
			_ = store.Public(sess)
			for k := 0; k < 3; k++ {
				sess, err = store.Get(id)
				if err != nil {
					return
				}
				if sess.GameOver {
					return
				}
				if sess.PendingDouble != bg.None {
					if _, err := store.Drop(id); err != nil {
						t.Errorf("drop: %v", err)
					}
					continue
				}
				if sess.Board.Dice[0] < 1 || sess.Board.Dice[1] < 1 {
					sess, err = store.Roll(id)
					if err != nil {
						t.Errorf("roll: %v", err)
						return
					}
				}
				st := store.Public(sess)
				if len(st.LegalMoves) == 0 {
					return
				}
				mv := st.LegalMoves[0]
				mv.Plays = append([]bg.Play(nil), mv.Plays...)
				sess, err = store.ApplyHuman(id, mv)
				if err != nil {
					t.Errorf("move: %v", err)
					return
				}
				_ = store.Public(sess)
			}
		}(i)
	}
	close(start)
	workers.Wait()
	close(stop)
	sweepers.Wait()
}

func TestConcurrencyGetResignOneWins(t *testing.T) {
	store := NewStore(nil)
	sess := startQuiet(t, store)
	id := sess.ID

	start := make(chan struct{})
	var wins atomic.Int32
	var workers sync.WaitGroup
	for i := 0; i < 4; i++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			<-start
			got, gerr := store.Get(id)
			if gerr == nil {
				if got.ID != id {
					t.Errorf("Get id %s, want %s", got.ID, id)
				}
			} else if !strings.Contains(gerr.Error(), "not found") {
				t.Errorf("Get: %v", gerr)
			}
			out, rerr := store.Resign(id, 1)
			if rerr == nil {
				wins.Add(1)
				if out == nil || !out.GameOver {
					t.Error("winning Resign left gameOver false")
				}
				return
			}
			if !errors.Is(rerr, ErrFinished) && !strings.Contains(rerr.Error(), "not found") {
				t.Errorf("Resign: %v", rerr)
			}
		}()
	}
	close(start)
	workers.Wait()
	if wins.Load() != 1 {
		t.Fatalf("Resign winners %d, want 1", wins.Load())
	}
	if _, err := store.Get(id); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("Get after resign: %v", err)
	}
}

func TestConcurrencyLookupExpiryVsGet(t *testing.T) {
	store := NewStore(nil)
	sess := startQuiet(t, store)
	id := sess.ID

	store.mu.Lock()
	store.byID[id].used = time.Now().Add(-sessionTTL - time.Minute)
	store.mu.Unlock()

	start := make(chan struct{})
	var workers sync.WaitGroup
	for i := 0; i < 8; i++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			<-start
			_, err := store.Get(id)
			if err == nil || !strings.Contains(err.Error(), "not found") {
				t.Errorf("Get expired: %v", err)
			}
		}()
	}
	workers.Add(1)
	go func() {
		defer workers.Done()
		<-start
		store.Sweep()
	}()
	close(start)
	workers.Wait()
	if store.SessionCount() != 0 {
		t.Fatalf("sessions %d, want 0", store.SessionCount())
	}
}
