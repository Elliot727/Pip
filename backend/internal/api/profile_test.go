package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Elliot727/pip-backend/internal/auth"
	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/game"
)

func TestProfilesMeAndPublic(t *testing.T) {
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
	tok := mustCookie(t, signup, auth.CookieName)

	anon := doJSON(t, h, http.MethodGet, "/api/profiles/me", nil)
	if anon.Code != http.StatusUnauthorized {
		t.Fatalf("anon me %d", anon.Code)
	}

	me := doJSONCookie(t, h, http.MethodGet, "/api/profiles/me", nil, tok)
	if me.Code != http.StatusOK {
		t.Fatalf("me %d %s", me.Code, me.Body.String())
	}
	assertNoSecrets(t, me.Body.Bytes())
	var mine profileJSON
	decodeJSON(t, me, &mine)
	if mine.Handle != "maya" || mine.JoinedAt == 0 || mine.AvatarID != db.DefaultAvatarID {
		t.Fatalf("me %+v", mine)
	}
	if mine.Online.Rating != nil || mine.Online.LeagueTier != nil || mine.Online.GamesPlayed != 0 {
		t.Fatalf("online %+v", mine.Online)
	}

	pub := doJSON(t, h, http.MethodGet, "/api/profiles/MAYA", nil)
	if pub.Code != http.StatusOK {
		t.Fatalf("public %d %s", pub.Code, pub.Body.String())
	}
	assertNoSecrets(t, pub.Body.Bytes())
	var seen profileJSON
	decodeJSON(t, pub, &seen)
	if seen.Handle != "maya" || seen.Country != nil {
		t.Fatalf("public %+v", seen)
	}

	missing := doJSON(t, h, http.MethodGet, "/api/profiles/nobody_here", nil)
	if missing.Code != http.StatusNotFound {
		t.Fatalf("missing %d %s", missing.Code, missing.Body.String())
	}
}

func TestPatchProfileHandleRulesAndCooldown(t *testing.T) {
	database := db.OpenTest(t)
	h := New(game.NewStore(database)).Handler()

	signup := doJSON(t, h, http.MethodPost, "/api/auth/signup", map[string]any{
		"handle":   "maya",
		"password": "password10",
	})
	tok := mustCookie(t, signup, auth.CookieName)

	bad := doJSONCookie(t, h, http.MethodPatch, "/api/profiles/me", map[string]any{"handle": "ab"}, tok)
	if bad.Code != http.StatusBadRequest {
		t.Fatalf("short %d %s", bad.Code, bad.Body.String())
	}

	reserved := doJSONCookie(t, h, http.MethodPatch, "/api/profiles/me", map[string]any{"handle": "admin"}, tok)
	if reserved.Code != http.StatusBadRequest || !strings.Contains(reserved.Body.String(), "reserved") {
		t.Fatalf("reserved %d %s", reserved.Code, reserved.Body.String())
	}

	cool := doJSONCookie(t, h, http.MethodPatch, "/api/profiles/me", map[string]any{"handle": "maya2"}, tok)
	if cool.Code != http.StatusBadRequest || !strings.Contains(cool.Body.String(), "14 days") {
		t.Fatalf("cooldown %d %s", cool.Code, cool.Body.String())
	}

	ok := doJSONCookie(t, h, http.MethodPatch, "/api/profiles/me", map[string]any{
		"country":  "gb",
		"avatarId": "blot",
	}, tok)
	if ok.Code != http.StatusOK {
		t.Fatalf("patch fields %d %s", ok.Code, ok.Body.String())
	}
	assertNoSecrets(t, ok.Body.Bytes())
	var got profileJSON
	decodeJSON(t, ok, &got)
	if got.Handle != "maya" || got.Country == nil || *got.Country != "GB" || got.AvatarID != "blot" {
		t.Fatalf("patched %+v", got)
	}

	other := doJSON(t, h, http.MethodPost, "/api/auth/signup", map[string]any{
		"handle":   "other",
		"password": "password10",
	})
	if other.Code != http.StatusCreated {
		t.Fatalf("other %d %s", other.Code, other.Body.String())
	}
	acct, err := database.GetAccountByHandle("maya")
	if err != nil {
		t.Fatal(err)
	}
	later := time.Now().Add(db.HandleCooldown + time.Minute)
	takenName := "other"
	if _, err := database.UpdateProfile(acct.ID, db.ProfileUpdate{Handle: &takenName}, later); err != db.ErrHandleTaken {
		t.Fatalf("taken %v", err)
	}
}

func TestPatchProfileHandleChangeAfterCooldown(t *testing.T) {
	database := db.OpenTest(t)
	h := New(game.NewStore(database)).Handler()
	signup := doJSON(t, h, http.MethodPost, "/api/auth/signup", map[string]any{
		"handle":   "maya",
		"password": "password10",
	})
	tok := mustCookie(t, signup, auth.CookieName)
	acct, err := database.GetAccountByHandle("maya")
	if err != nil {
		t.Fatal(err)
	}
	later := time.Now().Add(db.HandleCooldown + time.Minute)
	next := "maya_two"
	updated, err := database.UpdateProfile(acct.ID, db.ProfileUpdate{Handle: &next}, later)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Handle != "maya_two" {
		t.Fatalf("handle %s", updated.Handle)
	}
	me := doJSONCookie(t, h, http.MethodGet, "/api/profiles/me", nil, tok)
	var got profileJSON
	decodeJSON(t, me, &got)
	if got.Handle != "maya_two" {
		t.Fatalf("me after change %+v", got)
	}
	assertNoSecrets(t, me.Body.Bytes())
}

func TestSignupRejectsReservedHandle(t *testing.T) {
	database := db.OpenTest(t)
	h := New(game.NewStore(database)).Handler()
	rec := doJSON(t, h, http.MethodPost, "/api/auth/signup", map[string]any{
		"handle":   "admin",
		"password": "password10",
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("signup reserved %d %s", rec.Code, rec.Body.String())
	}
}

func TestPublicProfileJSONOmitsSecrets(t *testing.T) {
	database := db.OpenTest(t)
	h := New(game.NewStore(database)).Handler()
	doJSON(t, h, http.MethodPost, "/api/auth/signup", map[string]any{
		"handle":   "maya",
		"password": "password10",
		"email":    "maya@example.com",
	})
	rec := doJSON(t, h, http.MethodGet, "/api/profiles/maya", nil)
	var raw map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"email", "password", "passwordHash", "token", "id"} {
		if _, ok := raw[k]; ok {
			t.Fatalf("leaked %s: %s", k, rec.Body.String())
		}
	}
	online, _ := raw["online"].(map[string]any)
	if online["rating"] != nil || online["leagueTier"] != nil {
		t.Fatalf("online %v", online)
	}
}
