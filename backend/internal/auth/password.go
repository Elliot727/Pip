package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
)

// MinPasswordLen is the sign-up floor (PIP-228).
const MinPasswordLen = 10

const (
	argonTime    = 2
	argonMemory  = 19 * 1024
	argonThreads = 1
	argonKeyLen  = 32
	saltLen      = 16
)

// HashPassword returns an encoded argon2id hash. Plaintext is never stored.
func HashPassword(password string) (string, error) {
	if len(password) < MinPasswordLen {
		return "", fmt.Errorf("password must be at least %d characters", MinPasswordLen)
	}
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	hash := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, argonKeyLen)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, argonMemory, argonTime, argonThreads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(hash),
	), nil
}

// VerifyPassword reports whether password matches an encoded argon2id hash.
func VerifyPassword(encoded, password string) bool {
	salt, want, time, memory, threads, keyLen, ok := parseArgon2(encoded)
	if !ok {
		return false
	}
	got := argon2.IDKey([]byte(password), salt, time, memory, threads, uint32(keyLen))
	return subtle.ConstantTimeCompare(want, got) == 1
}

func parseArgon2(encoded string) (salt, hash []byte, time, memory uint32, threads uint8, keyLen int, ok bool) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return nil, nil, 0, 0, 0, 0, false
	}
	if !strings.HasPrefix(parts[2], "v=") {
		return nil, nil, 0, 0, 0, 0, false
	}
	params := strings.Split(parts[3], ",")
	if len(params) != 3 {
		return nil, nil, 0, 0, 0, 0, false
	}
	mem, err1 := atoiPrefix(params[0], "m=")
	t, err2 := atoiPrefix(params[1], "t=")
	p, err3 := atoiPrefix(params[2], "p=")
	if err1 != nil || err2 != nil || err3 != nil || mem < 1 || t < 1 || p < 1 || p > 255 {
		return nil, nil, 0, 0, 0, 0, false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return nil, nil, 0, 0, 0, 0, false
	}
	hash, err = base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(hash) == 0 || len(salt) == 0 {
		return nil, nil, 0, 0, 0, 0, false
	}
	return salt, hash, uint32(t), uint32(mem), uint8(p), len(hash), true
}

func atoiPrefix(s, prefix string) (int, error) {
	if !strings.HasPrefix(s, prefix) {
		return 0, fmt.Errorf("missing %s", prefix)
	}
	return strconv.Atoi(s[len(prefix):])
}
