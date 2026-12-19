package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Elliot727/pip-backend/internal/auth"
	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/game"
)

func TestAuthSignupSigninMeSignout(t *testing.T) {
	database := db.OpenTest(t)
	h := New(game.NewStore(database)).Handler()

	signup := doJSON(t, h, http.MethodPost, "/api/auth/signup", map[string]any{
		"handle":   "maya",
		"password": "password10",
		"email":    "maya@example.com",
	})
	if signup.Code != http.StatusCreated {
		t.Fatalf("signup %d %s", signup.Code, signup.Body.String())
	}
	var created accountResponse
	decodeJSON(t, signup, &created)
	if created.Account.ID == "" || created.Account.Handle != "maya" || created.Account.CreatedAt == 0 {
		t.Fatalf("account %+v", created.Account)
	}
	assertNoSecrets(t, signup.Body.Bytes())
	tok := mustCookie(t, signup, auth.CookieName)
	if tok == "" {
		t.Fatal("missing session cookie")
	}
	c := cookieNamed(t, signup, auth.CookieName)
	if !c.HttpOnly || c.Path != "/" || c.SameSite != http.SameSiteLaxMode {
		t.Fatalf("cookie %+v", c)
	}

	me := doJSONCookie(t, h, http.MethodGet, "/api/auth/me", nil, tok)
	if me.Code != http.StatusOK {
		t.Fatalf("me %d %s", me.Code, me.Body.String())
	}
	var mine accountResponse
	decodeJSON(t, me, &mine)
	if mine.Account.ID != created.Account.ID || mine.Account.Handle != "maya" {
		t.Fatalf("me %+v", mine.Account)
	}
	assertNoSecrets(t, me.Body.Bytes())

	anon := doJSON(t, h, http.MethodGet, "/api/auth/me", nil)
	if anon.Code != http.StatusUnauthorized {
		t.Fatalf("anon me %d", anon.Code)
	}

	dup := doJSON(t, h, http.MethodPost, "/api/auth/signup", map[string]any{
		"handle":   "MAYA",
		"password": "password10",
	})
	if dup.Code != http.StatusConflict {
		t.Fatalf("dup %d %s", dup.Code, dup.Body.String())
	}

	weak := doJSON(t, h, http.MethodPost, "/api/auth/signup", map[string]any{
		"handle":   "other",
		"password": "short",
	})
	if weak.Code != http.StatusBadRequest {
		t.Fatalf("weak %d %s", weak.Code, weak.Body.String())
	}

	bad := doJSON(t, h, http.MethodPost, "/api/auth/signin", map[string]any{
		"handle":   "maya",
		"password": "wrongpassxx",
	})
	if bad.Code != http.StatusUnauthorized {
		t.Fatalf("bad signin %d %s", bad.Code, bad.Body.String())
	}

	in := doJSON(t, h, http.MethodPost, "/api/auth/signin", map[string]any{
		"handle":   "maya",
		"password": "password10",
	})
	if in.Code != http.StatusOK {
		t.Fatalf("signin %d %s", in.Code, in.Body.String())
	}
	assertNoSecrets(t, in.Body.Bytes())
	tok2 := mustCookie(t, in, auth.CookieName)

	out := doJSONCookie(t, h, http.MethodPost, "/api/auth/signout", nil, tok2)
	if out.Code != http.StatusNoContent {
		t.Fatalf("signout %d %s", out.Code, out.Body.String())
	}
	after := doJSONCookie(t, h, http.MethodGet, "/api/auth/me", nil, tok2)
	if after.Code != http.StatusUnauthorized {
		t.Fatalf("me after signout %d %s", after.Code, after.Body.String())
	}
}

func TestAuthUnsignedPlayStillWorks(t *testing.T) {
	_, h := newHandler(t)
	rec := doJSON(t, h, http.MethodPost, "/api/v1/game/start", map[string]any{
		"difficulty": "random",
		"seed":       int64(1),
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("start %d %s", rec.Code, rec.Body.String())
	}
	quiz := httptest.NewRecorder()
	h.ServeHTTP(quiz, httptest.NewRequest(http.MethodGet, "/api/v1/quiz/rating", nil))
	if quiz.Code != http.StatusOK {
		t.Fatalf("quiz rating %d %s", quiz.Code, quiz.Body.String())
	}
	hist := httptest.NewRecorder()
	h.ServeHTTP(hist, httptest.NewRequest(http.MethodGet, "/api/v1/history", nil))
	if hist.Code != http.StatusOK {
		t.Fatalf("history %d %s", hist.Code, hist.Body.String())
	}
}

func doJSONCookie(t *testing.T, h http.Handler, method, path string, body any, token string) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	if token != "" {
		req.AddCookie(&http.Cookie{Name: auth.CookieName, Value: token})
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func mustCookie(t *testing.T, rec *httptest.ResponseRecorder, name string) string {
	t.Helper()
	c := cookieNamed(t, rec, name)
	if c.Value == "" {
		t.Fatal("empty cookie")
	}
	return c.Value
}

func cookieNamed(t *testing.T, rec *httptest.ResponseRecorder, name string) *http.Cookie {
	t.Helper()
	for _, c := range rec.Result().Cookies() {
		if c.Name == name {
			return c
		}
	}
	t.Fatalf("missing cookie %s; headers %v", name, rec.Header().Values("Set-Cookie"))
	return nil
}

func assertNoSecrets(t *testing.T, body []byte) {
	t.Helper()
	s := strings.ToLower(string(body))
	for _, secret := range []string{"password", "email", "token", "password_hash", "token_hash"} {
		if strings.Contains(s, `"`+secret+`"`) {
			t.Fatalf("response leaked %s: %s", secret, body)
		}
	}
}

func TestAuthenticatedServerRequiresSignInForWorkspace(t *testing.T) {
	h := NewAuthenticated(game.NewStore(nil)).Handler()
	rec := doJSON(t, h, http.MethodGet, "/api/v1/history", nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("workspace status %d, want %d: %s", rec.Code, http.StatusUnauthorized, rec.Body.String())
	}
}
