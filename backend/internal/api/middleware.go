package api

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"net/http"
	"runtime/debug"
	"strings"
	"time"
)

// jsonBodyMaxBytes is the default POST cap. Analyze with a full played list,
// spectate, and apply are a few kilobytes; 64 KiB is >10× that.
const jsonBodyMaxBytes = 64 << 10

type requestIDKey struct{}

func withRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := incomingRequestID(r.Header.Get("X-Request-Id"))
		if id == "" {
			id = newRequestID()
		}
		w.Header().Set("X-Request-Id", id)
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), requestIDKey{}, id)))
	})
}

func requestIDFrom(r *http.Request) string {
	if v, ok := r.Context().Value(requestIDKey{}).(string); ok {
		return v
	}
	return ""
}

func incomingRequestID(s string) string {
	if s == "" || len(s) > 64 {
		return ""
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'A' && c <= 'Z', c >= 'a' && c <= 'z', c >= '0' && c <= '9', c == '-':
		default:
			return ""
		}
	}
	return s
}

func newRequestID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b[:])
}

func recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			rec := recover()
			if rec == nil {
				return
			}
			if rec == http.ErrAbortHandler {
				panic(rec)
			}
			id := requestIDFrom(r)
			if id == "" {
				id = w.Header().Get("X-Request-Id")
			}
			log.Printf("panic %s %s %s: %v\n%s", id, r.Method, r.URL.Path, rec, debug.Stack())
			writeErr(w, http.StatusInternalServerError, "internal error")
		}()
		next.ServeHTTP(w, r)
	})
}

func limitJSONBody(next http.Handler) http.Handler {
	return limitBody(jsonBodyMaxBytes)(next)
}

func limitImportBody(next http.Handler) http.Handler {
	return limitBody(importMaxBytes)(next)
}

func limitRequestBody(next http.Handler) http.Handler {
	jsonH := limitJSONBody(next)
	importH := limitImportBody(next)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/v1/import/") {
			importH.ServeHTTP(w, r)
			return
		}
		jsonH.ServeHTTP(w, r)
	})
}

func limitBody(n int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.Body = http.MaxBytesReader(w, r.Body, n)
			next.ServeHTTP(w, r)
		})
	}
}

// requireSignIn gates the user workspace. Authentication is deliberately
// checked at the HTTP boundary so no handler can accidentally persist data as
// an anonymous player.
func (s *Server) requireSignIn(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := s.accountFromRequest(r); err != nil {
			writeErr(w, http.StatusUnauthorized, "sign in required")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) requireWorkspaceSignIn(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s != nil && s.RequireAuth && strings.HasPrefix(r.URL.Path, "/api/v1/") {
			if _, err := s.accountFromRequest(r); err != nil {
				writeErr(w, http.StatusUnauthorized, "sign in required")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func bodyTooLarge(err error) bool {
	var maxBytes *http.MaxBytesError
	return errors.As(err, &maxBytes)
}

func writeBodyTooLarge(w http.ResponseWriter) {
	writeErr(w, http.StatusRequestEntityTooLarge, "request too large")
}

func writeDecodeErr(w http.ResponseWriter, err error) {
	if bodyTooLarge(err) {
		writeBodyTooLarge(w)
		return
	}
	writeErr(w, http.StatusBadRequest, "invalid json")
}
