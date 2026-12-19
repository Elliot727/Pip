package game

import (
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
)

// ImportBotName is the history opponent for unrated XGID dumps.
const ImportBotName = "XG import"

var (
	xgidPrefixed = regexp.MustCompile(`(?i)XGID=([A-Za-z-]{26}(?::[-0-9]+){4,9})`)
	xgidBareLine = regexp.MustCompile(`(?m)^[ \t]*([A-Za-z-]{26}:-?\d+:-?\d+:-?\d+:\d{2}(?::\d+){0,5})[ \t]*$`)
)

// ImportXG replays a text/XGID dump into history. It is unrated.
// Binary .xg is rejected: v1 is an XGID sequence, not a proprietary match file.
func (s *Store) ImportXG(text string) (*db.GameDetail, error) {
	return s.ImportXGForAccount("", text)
}

func (s *Store) ImportXGForAccount(accountID, text string) (*db.GameDetail, error) {
	if s == nil || s.db == nil {
		return nil, fmt.Errorf("history unavailable")
	}
	ids, err := ExtractXGIDs(text)
	if err != nil {
		return nil, err
	}
	if len(ids) < 2 {
		return nil, fmt.Errorf("need at least two XGID positions (before and after a play)")
	}
	boards := make([]bg.Board, len(ids))
	for i, id := range ids {
		b, err := bg.ParseXGID(id)
		if err != nil {
			return nil, fmt.Errorf("XGID %d: %w", i+1, err)
		}
		boards[i] = b
	}

	first := boards[0]
	now := time.Now()
	sess := &Session{
		ID:        newID(),
		AccountID: accountID,
		Created:   now,
		used:      now,
		BotName:   ImportBotName,
	}
	sess.Board = first
	openW, openB := first.Dice[0], first.Dice[1]
	if first.Turn == bg.Black {
		openW, openB = openB, openW
	}
	sess.initLog(openW, openB, first.Turn)
	sess.LogHeader.BotLevel = 0

	plays := 0
	for i := 0; i < len(boards)-1; i++ {
		before, after := boards[i], boards[i+1]
		n, err := sess.importTransition(before, after, i+1)
		if err != nil {
			return nil, err
		}
		plays += n
	}
	if plays == 0 {
		return nil, fmt.Errorf("no checker plays found in XGID sequence")
	}

	last := boards[len(boards)-1]
	sess.Board = last
	if w := last.Winner(); w != bg.None {
		sess.Winner = w.String()
	}
	sess.appendEnd()
	if err := s.persist(sess, "finished"); err != nil {
		return nil, err
	}
	if accountID != "" {
		return s.GetHistoryForAccount(accountID, sess.ID)
	}
	return s.GetHistory(sess.ID)
}

// ExtractXGIDs pulls XGID tokens from an XG text dump or a pasted list.
// A NUL byte means a binary .xg file, which this v1 path does not parse.
func ExtractXGIDs(text string) ([]string, error) {
	if strings.IndexByte(text, 0) >= 0 || !utf8.ValidString(text) {
		return nil, fmt.Errorf("binary .xg is not supported; export an XGID list or XG text dump")
	}
	seen := xgidPrefixed.FindAllStringSubmatch(text, -1)
	out := make([]string, 0, len(seen))
	for _, m := range seen {
		id := "XGID=" + m[1]
		if len(out) > 0 && out[len(out)-1] == id {
			continue
		}
		out = append(out, id)
	}
	if len(out) > 0 {
		return out, nil
	}
	for _, m := range xgidBareLine.FindAllStringSubmatch(text, -1) {
		id := "XGID=" + m[1]
		if len(out) > 0 && out[len(out)-1] == id {
			continue
		}
		out = append(out, id)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no XGID positions found")
	}
	return out, nil
}

func (sess *Session) importTransition(before, after bg.Board, fromIndex int) (int, error) {
	if checkersEqual(&before, &after) {
		return 0, nil
	}
	if before.Dice[0] < 1 || before.Dice[1] < 1 {
		return 0, fmt.Errorf("XGID %d: position has no dice to play", fromIndex)
	}
	move, ok := moveToPosition(before, after)
	if !ok {
		return 0, fmt.Errorf("XGID %d: not a legal play from XGID %d", fromIndex+1, fromIndex)
	}
	sess.Board = before
	sess.TurnDice = before.Dice
	if len(move.Plays) == 0 {
		sess.appendPass(before.Turn, before.Dice[0], before.Dice[1])
		return 1, nil
	}
	beforeEq := bg.Cubeless(&before)
	decision := len(before.LegalMoves()) > 1
	var analysis *bg.MoveAnalysis
	if before.Turn == bg.White {
		got, err := bg.AnalyzeMove(before, move, 5)
		if err != nil {
			return 0, fmt.Errorf("XGID %d: %w", fromIndex, err)
		}
		analysis = &got
	}
	sess.appendTurn(before.Turn, before.Dice[0], before.Dice[1], move.Plays, beforeEq, decision, analysis)
	return 1, nil
}

func moveToPosition(before, after bg.Board) (bg.Move, bool) {
	legal := before.LegalMoves()
	for _, m := range legal {
		probe := before.Clone()
		if len(m.Plays) > 0 {
			probe.ApplyMoveForced(m)
		} else {
			probe.Remaining = nil
		}
		if checkersEqual(&probe, &after) {
			return m, true
		}
	}
	return bg.Move{}, false
}

func checkersEqual(a, b *bg.Board) bool {
	return a.Points == b.Points &&
		a.BarWhite == b.BarWhite &&
		a.BarBlack == b.BarBlack &&
		a.OffWhite == b.OffWhite &&
		a.OffBlack == b.OffBlack
}
