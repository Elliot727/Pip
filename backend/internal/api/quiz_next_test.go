package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/gamelog"
	"github.com/Elliot727/pip-backend/internal/quizindex"
)

func TestQuizNext(t *testing.T) {
	opening := quizOpeningBoard()
	if n := len(opening.LegalMoves()); n <= 1 {
		t.Fatalf("opening legal moves %d, want more than one", n)
	}
	openingXGID := bg.EncodeXGID(&opening)
	openingPos := &quizNextResponse{XGID: openingXGID, Dice: [2]int{3, 1}}

	botBoard, botEvents := quizBotPosition(t)
	botPos := &quizNextResponse{XGID: bg.EncodeXGID(&botBoard), Dice: [2]int{int(botBoard.Dice[0]), int(botBoard.Dice[1])}}
	seedBot := func(t *testing.T, database *db.DB) {
		t.Helper()
		insertQuizLog(t, database, "bot", botEvents)
	}

	cases := []struct {
		name    string
		path    string
		seed    func(t *testing.T, database *db.DB)
		status  int
		wantErr string
		want    *quizNextResponse
	}{
		{
			name:   "mine returns a blunder position",
			path:   "/api/v1/quiz/next?source=mine",
			seed:   seedQuizBlunder,
			status: http.StatusOK,
			want:   openingPos,
		},
		{
			name:   "bot returns a bot decision",
			path:   "/api/v1/quiz/next?source=bot",
			seed:   seedBot,
			status: http.StatusOK,
			want:   botPos,
		},
		{
			name:   "mixed returns the human position",
			path:   "/api/v1/quiz/next?source=mixed",
			seed:   seedQuizBlunder,
			status: http.StatusOK,
			want:   openingPos,
		},
		{
			name:   "mixed returns the bot position",
			path:   "/api/v1/quiz/next?source=mixed",
			seed:   seedBot,
			status: http.StatusOK,
			want:   botPos,
		},
		{
			name:   "mine ignores a bot decision",
			path:   "/api/v1/quiz/next?source=mine",
			seed:   seedBot,
			status: http.StatusNoContent,
		},
		{
			name:   "bot ignores a human decision",
			path:   "/api/v1/quiz/next?source=bot",
			seed:   seedQuizBlunder,
			status: http.StatusNoContent,
		},
		{
			name:   "tag keeps the matching position",
			path:   "/api/v1/quiz/next?source=mine&tag=MAKE%20A%20POINT",
			seed:   seedQuizTagged,
			status: http.StatusOK,
			want:   openingPos,
		},
		{
			name:   "tag match is case insensitive",
			path:   "/api/v1/quiz/next?source=mixed&tag=make%20a%20point",
			seed:   seedQuizTagged,
			status: http.StatusOK,
			want:   openingPos,
		},
		{
			name:   "tag miss",
			path:   "/api/v1/quiz/next?source=mine&tag=SPLIT",
			seed:   seedQuizTagged,
			status: http.StatusNoContent,
		},
		{
			name:   "tag does not cross sources",
			path:   "/api/v1/quiz/next?source=bot&tag=MAKE%20A%20POINT",
			seed:   seedQuizTagged,
			status: http.StatusNoContent,
		},
		{
			name:   "skips single-legal-play positions",
			path:   "/api/v1/quiz/next?source=mine",
			seed:   seedQuizSingleLegal,
			status: http.StatusNoContent,
		},
		{
			name:   "loaded xgid game is not served",
			path:   "/api/v1/quiz/next?source=mine",
			seed:   seedQuizLoadedXGID,
			status: http.StatusNoContent,
		},
		{
			name:   "empty history",
			path:   "/api/v1/quiz/next?source=mine",
			status: http.StatusNoContent,
		},
		{
			name:   "empty bot history",
			path:   "/api/v1/quiz/next?source=bot",
			status: http.StatusNoContent,
		},
		{
			name:    "missing source",
			path:    "/api/v1/quiz/next",
			status:  http.StatusBadRequest,
			wantErr: "invalid source",
		},
		{
			name:    "unknown source",
			path:    "/api/v1/quiz/next?source=nope",
			status:  http.StatusBadRequest,
			wantErr: "want mine, bot, mixed, or ranked",
		},
		{
			name:   "ranked empty bank",
			path:   "/api/v1/quiz/next?source=ranked",
			status: http.StatusNoContent,
		},
		{
			name:    "unknown ranked tier",
			path:    "/api/v1/quiz/next?source=ranked&tier=expert",
			status:  http.StatusBadRequest,
			wantErr: "want core or advanced",
		},
		{
			name:   "ranked empty holding pack",
			path:   "/api/v1/quiz/next?source=ranked&family=holding",
			status: http.StatusNoContent,
		},
		{
			name:    "unknown family",
			path:    "/api/v1/quiz/next?source=ranked&family=olive",
			status:  http.StatusBadRequest,
			wantErr: "invalid quiz family",
		},
		{
			name:    "unknown ranked family",
			path:    "/api/v1/quiz/next?source=ranked&family=theme",
			status:  http.StatusBadRequest,
			wantErr: "invalid quiz family",
		},
		{
			name:    "family is ranked only",
			path:    "/api/v1/quiz/next?source=mine&family=holding",
			status:  http.StatusBadRequest,
			wantErr: "family is only for ranked",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := newHistoryHandler(t, tc.seed)
			rec := doJSON(t, h, http.MethodGet, tc.path, nil)
			if rec.Code != tc.status {
				t.Fatalf("status %d, want %d, body %s", rec.Code, tc.status, rec.Body.Bytes())
			}
			if tc.wantErr != "" {
				var resp struct {
					Error string `json:"error"`
				}
				if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(resp.Error, tc.wantErr) {
					t.Fatalf("error %q, want substring %q", resp.Error, tc.wantErr)
				}
				return
			}
			if tc.status == http.StatusNoContent {
				if rec.Body.Len() != 0 {
					t.Fatalf("204 body %s", rec.Body.Bytes())
				}
				return
			}
			var raw map[string]json.RawMessage
			if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
				t.Fatalf("body %s: %v", rec.Body.Bytes(), err)
			}
			if len(raw) != 2 || raw["xgid"] == nil || raw["dice"] == nil {
				t.Fatalf("response %s, want only xgid and dice", rec.Body.Bytes())
			}
			var got quizNextResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("body %s: %v", rec.Body.Bytes(), err)
			}
			if tc.want != nil && (got.XGID != tc.want.XGID || got.Dice != tc.want.Dice) {
				t.Fatalf("got %+v, want %+v", got, *tc.want)
			}
		})
	}
}

func TestQuizNextRankedReadsCuratedBank(t *testing.T) {
	h := newHistoryHandler(t, func(t *testing.T, database *db.DB) {
		t.Helper()
		if err := database.AddQuizPosition(quizOpeningXGID(), [2]int{3, 1}); err != nil {
			t.Fatal(err)
		}
	})
	rec := doJSON(t, h, http.MethodGet, "/api/v1/quiz/next?source=ranked", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, want 200, body %s", rec.Code, rec.Body.Bytes())
	}
	var got quizNextResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.ID == 0 || got.XGID != quizOpeningXGID() || got.Dice != [2]int{3, 1} {
		t.Fatalf("got %+v, want curated opening position with its bank id", got)
	}

	miss := doJSON(t, h, http.MethodGet, "/api/v1/quiz/next?source=ranked&family=holding", nil)
	if miss.Code != http.StatusNoContent {
		t.Fatalf("untagged holding %d %s", miss.Code, miss.Body.Bytes())
	}
}

func TestQuizNextRankedTier(t *testing.T) {
	coreXGID := quizOpeningXGID()
	advancedBoard := quizOpeningBoard()
	advancedBoard.CubeValue = 2
	advancedBoard.CubeOwner = bg.CubeBlack
	advancedBoard.SetDice(6, 5)
	advancedXGID := bg.EncodeXGID(&advancedBoard)

	h := newHistoryHandler(t, func(t *testing.T, database *db.DB) {
		t.Helper()
		if err := database.AddCuratedQuizPosition(coreXGID, [2]int{3, 1}, "core"); err != nil {
			t.Fatal(err)
		}
		if err := database.AddCuratedQuizPosition(advancedXGID, [2]int{6, 5}, "advanced"); err != nil {
			t.Fatal(err)
		}
	})

	coreRec := doJSON(t, h, http.MethodGet, "/api/v1/quiz/next?source=ranked&tier=core", nil)
	if coreRec.Code != http.StatusOK {
		t.Fatalf("core status %d %s", coreRec.Code, coreRec.Body.Bytes())
	}
	var core quizNextResponse
	if err := json.Unmarshal(coreRec.Body.Bytes(), &core); err != nil {
		t.Fatal(err)
	}
	if core.XGID != coreXGID || core.Dice != [2]int{3, 1} {
		t.Fatalf("core %+v, want %s 3-1", core, coreXGID)
	}

	caseRec := doJSON(t, h, http.MethodGet, "/api/v1/quiz/next?source=ranked&tier=CORE", nil)
	if caseRec.Code != http.StatusOK {
		t.Fatalf("CORE status %d %s", caseRec.Code, caseRec.Body.Bytes())
	}
	var again quizNextResponse
	if err := json.Unmarshal(caseRec.Body.Bytes(), &again); err != nil {
		t.Fatal(err)
	}
	if again.XGID != coreXGID {
		t.Fatalf("CORE %+v, want case-insensitive core", again)
	}

	advRec := doJSON(t, h, http.MethodGet, "/api/v1/quiz/next?source=ranked&tier=advanced", nil)
	if advRec.Code != http.StatusOK {
		t.Fatalf("advanced status %d %s", advRec.Code, advRec.Body.Bytes())
	}
	var advanced quizNextResponse
	if err := json.Unmarshal(advRec.Body.Bytes(), &advanced); err != nil {
		t.Fatal(err)
	}
	if advanced.XGID != advancedXGID || advanced.Dice != [2]int{6, 5} {
		t.Fatalf("advanced %+v, want %s 6-5", advanced, advancedXGID)
	}

	empty := newHistoryHandler(t, func(t *testing.T, database *db.DB) {
		t.Helper()
		if err := database.AddCuratedQuizPosition(coreXGID, [2]int{3, 1}, "core"); err != nil {
			t.Fatal(err)
		}
	})
	none := doJSON(t, empty, http.MethodGet, "/api/v1/quiz/next?source=ranked&tier=advanced", nil)
	if none.Code != http.StatusNoContent {
		t.Fatalf("missing advanced %d %s", none.Code, none.Body.Bytes())
	}
}

func TestQuizNextRankedFamily(t *testing.T) {
	opening := quizOpeningXGID()
	holdingBoard := quizOpeningBoard()
	holdingBoard.SetDice(6, 5)
	holding := bg.EncodeXGID(&holdingBoard)
	h := newHistoryHandler(t, func(t *testing.T, database *db.DB) {
		t.Helper()
		if err := database.AddQuizPosition(opening, [2]int{3, 1}); err != nil {
			t.Fatal(err)
		}
		if _, err := database.ImportQuizPosition(holding, [2]int{6, 5}, "advanced", db.QuizFamilyHolding, "gnu"); err != nil {
			t.Fatal(err)
		}
		if _, err := database.ImportQuizPosition(opening, [2]int{3, 1}, "core", db.QuizFamilyOpening, "book"); err != nil {
			t.Fatal(err)
		}
	})

	holdingRec := doJSON(t, h, http.MethodGet, "/api/v1/quiz/next?source=ranked&family=holding", nil)
	if holdingRec.Code != http.StatusOK {
		t.Fatalf("holding %d %s", holdingRec.Code, holdingRec.Body.Bytes())
	}
	var got quizNextResponse
	if err := json.Unmarshal(holdingRec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.XGID != holding || got.Dice != [2]int{6, 5} {
		t.Fatalf("holding %+v, want %s 6-5", got, holding)
	}

	openingRec := doJSON(t, h, http.MethodGet, "/api/v1/quiz/next?source=ranked&family=OPENING&tier=core", nil)
	if openingRec.Code != http.StatusOK {
		t.Fatalf("opening %d %s", openingRec.Code, openingRec.Body.Bytes())
	}
	if err := json.Unmarshal(openingRec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.XGID != opening || got.Dice != [2]int{3, 1} {
		t.Fatalf("opening %+v, want %s 3-1", got, opening)
	}

	primeRec := doJSON(t, h, http.MethodGet, "/api/v1/quiz/next?source=ranked&family=prime", nil)
	if primeRec.Code != http.StatusNoContent || primeRec.Body.Len() != 0 {
		t.Fatalf("empty pack %d %s", primeRec.Code, primeRec.Body.Bytes())
	}
}

func TestMoveTags(t *testing.T) {
	board := func(points map[int]int8, turn bg.Color) bg.Board {
		var b bg.Board
		for p, n := range points {
			b.Points[p] = n
		}
		b.Turn = turn
		return b
	}
	cases := []struct {
		name  string
		board bg.Board
		plays []bg.Play
		dice  [2]int
		want  string
	}{
		{
			name:  "hit",
			board: board(map[int]int8{8: 1, 5: -1}, bg.White),
			plays: []bg.Play{{From: 8, To: 5}},
			dice:  [2]int{3, 1},
			want:  "HIT",
		},
		{
			name:  "make a point",
			board: board(map[int]int8{8: 1, 6: 1, 1: -1}, bg.White),
			plays: []bg.Play{{From: 8, To: 6}},
			dice:  [2]int{2, 1},
			want:  "MAKE A POINT",
		},
		{
			name: "enter from bar",
			board: func() bg.Board {
				b := board(nil, bg.White)
				b.BarWhite = 1
				return b
			}(),
			plays: []bg.Play{{From: 0, To: 20}},
			dice:  [2]int{5, 2},
			want:  "ENTER FROM BAR",
		},
		{
			name: "bear off",
			board: func() bg.Board {
				b := board(map[int]int8{4: 1, 1: -2}, bg.White)
				b.OffWhite = 14
				return b
			}(),
			plays: []bg.Play{{From: 4, To: 0}},
			dice:  [2]int{4, 2},
			want:  "BEAR OFF",
		},
		{
			name:  "black hit",
			board: board(map[int]int8{8: -1, 13: 1}, bg.Black),
			plays: []bg.Play{{From: 8, To: 13}},
			dice:  [2]int{5, 2},
			want:  "HIT",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := quizindex.MoveTags(tc.board, tc.dice, tc.plays)
			for _, tag := range got {
				if tag == tc.want {
					return
				}
			}
			t.Fatalf("tags %v, want %s", got, tc.want)
		})
	}
}

func quizOpeningBoard() bg.Board {
	b := bg.NewStartingBoard()
	b.Turn = bg.White
	b.SetDice(3, 1)
	return b
}

// quizBotPosition is Black's first decision after White's opening 3-1.
// White's play is not a decision, so source=mine does not serve this game.
func quizBotPosition(t *testing.T) (bg.Board, []gamelog.Event) {
	t.Helper()
	opening := quizOpeningBoard()
	white := []bg.Play{{From: 8, To: 5}, {From: 6, To: 5}}
	next, err := positionAfterPlays(opening, white)
	if err != nil {
		t.Fatal(err)
	}
	var found bg.Board
	var black []bg.Play
	for d1 := int8(1); d1 <= 6 && black == nil; d1++ {
		for d2 := int8(1); d2 <= 6; d2++ {
			try := next
			try.Turn = bg.Black
			try.SetDice(d1, d2)
			moves := try.LegalMoves()
			if len(moves) > 1 && len(moves[0].Plays) > 0 {
				found = try
				black = moves[0].Plays
				break
			}
		}
	}
	if black == nil {
		t.Fatal("no black choice after the opening 3-1")
	}
	logged := make([]gamelog.Play, len(black))
	for i, p := range black {
		logged[i] = gamelog.Play{From: uint8(p.From), To: uint8(p.To)}
	}
	events := []gamelog.Event{
		{Kind: gamelog.KindTurn, Side: gamelog.SideWhite, D1: 3, D2: 1, Plays: []gamelog.Play{{From: 8, To: 5}, {From: 6, To: 5}}},
		{Kind: gamelog.KindTurn, Side: gamelog.SideBlack, D1: uint8(found.Dice[0]), D2: uint8(found.Dice[1]), Decision: true, LossMilli: 80, Plays: logged},
	}
	return found, events
}

// seedQuizTagged plays a split. The stored best play makes the 5-point, so
// the tag filter follows that play and not the move that was logged.
func seedQuizTagged(t *testing.T, database *db.DB) {
	t.Helper()
	opening := quizOpeningBoard()
	played := []bg.Play{{From: 24, To: 21}, {From: 24, To: 23}}
	if _, err := positionAfterPlays(opening, played); err != nil {
		t.Fatal(err)
	}
	insertQuizLog(t, database, "tagged", []gamelog.Event{{
		Kind:      gamelog.KindTurn,
		Side:      gamelog.SideWhite,
		D1:        3,
		D2:        1,
		Decision:  true,
		LossMilli: 40,
		Plays:     []gamelog.Play{{From: 24, To: 21}, {From: 24, To: 23}},
		Candidates: []gamelog.Candidate{{
			Plays: []gamelog.Play{{From: 8, To: 5}, {From: 6, To: 5}},
		}},
	}})
}

// seedQuizBlunder is the opening 3-1, a choice, stored at the blunder-bank cutoff.
func seedQuizBlunder(t *testing.T, database *db.DB) {
	t.Helper()
	events := []gamelog.Event{{
		Kind:      gamelog.KindTurn,
		Side:      gamelog.SideWhite,
		D1:        3,
		D2:        1,
		Decision:  true,
		LossMilli: 20,
		Plays:     []gamelog.Play{{From: 8, To: 5}, {From: 6, To: 5}},
	}}
	insertQuizLog(t, database, "blunder", events)
}

// seedQuizSingleLegal reaches a position whose only legal play is 13/11 and
// records that decision above the bank cutoff. It must not be served.
func seedQuizSingleLegal(t *testing.T, database *db.DB) {
	t.Helper()
	setup := []gamelog.Event{
		{Kind: gamelog.KindTurn, Side: gamelog.SideWhite, D1: 6, D2: 5, Plays: whiteSculpt()},
		{Kind: gamelog.KindTurn, Side: gamelog.SideBlack, D1: 6, D2: 5, Plays: blackSculpt()},
	}
	b := bg.NewStartingBoard()
	for _, e := range setup {
		b.Turn = gamelog.ColorFromSide(e.Side)
		b.ApplyMoveForced(bg.Move{Plays: playsFromLog(e)})
	}
	b.Turn = bg.White
	b.SetDice(6, 2)
	moves := b.LegalMoves()
	if len(moves) != 1 || len(moves[0].Plays) != 1 || moves[0].Plays[0] != (bg.Play{From: 13, To: 11}) {
		t.Fatalf("fixture legal moves %+v, want only 13/11", moves)
	}
	events := append(setup, gamelog.Event{
		Kind:      gamelog.KindTurn,
		Side:      gamelog.SideWhite,
		D1:        6,
		D2:        2,
		Decision:  true,
		LossMilli: 100,
		Plays:     []gamelog.Play{{From: 13, To: 11}},
	})
	insertQuizLog(t, database, "single", events)
}

func whiteSculpt() []gamelog.Play {
	return append(append(append(
		repeatOff(24, 2),
		repeatOff(8, 3)...),
		repeatOff(6, 5)...),
		repeatOff(13, 4)...)
}

func blackSculpt() []gamelog.Play {
	plays := append(append(append(
		repeatOff(1, 2),
		repeatOff(12, 5)...),
		repeatOff(17, 3)...),
		repeatOff(19, 1)...)
	plays = append(plays,
		gamelog.Play{From: 19, To: 7},
		gamelog.Play{From: 19, To: 7},
		gamelog.Play{From: 19, To: 5},
		gamelog.Play{From: 19, To: 5},
	)
	return plays
}

func repeatOff(from uint8, n int) []gamelog.Play {
	plays := make([]gamelog.Play, n)
	for i := range plays {
		plays[i] = gamelog.Play{From: from, To: 0}
	}
	return plays
}

// seedQuizLoadedXGID is a bar-entry decision that is legal only on a loaded
// position. Replaying it from the opening must drop the game.
func seedQuizLoadedXGID(t *testing.T, database *db.DB) {
	t.Helper()
	loaded := bg.Board{Turn: bg.White, BarWhite: 1, OffWhite: 14, OffBlack: 15}
	loaded.SetDice(3, 1)
	moves := loaded.LegalMoves()
	if len(moves) <= 1 || len(moves[0].Plays) == 0 {
		t.Fatalf("loaded legal moves %+v, want a choice", moves)
	}
	plays := moves[0].Plays
	opening := bg.NewStartingBoard()
	opening.Turn = bg.White
	opening.SetDice(3, 1)
	if _, err := positionAfterPlays(opening, plays); err == nil {
		t.Fatal("loaded plays are legal from the opening")
	}
	logged := make([]gamelog.Play, len(plays))
	for i, p := range plays {
		logged[i] = gamelog.Play{From: uint8(p.From), To: uint8(p.To)}
	}
	insertQuizLog(t, database, "xgid", []gamelog.Event{{
		Kind:      gamelog.KindTurn,
		Side:      gamelog.SideWhite,
		D1:        3,
		D2:        1,
		Decision:  true,
		LossMilli: 80,
		Plays:     logged,
	}})
}

func insertQuizLog(t *testing.T, database *db.DB, id string, events []gamelog.Event) {
	t.Helper()
	h := gamelog.Header{
		Version:  gamelog.VersionV4,
		Analysis: 1,
		First:    gamelog.SideWhite,
		BotLevel: uint8(bg.DiffBasic0),
		OpenW:    3,
		OpenB:    1,
	}
	if err := database.UpsertGame(id, utc(2026, 1, 1, 0, 0, 0), bg.DiffBasic0.Label(), h, events, "finished", gamelog.SideWhite, 0, "", ""); err != nil {
		t.Fatal(err)
	}
}
