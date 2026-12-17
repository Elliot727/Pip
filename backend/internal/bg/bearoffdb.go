package bg

import (
	"runtime"
	"sync"
	"time"
)

// One-sided bear-off database: 54,264 home-board distributions of at most
// 15 checkers on 6 points. Built once at first use (sync.Once).
//
// Elliot AUTO-APPROVED build-at-first-use vs embed: first-use is cheaper.
// The table is ~3–6 MB of float32 histograms in RAM. An embedded file of
// the same data would bloat the binary by that much and still need a load;
// generating it here is tens of milliseconds (see bearoffBuild).
//
// BearoffRolls is P(bear off in exactly n rolls) under best play, averaging
// the 21 dice. Two lookups plus a convolution give race win probability when
// both sides are already in their home boards. Gammon chances stay on the
// first-off EPC estimate in raceProbs (a first-off table is not cheap).

const (
	bearoffPoints = 6
	bearoffMaxMen = 15
	bearoffCount  = 54264 // C(21, 6)
	bearoffCombN  = 22
	bearoffCombK  = 7
)

var (
	bearoffOnce  sync.Once
	bearoffTable [][]float32
	bearoffHome  [][6]int8
	bearoffBuild time.Duration
)

var bearoffComb [bearoffCombN][bearoffCombK]int

func init() {
	for n := 0; n < bearoffCombN; n++ {
		bearoffComb[n][0] = 1
		for k := 1; k < bearoffCombK && k <= n; k++ {
			bearoffComb[n][k] = bearoffComb[n-1][k-1] + bearoffComb[n-1][k]
		}
	}
}

func bearoffC(n, k int) int {
	if n < 0 || k < 0 || n >= bearoffCombN || k >= bearoffCombK {
		return 0
	}
	return bearoffComb[n][k]
}

// BearoffRolls returns P(bear off in exactly n rolls) for one side's
// home-board distribution. home[0] is the ace (1-point), home[5] the 6-point.
// Checkers already off are omitted (they are not on the six points).
func BearoffRolls(home [6]int8) []float64 {
	ensureBearoffDB()
	n := 0
	for _, c := range home {
		if c < 0 {
			return []float64{1}
		}
		n += int(c)
	}
	if n == 0 {
		return []float64{1}
	}
	if n > bearoffMaxMen {
		return nil
	}
	d := bearoffTable[bearoffID(home)]
	out := make([]float64, len(d))
	for i, p := range d {
		out[i] = float64(p)
	}
	return out
}

func ensureBearoffDB() {
	bearoffOnce.Do(buildBearoffDB)
}

func bothAllHome(b *Board) bool {
	return b.CanBearOff(White) && b.CanBearOff(Black)
}

func whiteHome(b *Board) [6]int8 {
	var h [6]int8
	for p := 1; p <= 6; p++ {
		if v := b.Points[p]; v > 0 {
			h[p-1] = v
		}
	}
	return h
}

func blackHome(b *Board) [6]int8 {
	var h [6]int8
	for p := 19; p <= 24; p++ {
		if v := b.Points[p]; v < 0 {
			h[24-p] = -v
		}
	}
	return h
}

func bearoffID(h [6]int8) int {
	n := 0
	for _, c := range h {
		n += int(c)
	}
	id := bearoffC(n+5, 6)
	left := n
	for p := 0; p < 5; p++ {
		rest := 5 - p
		for c := 0; c < int(h[p]); c++ {
			k := left - c
			id += bearoffC(k+rest-1, rest-1)
		}
		left -= int(h[p])
	}
	return id
}

func buildBearoffDB() {
	t0 := time.Now()
	bearoffHome = make([][6]int8, bearoffCount)
	bearoffTable = make([][]float32, bearoffCount)

	id := 0
	var rec func(p, left int, h [6]int8)
	rec = func(p, left int, h [6]int8) {
		if p == 5 {
			h[5] = int8(left)
			bearoffHome[id] = h
			id++
			return
		}
		for c := 0; c <= left; c++ {
			h[p] = int8(c)
			rec(p+1, left-c, h)
		}
	}
	for n := 0; n <= bearoffMaxMen; n++ {
		rec(0, n, [6]int8{})
	}

	byPips := make([][]int, bearoffMaxMen*6+1)
	for i, h := range bearoffHome {
		pips := 0
		for p, c := range h {
			pips += int(c) * (p + 1)
		}
		byPips[pips] = append(byPips[pips], i)
	}

	bearoffTable[0] = []float32{1}
	workers := runtime.GOMAXPROCS(0)
	if workers < 1 {
		workers = 1
	}
	for pips := 1; pips < len(byPips); pips++ {
		ids := byPips[pips]
		if len(ids) == 0 {
			continue
		}
		var wg sync.WaitGroup
		ch := make(chan int)
		wg.Add(workers)
		for w := 0; w < workers; w++ {
			go func() {
				defer wg.Done()
				for i := range ch {
					bearoffTable[i] = bearoffDist(bearoffHome[i])
				}
			}()
		}
		for _, i := range ids {
			ch <- i
		}
		close(ch)
		wg.Wait()
	}
	bearoffBuild = time.Since(t0)
}

func bearoffDist(h [6]int8) []float32 {
	var acc []float32
	for _, r := range allRolls {
		nh := bestHomeAfterRoll(h, r.d1, r.d2)
		sd := bearoffTable[bearoffID(nh)]
		w := float32(r.w)
		need := 1 + len(sd)
		if len(acc) < need {
			acc = append(acc, make([]float32, need-len(acc))...)
		}
		for n, p := range sd {
			acc[1+n] += w * p
		}
	}
	return acc
}

func homeExpected(h [6]int8) float64 {
	d := bearoffTable[bearoffID(h)]
	e := 0.0
	for n, p := range d {
		e += float64(n) * float64(p)
	}
	return e
}

func distPrefers(a, b []float32) bool {
	var ca, cb float64
	n := len(a)
	if len(b) > n {
		n = len(b)
	}
	for k := 0; k < n; k++ {
		if k < len(a) {
			ca += float64(a[k])
		}
		if k < len(b) {
			cb += float64(b[k])
		}
		if ca > cb+1e-12 {
			return true
		}
		if cb > ca+1e-12 {
			return false
		}
	}
	return false
}

func bestHomeAfterRoll(h [6]int8, d1, d2 int8) [6]int8 {
	cands := homeLegal(h, d1, d2)
	best := cands[0]
	bestE := homeExpected(best)
	bestD := bearoffTable[bearoffID(best)]
	for _, c := range cands[1:] {
		e := homeExpected(c)
		if e < bestE-1e-12 {
			best, bestE = c, e
			bestD = bearoffTable[bearoffID(c)]
			continue
		}
		if e > bestE+1e-12 {
			continue
		}
		d := bearoffTable[bearoffID(c)]
		if distPrefers(d, bestD) {
			best, bestD = c, d
		}
	}
	return best
}

func homePartial(h [6]int8, die int8) [][6]int8 {
	d := int(die)
	var out [][6]int8
	if d >= 1 && d <= 6 && h[d-1] > 0 {
		nh := h
		nh[d-1]--
		out = append(out, nh)
	} else if d >= 1 && d <= 6 {
		blocked := false
		for p := d; p < 6; p++ {
			if h[p] > 0 {
				blocked = true
				break
			}
		}
		if !blocked {
			for p := d - 1; p >= 0; p-- {
				if h[p] > 0 {
					nh := h
					nh[p]--
					out = append(out, nh)
					break
				}
			}
		}
	}
	for p := 1; p <= 6; p++ {
		if h[p-1] == 0 {
			continue
		}
		to := p - d
		if to < 1 {
			continue
		}
		nh := h
		nh[p-1]--
		nh[to-1]++
		out = append(out, nh)
	}
	return out
}

func homeLegal(h [6]int8, d1, d2 int8) [][6]int8 {
	var rem [4]int8
	n0 := 2
	if d1 == d2 {
		n0 = 4
		rem = [4]int8{d1, d1, d1, d1}
	} else {
		rem = [4]int8{d1, d2}
	}

	best := make([][6]int8, 0, 8)
	bestLen := 0

	var rec func(cur [6]int8, n, used int)
	rec = func(cur [6]int8, n, used int) {
		advanced := false
		for i := 0; i < n; i++ {
			die := rem[i]
			skip := false
			for j := 0; j < i; j++ {
				if rem[j] == die {
					skip = true
					break
				}
			}
			if skip {
				continue
			}
			opts := homePartial(cur, die)
			if len(opts) == 0 {
				continue
			}
			advanced = true
			rem[i], rem[n-1] = rem[n-1], rem[i]
			for _, nh := range opts {
				if n == 1 {
					if used+1 > bestLen {
						bestLen = used + 1
						best = best[:0]
					}
					if used+1 == bestLen {
						best = append(best, nh)
					}
				} else {
					rec(nh, n-1, used+1)
				}
			}
			rem[i], rem[n-1] = rem[n-1], rem[i]
		}
		if !advanced && used > 0 {
			if used > bestLen {
				bestLen = used
				best = best[:0]
			}
			if used == bestLen {
				best = append(best, cur)
			}
		}
	}
	rec(h, n0, 0)

	if n0 == 2 && d1 != d2 && bestLen == 1 {
		hi := d1
		if d2 > hi {
			hi = d2
		}
		opts := homePartial(h, hi)
		var filtered [][6]int8
		for _, c := range best {
			for _, o := range opts {
				if o == c {
					filtered = append(filtered, c)
					break
				}
			}
		}
		if len(filtered) > 0 {
			best = filtered
		}
	}

	if len(best) == 0 {
		return [][6]int8{h}
	}
	seen := make(map[[6]int8]struct{}, len(best))
	out := best[:0]
	for _, c := range best {
		if _, ok := seen[c]; ok {
			continue
		}
		seen[c] = struct{}{}
		out = append(out, c)
	}
	return out
}

func rollsWinProb(w, b []float64) float64 {
	win := 0.0
	for i, pw := range w {
		for j, pb := range b {
			switch {
			case i < j:
				win += pw * pb
			case i == j:
				win += 0.5 * pw * pb
			}
		}
	}
	return clamp01(win)
}

func bearoffRaceProbs(b *Board) Probs {
	wDist := BearoffRolls(whiteHome(b))
	bDist := BearoffRolls(blackHome(b))
	w := rollsWinProb(wDist, bDist)
	g := 0.0
	if b.OffBlack == 0 {
		g = raceWinProb(effectivePips(b, White), firstOffEPC(b, Black))
		if g > w {
			g = w
		}
	}
	lg := 0.0
	if b.OffWhite == 0 {
		lg = raceWinProb(effectivePips(b, Black), firstOffEPC(b, White))
		lose := 1 - w
		if lg > lose {
			lg = lose
		}
	}
	bgRate := backgammonGivenGammon(b, White)
	lbgRate := backgammonGivenGammon(b, Black)
	return Probs{
		Win:        w,
		Gammon:     g,
		Bg:         g * bgRate,
		LoseGammon: lg,
		LoseBg:     lg * lbgRate,
	}
}
