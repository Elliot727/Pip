package api

import (
	"net/http"
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/game"
)

func TestStartAsBlack(t *testing.T) {
	h := New(game.NewStore(nil)).Handler()
	rec := doJSON(t, h, http.MethodPost, "/api/v1/game/start", map[string]any{
		"difficulty": "random",
		"humanColor": "black",
		"seed":       int64(7),
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, body %s", rec.Code, rec.Body.String())
	}
	var st struct {
		HumanColor string `json:"humanColor"`
		Turn       string `json:"turn"`
		GameOver   bool   `json:"gameOver"`
	}
	decodeJSON(t, rec, &st)
	if st.HumanColor != "black" {
		t.Fatalf("humanColor %q, want black", st.HumanColor)
	}
	if st.GameOver {
		t.Fatal("opening finished")
	}
	if st.Turn != "black" {
		t.Fatalf("turn %q, want black after sitting as black", st.Turn)
	}
}

func TestStartOmitsHumanColorWhite(t *testing.T) {
	h := New(game.NewStore(nil)).Handler()
	rec := doJSON(t, h, http.MethodPost, "/api/v1/game/start", map[string]any{
		"difficulty": "random",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, body %s", rec.Code, rec.Body.String())
	}
	var st struct {
		HumanColor string `json:"humanColor"`
	}
	decodeJSON(t, rec, &st)
	if st.HumanColor != "white" {
		t.Fatalf("humanColor %q, want white", st.HumanColor)
	}
}

func TestStartRejectsHumanColor(t *testing.T) {
	h := New(game.NewStore(nil)).Handler()
	rec := doJSON(t, h, http.MethodPost, "/api/v1/game/start", map[string]any{
		"difficulty": "random",
		"humanColor": "green",
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status %d, want 400, body %s", rec.Code, rec.Body.String())
	}
}

func TestMoveAcceptedOnBlackTurn(t *testing.T) {
	h := New(game.NewStore(nil)).Handler()
	board := bg.NewStartingBoard()
	board.Turn = bg.Black
	board.SetDice(3, 1)
	rec := doJSON(t, h, http.MethodPost, "/api/v1/game/xgid", map[string]any{
		"xgid":       bg.EncodeXGID(&board),
		"difficulty": "random",
		"humanColor": "black",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("load %d %s", rec.Code, rec.Body.String())
	}
	var st struct {
		ID         string    `json:"id"`
		HumanColor string    `json:"humanColor"`
		Turn       string    `json:"turn"`
		LegalMoves []bg.Move `json:"legalMoves"`
		GameOver   bool      `json:"gameOver"`
	}
	decodeJSON(t, rec, &st)
	if st.HumanColor != "black" || st.Turn != "black" || st.GameOver {
		t.Fatalf("loaded %+v", st)
	}
	if len(st.LegalMoves) == 0 {
		t.Fatal("expected legal black moves")
	}
	rec = doJSON(t, h, http.MethodPost, "/api/v1/game/"+st.ID+"/move", map[string]any{
		"plays": st.LegalMoves[0].Plays,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("move %d %s", rec.Code, rec.Body.String())
	}
	var after struct {
		Error string `json:"error"`
		Turn  string `json:"turn"`
	}
	decodeJSON(t, rec, &after)
	if after.Error != "" {
		t.Fatalf("move error %q", after.Error)
	}
}
