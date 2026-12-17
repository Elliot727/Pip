package bg

import (
	"encoding/binary"
	"hash/fnv"
	"math"
	"math/rand"
	"testing"
	"time"
)

func TestBearoffIDEnumeration(t *testing.T) {
	ensureBearoffDB()
	if len(bearoffHome) != bearoffCount {
		t.Fatalf("homes %d, want %d", len(bearoffHome), bearoffCount)
	}
	for i, h := range bearoffHome {
		if id := bearoffID(h); id != i {
			t.Fatalf("id(%v)=%d, want %d", h, id, i)
		}
	}
}

func TestBearoffBuildTime(t *testing.T) {
	ensureBearoffDB()
	t.Logf("bearoff build %s (%d positions)", bearoffBuild.Round(time.Microsecond), bearoffCount)
	if bearoffBuild > 15*time.Second {
		t.Fatalf("build %s is too slow for first-use; consider embedding", bearoffBuild)
	}
}

func TestBearoffRollsAce(t *testing.T) {
	d := BearoffRolls([6]int8{1, 0, 0, 0, 0, 0})
	if len(d) < 2 {
		t.Fatalf("dist %v", d)
	}
	if math.Abs(d[1]-1) > 1e-6 {
		t.Fatalf("one on ace: P(1 roll)=%v, want 1", d)
	}
	if math.Abs(d[0]) > 1e-12 {
		t.Fatalf("P(0 rolls)=%f", d[0])
	}
}

func TestBearoffRollsTwoOnSix(t *testing.T) {
	// Two on the 6-point bear off in one roll on 3-3, 4-4, 5-5, 6-6 (4/36).
	// Other doubles and mixed rolls need at least two.
	d := BearoffRolls([6]int8{0, 0, 0, 0, 0, 2})
	if len(d) < 2 {
		t.Fatalf("dist %v", d)
	}
	want1 := 4.0 / 36.0
	if math.Abs(d[1]-want1) > 1e-6 {
		t.Fatalf("P(1 roll)=%.6f, want %.6f (4/36)", d[1], want1)
	}
	rest := 0.0
	for n, p := range d {
		if n >= 2 {
			rest += p
		}
	}
	if math.Abs(rest-(32.0/36.0)) > 1e-6 {
		t.Fatalf("P(>=2 rolls)=%.6f, want 32/36", rest)
	}
}

func TestBearoffMovesMatchLegal(t *testing.T) {
	rng := rand.New(rand.NewSource(156))
	for i := 0; i < 80; i++ {
		var h [6]int8
		left := rng.Intn(16)
		for left > 0 {
			p := rng.Intn(6)
			h[p]++
			left--
		}
		n := 0
		for _, c := range h {
			n += int(c)
		}
		var b Board
		for p, c := range h {
			b.Points[p+1] = c
		}
		b.OffWhite = int8(15 - n)
		b.OffBlack = 15
		b.Turn = White
		for _, r := range allRolls {
			b.SetDice(r.d1, r.d2)
			legal := b.LegalMoves()
			got := homeLegal(h, r.d1, r.d2)
			want := make(map[[6]int8]struct{}, len(legal))
			for _, m := range legal {
				nb := b
				nb.ApplyMoveForced(m)
				var wh [6]int8
				for p := 1; p <= 6; p++ {
					if nb.Points[p] > 0 {
						wh[p-1] = nb.Points[p]
					}
				}
				want[wh] = struct{}{}
			}
			if len(got) != len(want) {
				t.Fatalf("h=%v roll %d%d: homeLegal %d configs, LegalMoves %d", h, r.d1, r.d2, len(got), len(want))
			}
			for _, c := range got {
				if _, ok := want[c]; !ok {
					t.Fatalf("h=%v roll %d%d: extra %v", h, r.d1, r.d2, c)
				}
			}
		}
	}
}

func TestBearoffPublishedWin(t *testing.T) {
	const tol = 0.01 // 1 percentage point of probability, i.e. 1%
	tests := []struct {
		name  string
		xgid  string
		wantW float64
		src   string
	}{
		{
			name:  "one-sided Magriel",
			xgid:  "XGID=-BBC---------------eee----:0:0:1:00:0:0:0:0:10",
			wantW: 1.0,
			src:   "PIP-78 / Magriel, Backgammon (1976): huge pip lead with 8 off is a near-certain win",
		},
		{
			name:  "ace vs ace",
			xgid:  "XGID=-A----------------------a-:0:0:1:00:0:0:0:0:10",
			wantW: 1.0,
			src:   "one checker on the ace each; White on roll always bears off",
		},
		{
			name:  "two on six vs two on six",
			xgid:  "XGID=------B------------b------:0:0:1:00:0:0:0:0:10",
			wantW: 0.864,
			src:   "PIP-78 board family; equal two-on-6, White on roll (one-sided DB)",
		},
		{
			name:  "Magriel 65 board",
			xgid:  "XGID=--CCCCC------------ccccc--:0:0:1:00:0:0:0:0:10",
			wantW: 0.723,
			src:   "PIP-78 Magriel 6-5 two-sided bear-off; exact DB on-roll",
		},
		{
			name:  "short equal 45-pip",
			xgid:  "XGID=--EEE----------------eee--:0:0:1:00:0:0:0:0:10",
			wantW: 0.742,
			src:   "PIP-78 short equal home-board race; exact DB on-roll",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			b := mustRefBoard(t, tc.xgid)
			got := EstimateProbs(&b).Win
			if math.Abs(got-tc.wantW) > tol {
				t.Fatalf("%s W=%.4f, published %.3f±%.3f (%s)", tc.name, got, tc.wantW, tol, tc.src)
			}
		})
	}
}

func TestNonBearoffEvalUnchanged(t *testing.T) {
	const want uint64 = 0x0b81f7ead8461fc1
	h := fnv.New64a()
	n := 0
	rng := rand.New(rand.NewSource(156))
	for n < 200 {
		b := randomQuizLikeBoard(rng)
		if b.Winner() != None || bothAllHome(&b) {
			continue
		}
		b.Turn = None
		b.Dice = [2]int8{}
		b.Remaining = nil
		p := EstimateProbs(&b)
		var buf [24]byte
		binary.LittleEndian.PutUint64(buf[0:8], math.Float64bits(p.Win))
		binary.LittleEndian.PutUint64(buf[8:16], math.Float64bits(p.Gammon))
		binary.LittleEndian.PutUint64(buf[16:24], math.Float64bits(p.LoseGammon))
		h.Write(buf[:])
		n++
	}
	if got := h.Sum64(); got != want {
		t.Fatalf("non-bear-off snapshot %x, want %x", got, want)
	}
}

func randomQuizLikeBoard(rng *rand.Rand) Board {
	b := NewStartingBoard()
	b.Turn = White
	steps := rng.Intn(40)
	for i := 0; i < steps; i++ {
		if b.Winner() != None {
			break
		}
		b.SetDice(int8(rng.Intn(6)+1), int8(rng.Intn(6)+1))
		moves := b.LegalMoves()
		if len(moves) == 0 {
			break
		}
		b.ApplyMoveForced(moves[rng.Intn(len(moves))])
		b.Turn = b.Turn.Opp()
	}
	return b
}

func TestBearoffEqualRaceProbsIsHalf(t *testing.T) {
	b := mustRefBoard(t, "XGID=--EEE----------------eee--:0:0:1:00:0:0:0:0:10")
	if !bothAllHome(&b) {
		t.Fatal("expected both all-home")
	}
	p := raceProbs(&b)
	if math.Abs(p.Win-0.5) > 1e-6 {
		t.Fatalf("checker-only equal bear-off W=%f, want 0.5", p.Win)
	}
}
