package rating

import (
	"fmt"
	"math/rand/v2"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
)

// CalibrateOpts controls a bot-vs-bot rating tournament.
type CalibrateOpts struct {
	BaseGames      int  // default 250
	IncludeRollout bool // default false; true = include rollout and 3/4-ply bots
	Workers        int  // default GOMAXPROCS
	ResetBots      bool
	ResetAll       bool
	LogEveryNth    int // 0 = never log calib games to rating_match
	// FlushEvery: apply Glicko in memory continuously; write SQLite every N
	// finished games (0 = only at end). Memory path is never per-game SQLite.
	FlushEvery int
	// LightSearch: if true, use CalibrateMode (weaker beams / fewer MC). Default
	// false — full live-play strength for every bot.
	LightSearch bool
	OnProgress  func(done, total int, msg string)
	// Cube is cubeful money (Jacoby on). MatchLength > 0 is a Crawford match
	// and implies the cube. Zero values keep cubeless money, the default.
	Cube        bool
	MatchLength int
}

// CalibrateResult summarizes a tournament run.
type CalibrateResult struct {
	GamesPlayed int
	Elapsed     time.Duration
	Ratings     []db.PlayerRating
	// PairsThisRun is H2H from this session only (not cumulative DB junk).
	PairsThisRun []db.PairStat
}

type matchOutcome struct {
	whiteID, blackID, winner string
	games                    []string
	secs                     float64
}

// Calibrate runs bot-vs-bot matches and updates Glicko-2 in the DB.
//
// Pipeline:
//  1. Outer worker pool plays full games in parallel.
//  2. Nested Choose() parallelism OFF (workers own cores) — same moves as live.
//  3. Full bot strength by default (LightSearch=false).
//  4. Cost buckets start expensive matchups first to avoid a long tail.
//  5. Colour-swapped pairs reuse deterministic dice streams.
//  6. In-memory Glicko; bulk SQLite flush at end.
//  7. Heartbeats every few seconds while long games run.
func Calibrate(database *db.DB, opts CalibrateOpts) (*CalibrateResult, error) {
	if opts.BaseGames <= 0 {
		opts.BaseGames = 250
	}
	if opts.Workers <= 0 {
		opts.Workers = runtime.GOMAXPROCS(0)
		if opts.Workers < 2 {
			opts.Workers = 2
		}
	}

	if opts.ResetAll {
		// Wipe ratings + pair_stats + calib match log (clean slate including human)
		if err := database.ResetRatings(true); err != nil {
			return nil, err
		}
	} else if opts.ResetBots {
		// BUGFIX: previously only zeroed rating rows and left pair_stats, so H2H
		// reports summed old+new runs (e.g. Random pairs >> Random.games).
		if err := database.ResetBotCalibration(); err != nil {
			return nil, err
		}
	}

	// Outer match workers already parallelise — turn off per-move fan-out so we
	// don't oversubscribe. Move choice quality is unchanged (same caps as live).
	prevPar := bg.ParallelSearch()
	bg.SetParallelSearch(false)
	defer bg.SetParallelSearch(prevPar)

	if opts.LightSearch {
		bg.SetCalibrateMode(true)
		defer bg.SetCalibrateMode(false)
	} else {
		bg.SetCalibrateMode(false)
	}

	maxDiff := bg.DiffPly2Wide
	if opts.IncludeRollout {
		maxDiff = bg.DiffMax
	}

	type job struct {
		white, black bg.Difficulty
		seed         uint64
	}
	var buckets [5][]job
	totalGames := 0
	for a := bg.DiffRandom; a <= maxDiff; a++ {
		for b := a + 1; b <= maxDiff; b++ {
			n := GamesForPair(a, b, opts.BaseGames)
			totalGames += n
			for i := 0; i < n; i++ {
				// Consecutive colour-swapped games share one dice seed.
				seed := calibrationSeed(a, b, i/2)
				bucket := calibrationBucket(a, b)
				if i%2 == 0 {
					buckets[bucket] = append(buckets[bucket], job{a, b, seed})
				} else {
					buckets[bucket] = append(buckets[bucket], job{b, a, seed})
				}
			}
		}
	}
	var jobs []job
	for i := range buckets {
		rand.Shuffle(len(buckets[i]), func(a, b int) { buckets[i][a], buckets[i][b] = buckets[i][b], buckets[i][a] })
		jobs = append(jobs, buckets[i]...)
	}

	players, err := database.ListRatings()
	if err != nil {
		return nil, err
	}
	state := newMemState(players)

	start := time.Now()
	var done atomic.Int64
	var inFlight atomic.Int64
	var lastDoneUnix atomic.Int64
	lastDoneUnix.Store(start.Unix())

	// active labels for heartbeat (best-effort)
	var activeMu sync.Mutex
	active := make(map[int]string) // worker id → pair label

	prog := newProgress(totalGames, opts.Workers, start, &done, &inFlight, &lastDoneUnix)
	strength := "full-strength"
	if opts.LightSearch {
		strength = "light-search"
	}
	fmt.Fprintf(os.Stderr, "[calib] 0.0%%  0/%d  starting · %d workers · %s · nested-search off\n",
		totalGames, opts.Workers, strength)
	if opts.OnProgress != nil {
		opts.OnProgress(0, totalGames, "starting")
	}

	// Heartbeat: prove we're alive while 2-ply/rollout games are still running
	stopHB := make(chan struct{})
	var hbDone sync.WaitGroup
	hbDone.Add(1)
	go func() {
		defer hbDone.Done()
		t := time.NewTicker(3 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-stopHB:
				return
			case <-t.C:
				d := int(done.Load())
				if d >= totalGames {
					return
				}
				activeMu.Lock()
				samples := make([]string, 0, 3)
				for _, lab := range active {
					samples = append(samples, lab)
					if len(samples) >= 3 {
						break
					}
				}
				activeMu.Unlock()
				msg := fmt.Sprintf("working… in-flight=%d", inFlight.Load())
				if len(samples) > 0 {
					msg += " e.g. " + samples[0]
					if len(samples) > 1 {
						msg += ", " + samples[1]
					}
				}
				ago := time.Since(time.Unix(lastDoneUnix.Load(), 0)).Round(time.Second)
				msg += fmt.Sprintf(" · last finish %s ago", ago)
				prog.heartbeat(msg)
			}
		}
	}()

	jobsCh := make(chan job, opts.Workers*8)
	outCh := make(chan matchOutcome, opts.Workers*64)

	var writerErr error
	var writerDone sync.WaitGroup
	writerDone.Add(1)
	go func() {
		defer writerDone.Done()
		var sinceFlush int
		for o := range outCh {
			state.apply(o)
			d := int(done.Add(1))
			lastDoneUnix.Store(time.Now().Unix())
			sinceFlush++
			prog.tick(d, fmt.Sprintf("%s vs %s → %s (%.1fs)",
				shortID(o.whiteID), shortID(o.blackID), o.winner, o.secs))
			if opts.FlushEvery > 0 && sinceFlush >= opts.FlushEvery {
				if err := state.flush(database); err != nil {
					writerErr = err
					for range outCh {
					}
					return
				}
				sinceFlush = 0
			}
		}
		if writerErr == nil {
			writerErr = state.flush(database)
		}
		prog.tick(int(done.Load()), "done")
	}()

	var wg sync.WaitGroup
	wg.Add(opts.Workers)
	for w := 0; w < opts.Workers; w++ {
		w := w
		go func() {
			defer wg.Done()
			for j := range jobsCh {
				label := fmt.Sprintf("%s vs %s", j.white.String(), j.black.String())
				activeMu.Lock()
				active[w] = label
				activeMu.Unlock()
				inFlight.Add(1)
				t0 := time.Now()
				res := bg.PlayMatchSeededOpts(
					bg.Bot{Diff: j.white}, bg.Bot{Diff: j.black},
					j.seed, j.seed^0xa0761d6478bd642f,
					bg.PlayOpts{Cube: opts.Cube, MatchLength: opts.MatchLength},
				)
				secs := time.Since(t0).Seconds()
				inFlight.Add(-1)
				activeMu.Lock()
				delete(active, w)
				activeMu.Unlock()
				games := make([]string, len(res.Games))
				for i, c := range res.Games {
					games[i] = c.String()
				}
				outCh <- matchOutcome{
					whiteID: BotID(j.white),
					blackID: BotID(j.black),
					winner:  res.Winner.String(),
					games:   games,
					secs:    secs,
				}
			}
		}()
	}

	for _, j := range jobs {
		jobsCh <- j
	}
	close(jobsCh)
	wg.Wait()
	close(outCh)
	writerDone.Wait()
	close(stopHB)
	hbDone.Wait()

	if writerErr != nil {
		return nil, writerErr
	}

	ratings, err := database.ListRatings()
	if err != nil {
		return nil, err
	}
	return &CalibrateResult{
		GamesPlayed:  int(done.Load()),
		Elapsed:      time.Since(start),
		Ratings:      ratings,
		PairsThisRun: state.pairsSnapshot(),
	}, nil
}

// ——— in-memory Glicko + pair stats (no SQLite on the hot path) ———

type memPlayer struct {
	id                     string
	r                      Rating
	games, wins, losses    int
	dGames, dWins, dLosses int
	dirty                  bool
}

type pairAgg struct {
	// lifetime this run (for reporting)
	games, aWins, bWins int
	// pending since last flush (for additive DB write)
	pending, pendA, pendB int
}

type memState struct {
	players map[string]*memPlayer
	pairs   map[string]*pairAgg
}

func newMemState(rows []db.PlayerRating) *memState {
	m := &memState{
		players: make(map[string]*memPlayer, len(rows)),
		pairs:   make(map[string]*pairAgg),
	}
	for _, p := range rows {
		m.players[p.ID] = &memPlayer{
			id:    p.ID,
			r:     Rating{R: p.Rating, RD: p.RD, Vol: p.Volatility},
			games: p.Games, wins: p.Wins, losses: p.Losses,
		}
	}
	for _, id := range append([]string{HumanID}, BotIDs()...) {
		if _, ok := m.players[id]; !ok {
			m.players[id] = &memPlayer{id: id, r: SeedRating(id)}
		}
	}
	return m
}

func pairKey(a, b string) string {
	if a > b {
		a, b = b, a
	}
	return a + "\x00" + b
}

func (s *memState) apply(o matchOutcome) {
	wp := s.players[o.whiteID]
	bp := s.players[o.blackID]
	if wp == nil || bp == nil {
		return
	}
	winners := o.games
	if len(winners) == 0 {
		winners = []string{o.winner}
	}
	wR, bR := wp.r, bp.r
	var wRes, bRes []Result
	for _, w := range winners {
		if w == "white" {
			wRes = append(wRes, Result{Opp: bR, S: 1})
			bRes = append(bRes, Result{Opp: wR, S: 0})
		} else {
			wRes = append(wRes, Result{Opp: bR, S: 0})
			bRes = append(bRes, Result{Opp: wR, S: 1})
		}
	}
	wp.r = wR.Update(wRes)
	bp.r = bR.Update(bRes)

	wScore := 0.0
	if o.winner == "white" {
		wScore = 1
	}

	wp.games++
	bp.games++
	wp.dGames++
	bp.dGames++
	if wScore >= 1 {
		wp.wins++
		wp.dWins++
		bp.losses++
		bp.dLosses++
	} else {
		bp.wins++
		bp.dWins++
		wp.losses++
		wp.dLosses++
	}
	wp.dirty = true
	bp.dirty = true

	lo, hi := o.whiteID, o.blackID
	if lo > hi {
		lo, hi = hi, lo
	}
	pk := pairKey(lo, hi)
	agg := s.pairs[pk]
	if agg == nil {
		agg = &pairAgg{}
		s.pairs[pk] = agg
	}
	agg.games++
	agg.pending++
	if o.winner == "white" {
		if o.whiteID == lo {
			agg.aWins++
			agg.pendA++
		} else {
			agg.bWins++
			agg.pendB++
		}
	} else {
		if o.blackID == lo {
			agg.aWins++
			agg.pendA++
		} else {
			agg.bWins++
			agg.pendB++
		}
	}
}

func (s *memState) flush(database *db.DB) error {
	var snaps []db.RatingSnapshot
	for _, p := range s.players {
		if !p.dirty {
			continue
		}
		// Never write human rating from calib workers (human only via live games)
		if p.id == HumanID {
			p.dirty = false
			p.dGames, p.dWins, p.dLosses = 0, 0, 0
			continue
		}
		snaps = append(snaps, db.RatingSnapshot{
			ID: p.id, R: p.r.R, RD: p.r.RD, Vol: p.r.Vol,
			Games: p.games, Wins: p.wins, Losses: p.losses,
		})
		p.dirty = false
		p.dGames, p.dWins, p.dLosses = 0, 0, 0
	}
	var pairs []db.PairDelta
	for k, agg := range s.pairs {
		// pending = games not yet flushed to DB this batch
		if agg.pending == 0 {
			continue
		}
		var lo, hi string
		for i := 0; i < len(k); i++ {
			if k[i] == 0 {
				lo, hi = k[:i], k[i+1:]
				break
			}
		}
		pairs = append(pairs, db.PairDelta{
			PlayerA: lo, PlayerB: hi,
			Games: agg.pending, AWins: agg.pendA, BWins: agg.pendB,
		})
		// Keep lifetime totals for this run; only clear pending for additive DB write
		agg.pending, agg.pendA, agg.pendB = 0, 0, 0
	}
	return database.FlushRatings(snaps, pairs)
}

// pairsSnapshot returns cumulative H2H for this calibration run only.
func (s *memState) pairsSnapshot() []db.PairStat {
	var out []db.PairStat
	for k, agg := range s.pairs {
		if agg.games == 0 {
			continue
		}
		var lo, hi string
		for i := 0; i < len(k); i++ {
			if k[i] == 0 {
				lo, hi = k[:i], k[i+1:]
				break
			}
		}
		ps := db.PairStat{
			PlayerA: lo, PlayerB: hi,
			NameA: NameForID(lo), NameB: NameForID(hi),
			Games: agg.games, AWins: agg.aWins, BWins: agg.bWins,
		}
		if ps.Games > 0 {
			ps.AWinRate = float64(ps.AWins) / float64(ps.Games)
		}
		out = append(out, ps)
	}
	// sort by games desc
	for i := 0; i < len(out); i++ {
		for j := i + 1; j < len(out); j++ {
			if out[j].Games > out[i].Games {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	return out
}

// ProgressPrinter one-shot line (start message etc.).
func ProgressPrinter(done, total int, msg string) {
	pct := 0.0
	if total > 0 {
		pct = 100 * float64(done) / float64(total)
	}
	fmt.Fprintf(os.Stderr, "[calib] %5.1f%%  %d/%d  %s\n", pct, done, total, msg)
}

func shortID(id string) string {
	if len(id) > 4 && id[:4] == "bot:" {
		return id[4:]
	}
	return id
}

type progress struct {
	total        int
	workers      int
	start        time.Time
	done         *atomic.Int64
	inFlight     *atomic.Int64
	lastDoneUnix *atomic.Int64
	mu           sync.Mutex
	lastPrint    time.Time
	lastN        int
}

func newProgress(total, workers int, start time.Time, done, inFlight, lastDone *atomic.Int64) *progress {
	return &progress{
		total: total, workers: workers, start: start,
		done: done, inFlight: inFlight, lastDoneUnix: lastDone,
		lastPrint: start.Add(-time.Hour),
	}
}

func (p *progress) heartbeat(msg string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	// always print heartbeats (every ~3s from ticker)
	d := int(p.done.Load())
	p.emitLocked(d, msg, true)
}

func (p *progress) tick(done int, msg string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	now := time.Now()
	force := done <= 3 || done >= p.total || done-p.lastN >= 5
	timeOK := now.Sub(p.lastPrint) >= 1500*time.Millisecond
	pctStep := false
	if p.total > 0 {
		pctStep = (100*done)/p.total > (100*p.lastN)/p.total
	}
	if !force && !timeOK && !pctStep {
		return
	}
	p.emitLocked(done, msg, false)
}

func (p *progress) emitLocked(done int, msg string, isHB bool) {
	now := time.Now()
	p.lastPrint = now
	p.lastN = done
	pct := 0.0
	if p.total > 0 {
		pct = 100 * float64(done) / float64(p.total)
	}
	elapsed := now.Sub(p.start)
	rate := 0.0
	if elapsed.Seconds() > 0.05 && done > 0 {
		rate = float64(done) / elapsed.Seconds()
	}
	eta := "…"
	if rate > 0 && done < p.total {
		left := float64(p.total-done) / rate
		eta = (time.Duration(left) * time.Second).Round(time.Second).String()
	} else if done >= p.total {
		eta = "0s"
	}
	prefix := "[calib]"
	if isHB {
		prefix = "[calib:hb]"
	}
	fmt.Fprintf(os.Stderr, "%s %s %5.1f%%  %d/%d  %.2f g/s  elapsed %s  ETA %s  | %s\n",
		prefix, progressBar(pct, 20), pct, done, p.total, rate,
		elapsed.Round(time.Second), eta, msg)
}

func progressBar(pct float64, width int) string {
	if width < 4 {
		width = 10
	}
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	filled := int(pct / 100 * float64(width))
	if filled > width {
		filled = width
	}
	buf := make([]byte, width+2)
	buf[0] = '['
	for i := 0; i < width; i++ {
		if i < filled {
			buf[i+1] = '#'
		} else {
			buf[i+1] = '-'
		}
	}
	buf[width+1] = ']'
	return string(buf)
}

// PlanGames returns how many matches a calib run will play.
func PlanGames(base int, includeRollout bool) int {
	if base <= 0 {
		base = 250
	}
	maxDiff := bg.DiffPly2Wide
	if includeRollout {
		maxDiff = bg.DiffMax
	}
	total := 0
	for a := bg.DiffRandom; a <= maxDiff; a++ {
		for b := a + 1; b <= maxDiff; b++ {
			total += GamesForPair(a, b, base)
		}
	}
	return total
}

// calibrationBucket orders expensive work first: rollout, 2v2, 2v1, 1v1,
// then cheap 0-ply/random games. Pair keys arrive ordered by Difficulty.
func calibrationBucket(a, b bg.Difficulty) int {
	if b >= bg.DiffRollout {
		return 0
	}
	a2, b2 := a >= bg.DiffPly2Narrow, b >= bg.DiffPly2Narrow
	a1, b1 := a >= bg.DiffPly1Narrow && a <= bg.DiffPly1Plus,
		b >= bg.DiffPly1Narrow && b <= bg.DiffPly1Plus
	if a2 && b2 {
		return 1
	}
	if (a2 && b1) || (a1 && b2) {
		return 2
	}
	if a1 && b1 {
		return 3
	}
	return 4
}

// calibrationSeed is stable across worker counts and scheduling order.
func calibrationSeed(a, b bg.Difficulty, pairIndex int) uint64 {
	x := uint64(a)<<56 | uint64(b)<<48 | uint64(pairIndex+1)
	// SplitMix64 finalizer.
	x += 0x9e3779b97f4a7c15
	x = (x ^ (x >> 30)) * 0xbf58476d1ce4e5b9
	x = (x ^ (x >> 27)) * 0x94d049bb133111eb
	return x ^ (x >> 31)
}
