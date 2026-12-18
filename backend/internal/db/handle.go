package db

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/Elliot727/pip-backend/internal/bg"
)

const (
	HandleMinLen    = 3
	HandleMaxLen    = 20
	HandleCooldown  = 14 * 24 * time.Hour
	DefaultAvatarID = "pip"
)

// ErrHandleInvalid is a handle that fails length or character rules.
var ErrHandleInvalid = fmt.Errorf("handle must be %d–%d letters, numbers, or underscores", HandleMinLen, HandleMaxLen)

// ErrHandleReserved is a bot, staff, or system handle.
var ErrHandleReserved = errors.New("handle is reserved")

// ErrCountryInvalid is a country that is not a 2-letter code (or empty).
var ErrCountryInvalid = errors.New("country must be a 2-letter code")

// ErrAvatarInvalid is an avatar outside the built-in set.
var ErrAvatarInvalid = errors.New("unknown avatar")

// AvatarIDs is the built-in avatar set (no uploads).
var AvatarIDs = []string{"pip", "blot", "cube", "ace", "prime", "race"}

var (
	reservedOnce sync.Once
	reserved     map[string]struct{}
)

func foldHandle(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch {
		case r >= 'A' && r <= 'Z':
			b.WriteRune(r - 'A' + 'a')
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '_':
			b.WriteRune(r)
		}
	}
	return b.String()
}

func reservedHandles() map[string]struct{} {
	reservedOnce.Do(func() {
		reserved = map[string]struct{}{
			"pip": {}, "admin": {}, "system": {}, "staff": {}, "me": {},
		}
		for d := bg.DiffRandom; d <= bg.DiffMax; d++ {
			reserved[strings.ToLower(d.String())] = struct{}{}
			reserved[foldHandle(d.String())] = struct{}{}
			reserved[foldHandle(d.Label())] = struct{}{}
		}
		// Frontend bot display names (PIP-245) after stripping punctuation.
		for _, name := range []string{
			"Random", "0-Ply Basic", "0-Ply Aggressive",
			"1-Ply Narrow", "1-Ply Full", "1-Ply + Eval",
			"2-Ply Narrow", "2-Ply Standard", "2-Ply Wide", "2-Ply + Rollout",
			"3-Ply Narrow", "3-Ply Standard", "4-Ply Narrow", "3-Ply + Rollout",
		} {
			reserved[foldHandle(name)] = struct{}{}
		}
	})
	return reserved
}

func validHandleChars(s string) bool {
	for _, r := range s {
		if r > unicode.MaxASCII {
			return false
		}
		ok := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_'
		if !ok {
			return false
		}
	}
	return true
}

// ValidateHandle checks length, charset, and the reserved list.
func ValidateHandle(handle string) error {
	handle = strings.TrimSpace(handle)
	if len(handle) < HandleMinLen || len(handle) > HandleMaxLen || !validHandleChars(handle) {
		return ErrHandleInvalid
	}
	set := reservedHandles()
	if _, ok := set[strings.ToLower(handle)]; ok {
		return ErrHandleReserved
	}
	if _, ok := set[foldHandle(handle)]; ok {
		return ErrHandleReserved
	}
	return nil
}

// NormalizeCountry returns an empty string to clear, or an uppercase ISO 3166-1 alpha-2 code.
func NormalizeCountry(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", nil
	}
	if len(s) != 2 {
		return "", ErrCountryInvalid
	}
	for _, r := range s {
		if r < 'A' || r > 'z' || (r > 'Z' && r < 'a') {
			return "", ErrCountryInvalid
		}
	}
	return strings.ToUpper(s), nil
}

// NormalizeAvatarID returns a built-in avatar id.
func NormalizeAvatarID(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return DefaultAvatarID, nil
	}
	for _, id := range AvatarIDs {
		if s == id {
			return id, nil
		}
	}
	return "", ErrAvatarInvalid
}
