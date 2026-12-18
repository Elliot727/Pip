package auth

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestNewTokenIsHashed(t *testing.T) {
	plain, hash, err := NewToken()
	if err != nil {
		t.Fatal(err)
	}
	if plain == "" || hash == "" {
		t.Fatal("empty token")
	}
	if plain == hash {
		t.Fatal("token hash equals plaintext")
	}
	if HashToken(plain) != hash {
		t.Fatal("HashToken mismatch")
	}
	if strings.Contains(hash, plain) {
		t.Fatal("hash contains plaintext token")
	}
}

func TestSessionCookieFlags(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/auth/signin", nil)
	SetSessionCookie(rec, req, "tok", time.Now().Add(time.Hour))
	c := cookieNamed(t, rec, CookieName)
	if !c.HttpOnly || c.Path != "/" || c.SameSite != http.SameSiteLaxMode {
		t.Fatalf("cookie %+v", c)
	}
	if c.Secure {
		t.Fatal("Secure set on HTTP request")
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/auth/signin", nil)
	req.TLS = &tls.ConnectionState{}
	SetSessionCookie(rec, req, "tok", time.Now().Add(time.Hour))
	c = cookieNamed(t, rec, CookieName)
	if !c.Secure {
		t.Fatal("Secure unset on TLS request")
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/auth/signin", nil)
	req.Header.Set("X-Forwarded-Proto", "https")
	SetSessionCookie(rec, req, "tok", time.Now().Add(time.Hour))
	c = cookieNamed(t, rec, CookieName)
	if !c.Secure {
		t.Fatal("Secure unset on X-Forwarded-Proto https")
	}
}

func TestClearSessionCookie(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/auth/signout", nil)
	ClearSessionCookie(rec, req)
	c := cookieNamed(t, rec, CookieName)
	if c.MaxAge >= 0 || c.Value != "" {
		t.Fatalf("clear cookie %+v", c)
	}
}

func cookieNamed(t *testing.T, rec *httptest.ResponseRecorder, name string) *http.Cookie {
	t.Helper()
	for _, c := range rec.Result().Cookies() {
		if c.Name == name {
			return c
		}
	}
	t.Fatalf("missing cookie %s", name)
	return nil
}
