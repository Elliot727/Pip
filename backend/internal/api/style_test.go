package api

import (
	"net/http"
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/game"
)

func TestStartAcceptsStyle(t *testing.T) {
	h := New(game.NewStore(nil)).Handler()
	rec := doJSON(t, h, http.MethodPost, "/api/v1/game/start", map[string]any{
		"difficulty": "basic",
		"style":      "prime",
		"seed":       int64(3),
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, body %s", rec.Code, rec.Body.String())
	}
	var st struct {
		BotStyle string `json:"botStyle"`
		BotLevel string `json:"botLevel"`
	}
	decodeJSON(t, rec, &st)
	if st.BotStyle != "prime" || st.BotLevel != "basic" {
		t.Fatalf("got %+v", st)
	}
}

func TestStartOmitsStandardStyle(t *testing.T) {
	h := New(game.NewStore(nil)).Handler()
	rec := doJSON(t, h, http.MethodPost, "/api/v1/game/start", map[string]any{
		"difficulty": "random",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, body %s", rec.Code, rec.Body.String())
	}
	var st struct {
		BotStyle string `json:"botStyle"`
	}
	decodeJSON(t, rec, &st)
	if st.BotStyle != "" {
		t.Fatalf("botStyle %q, want omitted", st.BotStyle)
	}
}

func TestStartRejectsStyle(t *testing.T) {
	h := New(game.NewStore(nil)).Handler()
	rec := doJSON(t, h, http.MethodPost, "/api/v1/game/start", map[string]any{
		"difficulty": "basic",
		"style":      "sniper",
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status %d, want 400, body %s", rec.Code, rec.Body.String())
	}
}

func TestLoadXGIDStyle(t *testing.T) {
	h := New(game.NewStore(nil)).Handler()
	board := bg.NewStartingBoard()
	board.Turn = bg.White
	board.SetDice(3, 1)
	rec := doJSON(t, h, http.MethodPost, "/api/v1/game/xgid", map[string]any{
		"xgid":       bg.EncodeXGID(&board),
		"difficulty": "basic",
		"style":      "race",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, body %s", rec.Code, rec.Body.String())
	}
	var st struct {
		BotStyle string `json:"botStyle"`
	}
	decodeJSON(t, rec, &st)
	if st.BotStyle != "race" {
		t.Fatalf("botStyle %q", st.BotStyle)
	}
}
