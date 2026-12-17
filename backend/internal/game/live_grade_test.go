package game

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
)

func contact54Board() bg.Board {
	b := bg.NewStartingBoard()
	b.Turn = bg.White
	b.SetDice(5, 4)
	return b
}

func TestApplyHumanLastGradeUsesPly1Engine(t *testing.T) {
	store := NewStore(nil)
	board := contact54Board()
	static := bg.RankedStaticMoves(board)
	if len(static) < 2 {
		t.Fatal("need a choice")
	}
	sess, err := store.LoadXGID(bg.EncodeXGID(&board), bg.DiffPly1Full, bg.White, bg.StyleStandard)
	if err != nil {
		t.Fatal(err)
	}
	out, err := store.ApplyHuman(sess.ID, static[0].Move)
	if err != nil {
		t.Fatal(err)
	}
	g := out.LastGrade
	if g == nil {
		t.Fatal("lastGrade missing")
	}
	if g.Engine != bg.GradeReference.String() {
		t.Fatalf("engine %q", g.Engine)
	}
	if g.StaticRank != 1 {
		t.Fatalf("staticRank %d", g.StaticRank)
	}
	if g.SearchRank < 2 {
		t.Fatalf("searchRank %d, want > 1", g.SearchRank)
	}
	if g.Rank != g.SearchRank {
		t.Fatalf("rank %d searchRank %d", g.Rank, g.SearchRank)
	}
	if g.Loss != g.SearchLoss {
		t.Fatalf("loss %v searchLoss %v", g.Loss, g.SearchLoss)
	}
	if g.Label != bg.GradeLabel(g.Loss) {
		t.Fatalf("label %q for loss %v", g.Label, g.Loss)
	}

	pub := store.Public(out)
	raw, err := json.Marshal(pub.LastGrade)
	if err != nil {
		t.Fatal(err)
	}
	var payload struct {
		Engine     string `json:"engine"`
		Rank       int    `json:"rank"`
		StaticRank int    `json:"staticRank"`
		SearchRank int    `json:"searchRank"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Engine != bg.GradeReference.String() || payload.StaticRank != 1 || payload.SearchRank < 2 || payload.Rank != payload.SearchRank {
		t.Fatalf("json lastGrade %+v body %s", payload, raw)
	}
}

func TestApplyHumanLastGradeSearchBestIsTop(t *testing.T) {
	store := NewStore(nil)
	board := contact54Board()
	search, err := bg.RankedSearchMoves(context.Background(), board, bg.GradeReference)
	if err != nil || len(search) == 0 {
		t.Fatalf("search %v n=%d", err, len(search))
	}
	sess, err := store.LoadXGID(bg.EncodeXGID(&board), bg.DiffPly1Full, bg.White, bg.StyleStandard)
	if err != nil {
		t.Fatal(err)
	}
	out, err := store.ApplyHuman(sess.ID, search[0].Move)
	if err != nil {
		t.Fatal(err)
	}
	g := out.LastGrade
	if g == nil {
		t.Fatal("lastGrade missing")
	}
	if g.Engine != bg.GradeReference.String() || g.Rank != 1 || g.SearchRank != 1 {
		t.Fatalf("grade %+v", g)
	}
	if g.StaticRank < 2 {
		t.Fatalf("staticRank %d, want > 1", g.StaticRank)
	}
}

func TestApplyHumanLastGradeRandomStaysStatic(t *testing.T) {
	store := NewStore(nil)
	board := contact54Board()
	static := bg.RankedStaticMoves(board)
	sess, err := store.LoadXGID(bg.EncodeXGID(&board), bg.DiffRandom, bg.White, bg.StyleStandard)
	if err != nil {
		t.Fatal(err)
	}
	out, err := store.ApplyHuman(sess.ID, static[0].Move)
	if err != nil {
		t.Fatal(err)
	}
	g := out.LastGrade
	if g == nil {
		t.Fatal("lastGrade missing")
	}
	if g.Engine != bg.GradeReference.String() {
		t.Fatalf("engine %q", g.Engine)
	}
	if g.StaticRank != 1 {
		t.Fatalf("staticRank %d", g.StaticRank)
	}
	if g.SearchRank < 1 || g.Rank != g.SearchRank {
		t.Fatalf("rank %d searchRank %d", g.Rank, g.SearchRank)
	}
}
