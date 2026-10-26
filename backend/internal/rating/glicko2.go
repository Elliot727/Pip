// Package rating implements Glicko-2 ratings (Mark Glickman) for Pip players/bots.
package rating

import "math"

// Standard Glicko-2 scale constants.
const (
	DefaultRating     = 1500.0
	DefaultRD         = 350.0
	DefaultVolatility = 0.06
	// System constant τ — volatility change constraint (typical 0.3–1.2).
	Tau = 0.5
	// Conversion scale: glicko2 unit ↔ Glicko rating points.
	glickoScale = 173.7178
	// Convergence epsilon for Illinois algorithm on volatility.
	volEpsilon = 1e-6
)

// Rating is a Glicko-2 rating state in displayed units (R≈1500, RD≈350).
type Rating struct {
	R   float64 // rating
	RD  float64 // rating deviation
	Vol float64 // volatility σ
}

func Default() Rating {
	return Rating{R: DefaultRating, RD: DefaultRD, Vol: DefaultVolatility}
}

// Result for the player: 1 win, 0 loss, 0.5 draw (we use no draws in money BG).
type Result struct {
	Opp Rating
	S   float64 // score vs opponent
}

// Update applies a period of games (one or more results) and returns the new rating.
func (r Rating) Update(results []Result) Rating {
	if len(results) == 0 {
		// Increase RD for inactivity (one “rating period”) — mild step
		phi := r.phi()
		phi = math.Sqrt(phi*phi + r.Vol*r.Vol)
		phi = math.Min(phi, 350.0/glickoScale) // cap
		return Rating{R: r.R, RD: phi * glickoScale, Vol: r.Vol}
	}

	mu := r.mu()
	phi := r.phi()
	sigma := r.Vol

	// Step 2–3: g(φ), E, v, delta
	var vInv, deltaNum float64
	for _, res := range results {
		oj := res.Opp
		phij := oj.phi()
		gj := g(phij)
		ej := e(mu, oj.mu(), phij)
		vInv += gj * gj * ej * (1 - ej)
		deltaNum += gj * (res.S - ej)
	}
	if vInv < 1e-18 {
		return r
	}
	v := 1.0 / vInv
	delta := v * deltaNum

	// Step 4: new volatility σ'
	sigmaPrime := newVolatility(sigma, phi, v, delta)

	// Step 5–6: new φ*, φ', μ'
	phiStar := math.Sqrt(phi*phi + sigmaPrime*sigmaPrime)
	phiPrime := 1.0 / math.Sqrt(1.0/(phiStar*phiStar)+1.0/v)
	muPrime := mu + phiPrime*phiPrime*deltaNum

	return Rating{
		R:   muPrime*glickoScale + DefaultRating,
		RD:  phiPrime * glickoScale,
		Vol: sigmaPrime,
	}
}

// UpdateOne is a convenience single-game update.
func (r Rating) UpdateOne(opp Rating, score float64) Rating {
	return r.Update([]Result{{Opp: opp, S: score}})
}

func (r Rating) mu() float64  { return (r.R - DefaultRating) / glickoScale }
func (r Rating) phi() float64 { return r.RD / glickoScale }

func g(phi float64) float64 {
	return 1.0 / math.Sqrt(1.0+3.0*phi*phi/(math.Pi*math.Pi))
}

func e(mu, muJ, phiJ float64) float64 {
	return 1.0 / (1.0 + math.Exp(-g(phiJ)*(mu-muJ)))
}

// newVolatility solves for σ' via the Illinois / regula-falsi method (Glickman).
func newVolatility(sigma, phi, v, delta float64) float64 {
	a := math.Log(sigma * sigma)
	delta2 := delta * delta
	phi2 := phi * phi
	tau := Tau

	f := func(x float64) float64 {
		ex := math.Exp(x)
		num := ex * (delta2 - phi2 - v - ex)
		den := 2.0 * (phi2 + v + ex) * (phi2 + v + ex)
		return num/den - (x-a)/(tau*tau)
	}

	A := a
	var B float64
	if delta2 > phi2+v {
		B = math.Log(delta2 - phi2 - v)
	} else {
		k := 1.0
		for f(a-k*tau) < 0 {
			k++
			if k > 100 {
				return sigma
			}
		}
		B = a - k*tau
	}

	fA, fB := f(A), f(B)
	for i := 0; i < 100; i++ {
		if math.Abs(B-A) <= volEpsilon {
			break
		}
		C := A + (A-B)*fA/(fB-fA)
		fC := f(C)
		if fC*fB <= 0 {
			A, fA = B, fB
		} else {
			fA /= 2
		}
		B, fB = C, fC
	}
	return math.Exp(A / 2)
}

// ExpectedScore is the Glicko-2 win probability for player vs opp.
func ExpectedScore(player, opp Rating) float64 {
	return e(player.mu(), opp.mu(), opp.phi())
}

// DisplayElo is a rounded rating for UI (still Glicko R).
func (r Rating) DisplayElo() int {
	return int(math.Round(r.R))
}
