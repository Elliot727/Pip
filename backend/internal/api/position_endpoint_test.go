package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/game"
)

// XGIDs from TestXGIDRealRoundTrip, including the no-roll "00" dice.
var rulesAuditXGIDS = []string{
	"XGID=-b----E-C---eE---c-e----B-:0:0:1:31:0:0:0:0:10",
	"XGID=-b----E-C---eE---c-e----B-:0:0:1:00:0:0:0:0:10",
	"XGID=-b----E-C---eE---c-e----B-:0:0:-1:00:0:0:0:0:10",
	"XGID=-b----E-C---eE---c-e----AA:0:0:1:51:0:0:0:0:10",
	"XGID=-E----------------------e-:0:0:-1:66:0:0:0:0:10",
	"XGID=aBaB--C-A---dE--ac-e----B-:0:0:1:42:0:0:0:0:10",
	// Cube exponent is log2 of the value. Owner 1 is the bottom player (White).
	"XGID=-b----E-C---eE---c-e----B-:2:1:1:31:0:0:0:0:10",
	// Owner -1 is the top player (Black). Exponent 6 is a 64-cube, dice not rolled.
	"XGID=-b----E-C---eE---c-e----B-:6:-1:1:00:0:0:0:0:10",
	// 7-point match: Crawford at 6–2, cube on White, Black to play, no roll.
	"XGID=-b----E-C---eE---c-e----B-:1:1:-1:00:6:2:1:7:10",
	// 7-point post-Crawford at 6–3 with a 5-2 to play.
	"XGID=-b----E-C---eE---c-e----B-:0:0:1:52:6:3:0:7:10",
}

func TestPositionParseEncodeRoundTrip(t *testing.T) {
	store := game.NewStore(nil)
	h := New(store).Handler()
	before := store.SessionCount()

	for _, id := range rulesAuditXGIDS {
		t.Run(id, func(t *testing.T) {
			board, err := bg.ParseXGID(id)
			if err != nil {
				t.Fatal(err)
			}

			parseRec := postJSON(t, h, "/api/v1/position/parse", map[string]string{"xgid": id})
			if parseRec.Code != http.StatusOK {
				t.Fatalf("parse status %d body %s", parseRec.Code, parseRec.Body.Bytes())
			}
			var parsed struct {
				Position positionReq `json:"position"`
				PipWhite int         `json:"pipWhite"`
				PipBlack int         `json:"pipBlack"`
			}
			if err := json.Unmarshal(parseRec.Body.Bytes(), &parsed); err != nil {
				t.Fatal(err)
			}
			if parsed.PipWhite != board.PipCount(bg.White) || parsed.PipBlack != board.PipCount(bg.Black) {
				t.Fatalf("pips %d/%d, board %d/%d", parsed.PipWhite, parsed.PipBlack, board.PipCount(bg.White), board.PipCount(bg.Black))
			}
			if len(parsed.Position.Points) != 25 || parsed.Position.Points[0] != 0 {
				t.Fatalf("points %+v", parsed.Position.Points)
			}
			if parsed.Position.MatchLength != board.MatchLength || parsed.Position.ScoreWhite != board.ScoreWhite ||
				parsed.Position.ScoreBlack != board.ScoreBlack || parsed.Position.Crawford != board.Crawford {
				t.Fatalf("match %+v, board len %d score %d-%d crawford %v",
					parsed.Position, board.MatchLength, board.ScoreWhite, board.ScoreBlack, board.Crawford)
			}

			encodeRec := postJSON(t, h, "/api/v1/position/encode", parsed.Position)
			if encodeRec.Code != http.StatusOK {
				t.Fatalf("encode status %d body %s", encodeRec.Code, encodeRec.Body.Bytes())
			}
			var encoded struct {
				XGID string `json:"xgid"`
			}
			if err := json.Unmarshal(encodeRec.Body.Bytes(), &encoded); err != nil {
				t.Fatal(err)
			}
			if encoded.XGID != id {
				t.Fatalf("round-trip\n got %s\nwant %s", encoded.XGID, id)
			}
		})
	}

	if store.SessionCount() != before {
		t.Fatalf("sessions %d, want %d", store.SessionCount(), before)
	}
}

func TestPositionParseEncodeErrors(t *testing.T) {
	store := game.NewStore(nil)
	h := New(store).Handler()
	before := store.SessionCount()

	tests := []struct {
		name    string
		path    string
		body    string
		wantErr string
	}{
		{
			name:    "parse bad xgid",
			path:    "/api/v1/position/parse",
			body:    `{"xgid":"not an xgid"}`,
			wantErr: "invalid XGID: need position and fields",
		},
		{
			name:    "parse empty xgid",
			path:    "/api/v1/position/parse",
			body:    `{"xgid":""}`,
			wantErr: "invalid XGID: need position and fields",
		},
		{
			name:    "parse invalid json",
			path:    "/api/v1/position/parse",
			body:    `{`,
			wantErr: "invalid json",
		},
		{
			name:    "encode invalid json",
			path:    "/api/v1/position/encode",
			body:    `{`,
			wantErr: "invalid json",
		},
		{
			name:    "encode points longer than 25",
			path:    "/api/v1/position/encode",
			body:    `{"points":[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],"barWhite":0,"barBlack":0,"offWhite":0,"offBlack":0,"turn":"white","dice":[1,2]}`,
			wantErr: "points must have length 25",
		},
		{
			name:    "encode non-zero points[0]",
			path:    "/api/v1/position/encode",
			body:    `{"points":[1,0,0,0,0,0,5,0,3,0,0,0,0,5,0,0,0,0,0,0,0,0,0,0,2],"barWhite":0,"barBlack":0,"offWhite":0,"offBlack":0,"turn":"white","dice":[3,1]}`,
			wantErr: "points[0] must be zero",
		},
		{
			name:    "encode dice of 0",
			path:    "/api/v1/position/encode",
			body:    `{"points":[0,-2,0,0,0,0,5,0,3,0,0,0,-5,5,0,0,0,-3,0,-5,0,0,0,0,2],"barWhite":0,"barBlack":0,"offWhite":0,"offBlack":0,"turn":"white","dice":[0,1]}`,
			wantErr: "dice must be 1–6",
		},
		{
			name:    "encode negative matchLength",
			path:    "/api/v1/position/encode",
			body:    `{"points":[0,-2,0,0,0,0,5,0,3,0,0,0,-5,5,0,0,0,-3,0,-5,0,0,0,0,2],"barWhite":0,"barBlack":0,"offWhite":0,"offBlack":0,"turn":"white","dice":[3,1],"matchLength":-1}`,
			wantErr: "matchLength must be 0 or 1–25",
		},
		{
			name:    "encode matchLength above MET",
			path:    "/api/v1/position/encode",
			body:    `{"points":[0,-2,0,0,0,0,5,0,3,0,0,0,-5,5,0,0,0,-3,0,-5,0,0,0,0,2],"barWhite":0,"barBlack":0,"offWhite":0,"offBlack":0,"turn":"white","dice":[3,1],"matchLength":26}`,
			wantErr: "matchLength must be 0 or 1–25",
		},
		{
			name:    "encode crawford when neither side is 1-away",
			path:    "/api/v1/position/encode",
			body:    `{"points":[0,-2,0,0,0,0,5,0,3,0,0,0,-5,5,0,0,0,-3,0,-5,0,0,0,0,2],"barWhite":0,"barBlack":0,"offWhite":0,"offBlack":0,"turn":"white","dice":[3,1],"matchLength":7,"scoreWhite":4,"scoreBlack":2,"crawford":true}`,
			wantErr: "crawford flag set but neither player is 1-away",
		},
		{
			name:    "encode money rules above 3",
			path:    "/api/v1/position/encode",
			body:    `{"points":[0,-2,0,0,0,0,5,0,3,0,0,0,-5,5,0,0,0,-3,0,-5,0,0,0,0,2],"barWhite":0,"barBlack":0,"offWhite":0,"offBlack":0,"turn":"white","dice":[3,1],"rules":4}`,
			wantErr: "rules must be 0–3",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, tt.path, bytes.NewBufferString(tt.body))
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status %d, want 400, body %s", rec.Code, rec.Body.Bytes())
			}
			var got struct {
				Error string `json:"error"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("body %s: %v", rec.Body.Bytes(), err)
			}
			if got.Error != tt.wantErr {
				t.Fatalf("error %q, want %q", got.Error, tt.wantErr)
			}
		})
	}

	if store.SessionCount() != before {
		t.Fatalf("sessions %d, want %d", store.SessionCount(), before)
	}
}

func TestEncodeNoRollAndPartialDice(t *testing.T) {
	h := New(nil).Handler()
	noRoll := startingMovesBody()
	noRoll["dice"] = []int{0, 0}
	partial03 := startingMovesBody()
	partial03["dice"] = []int{0, 3}
	partial30 := startingMovesBody()
	partial30["dice"] = []int{3, 0}

	tests := []struct {
		name     string
		path     string
		body     map[string]any
		status   int
		wantErr  string
		wantXGID string
	}{
		{
			name:     "encode accepts no roll",
			path:     "/api/v1/position/encode",
			body:     noRoll,
			status:   http.StatusOK,
			wantXGID: "XGID=-b----E-C---eE---c-e----B-:0:0:1:00:0:0:1:0:10",
		},
		{
			name:    "encode rejects 0,3",
			path:    "/api/v1/position/encode",
			body:    partial03,
			status:  http.StatusBadRequest,
			wantErr: "dice must be 1–6",
		},
		{
			name:    "encode rejects 3,0",
			path:    "/api/v1/position/encode",
			body:    partial30,
			status:  http.StatusBadRequest,
			wantErr: "dice must be 1–6",
		},
		{
			name:    "moves rejects no roll",
			path:    "/api/v1/moves",
			body:    noRoll,
			status:  http.StatusBadRequest,
			wantErr: "dice must be 1–6",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := postJSON(t, h, tt.path, tt.body)
			if rec.Code != tt.status {
				t.Fatalf("status %d, want %d, body %s", rec.Code, tt.status, rec.Body.Bytes())
			}
			if tt.wantErr != "" {
				var got struct {
					Error string `json:"error"`
				}
				if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
					t.Fatal(err)
				}
				if got.Error != tt.wantErr {
					t.Fatalf("error %q, want %q", got.Error, tt.wantErr)
				}
				return
			}
			var got struct {
				XGID string `json:"xgid"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if got.XGID != tt.wantXGID {
				t.Fatalf("xgid %s, want %s", got.XGID, tt.wantXGID)
			}
		})
	}
}

func TestPositionMatchJSONRoundTrip(t *testing.T) {
	h := New(nil).Handler()
	const seven = "XGID=-b----E-C---eE---c-e----B-:1:1:-1:00:6:2:1:7:10"

	parseRec := postJSON(t, h, "/api/v1/position/parse", map[string]string{"xgid": seven})
	if parseRec.Code != http.StatusOK {
		t.Fatalf("parse %d %s", parseRec.Code, parseRec.Body.Bytes())
	}
	var parsed struct {
		Position positionReq `json:"position"`
	}
	if err := json.Unmarshal(parseRec.Body.Bytes(), &parsed); err != nil {
		t.Fatal(err)
	}
	if parsed.Position.MatchLength != 7 || parsed.Position.ScoreWhite != 6 ||
		parsed.Position.ScoreBlack != 2 || !parsed.Position.Crawford {
		t.Fatalf("parsed match %+v", parsed.Position)
	}

	encodeRec := postJSON(t, h, "/api/v1/position/encode", parsed.Position)
	if encodeRec.Code != http.StatusOK {
		t.Fatalf("encode %d %s", encodeRec.Code, encodeRec.Body.Bytes())
	}
	var encoded struct {
		XGID string `json:"xgid"`
	}
	if err := json.Unmarshal(encodeRec.Body.Bytes(), &encoded); err != nil {
		t.Fatal(err)
	}
	if encoded.XGID != seven {
		t.Fatalf("round-trip\n got %s\nwant %s", encoded.XGID, seven)
	}

	body := startingMovesBody()
	body["dice"] = []int{0, 0}
	body["matchLength"] = 7
	body["scoreWhite"] = 6
	body["scoreBlack"] = 2
	body["crawford"] = true
	body["cubeValue"] = 2
	body["cubeOwner"] = "white"
	body["turn"] = "black"
	fromJSON := postJSON(t, h, "/api/v1/position/encode", body)
	if fromJSON.Code != http.StatusOK {
		t.Fatalf("json encode %d %s", fromJSON.Code, fromJSON.Body.Bytes())
	}
	if err := json.Unmarshal(fromJSON.Body.Bytes(), &encoded); err != nil {
		t.Fatal(err)
	}
	if encoded.XGID != seven {
		t.Fatalf("json encode\n got %s\nwant %s", encoded.XGID, seven)
	}

	movesBody := startingMovesBody()
	movesBody["matchLength"] = 7
	movesBody["scoreWhite"] = 1
	movesBody["scoreBlack"] = 2
	movesRec := postJSON(t, h, "/api/v1/moves", movesBody)
	if movesRec.Code != http.StatusOK {
		t.Fatalf("moves %d %s", movesRec.Code, movesRec.Body.Bytes())
	}
}

func postJSON(t *testing.T, h http.Handler, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(raw))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}
