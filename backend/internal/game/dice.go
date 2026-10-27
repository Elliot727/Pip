package game

import (
	crand "crypto/rand"
	"encoding/binary"
	"math/big"
	"math/rand"
	mrand "math/rand/v2"
)

// rollDie returns a fair face in 1..6.
// Uses crypto/rand with rejection sampling (no modulo bias). Falls back to
// math/rand/v2 if crypto is unavailable.
func rollDie() int8 {
	// Rejection: 252 is largest multiple of 6 below 256 → uniform remainders 0..5
	for i := 0; i < 32; i++ {
		var b [1]byte
		if _, err := crand.Read(b[:]); err != nil {
			break
		}
		if b[0] < 252 {
			return int8(b[0]%6) + 1
		}
	}
	// Fallback (still uniform): IntN is unbiased
	return int8(mrand.IntN(6) + 1)
}

// rollDice returns two independent fair dice (order is just display).
func rollDice() (int8, int8) {
	return rollDie(), rollDie()
}

// rollDieBig is an alternate crypto path (used in tests for cross-check).
func rollDieBig() (int8, error) {
	n, err := crand.Int(crand.Reader, big.NewInt(6))
	if err != nil {
		return 0, err
	}
	return int8(n.Int64()) + 1, nil
}

// seedFromCrypto pulls 8 bytes for optional explicit RNG (tests / future use).
func seedFromCrypto() uint64 {
	var b [8]byte
	if _, err := crand.Read(b[:]); err != nil {
		return mrand.Uint64()
	}
	return binary.LittleEndian.Uint64(b[:])
}

// newDiceRNG returns a per-game generator. seed is the full int64 bit pattern.
func newDiceRNG(seed int64) *rand.Rand {
	return rand.New(rand.NewSource(seed))
}

func (sess *Session) rollDie() int8 {
	return int8(sess.rng.Intn(6) + 1)
}

func (sess *Session) rollDice() (int8, int8) {
	return sess.rollDie(), sess.rollDie()
}
