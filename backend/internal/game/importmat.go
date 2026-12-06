package game

import (
	"fmt"
	"strings"
	"time"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/mat"
)

// MatImportBotName is the history opponent when the .mat file has no player-2 name.
const MatImportBotName = "MAT import"

// ImportSource is stored on history rows that came from a match file.
const ImportSource = "import"

// ImportMAT replays Jellyfish/GNU .mat games into unrated history.
// Cube actions are parsed and skipped (checker search is cubeless); a drop
// ends the game. Illegal checker plays fail with the game and move number.
func (s *Store) ImportMAT(text string) ([]db.GameSummary, error) {
	if s == nil || s.db == nil {
		return nil, fmt.Errorf("history unavailable")
	}
	file, err := mat.Parse(text)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	out := make([]db.GameSummary, 0, len(file.Games))
	for i, g := range file.Games {
		sess, err := replayMAT(g)
		if err != nil {
			return nil, err
		}
		sess.Created = now.Add(time.Duration(i) * time.Second)
		if err := s.persist(sess, "finished"); err != nil {
			return nil, err
		}
		detail, err := s.GetHistory(sess.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, detail.GameSummary)
	}
	return out, nil
}

func replayMAT(g mat.Game) (*Session, error) {
	now := time.Now()
	bot := strings.TrimSpace(g.BlackName)
	if bot == "" {
		bot = MatImportBotName
	}
	sess := &Session{
		ID:      newID(),
		Created: now,
		used:    now,
		BotName: bot,
		Source:  ImportSource,
	}
	board := bg.NewStartingBoard()
	first, openW, openB := matOpening(g)
	sess.initLog(openW, openB, first)
	sess.LogHeader.BotLevel = 0
	plays := 0
	ended := false

	for _, ply := range g.Plies {
		if ended {
			break
		}
		switch ply.Kind {
		case mat.ActDouble, mat.ActTake:
			continue
		case mat.ActDrop:
			sess.Winner = ply.Side.Opp().String()
			ended = true
		case mat.ActWin:
			sess.Winner = ply.Side.String()
			ended = true
		case mat.ActPlay, mat.ActPass:
			board.Turn = ply.Side
			board.SetDice(ply.D1, ply.D2)
			move, err := board.MatchMove(ply.Hops)
			if err != nil {
				return nil, fmt.Errorf("game %d move %d: illegal play %s", g.Number, ply.Number, ply.Raw)
			}
			sess.Board = board
			sess.TurnDice = board.Dice
			n, err := sess.importCheckerTurn(ply.Side, move)
			if err != nil {
				return nil, fmt.Errorf("game %d move %d: %w", g.Number, ply.Number, err)
			}
			plays += n
			board = sess.Board
			if w := board.Winner(); w != bg.None {
				sess.Winner = w.String()
				ended = true
			}
		}
	}

	if plays == 0 {
		return nil, fmt.Errorf("game %d: no checker plays", g.Number)
	}
	sess.Board = board
	sess.appendEnd()
	return sess, nil
}

func matOpening(g mat.Game) (first bg.Color, openW, openB int8) {
	first = bg.White
	for _, ply := range g.Plies {
		if ply.Kind != mat.ActPlay && ply.Kind != mat.ActPass {
			continue
		}
		if first == bg.White && openW == 0 && openB == 0 {
			first = ply.Side
		}
		if ply.Side == bg.White && openW == 0 {
			openW = ply.D1
		}
		if ply.Side == bg.Black && openB == 0 {
			openB = ply.D1
		}
	}
	return first, openW, openB
}

func (sess *Session) importCheckerTurn(side bg.Color, move bg.Move) (int, error) {
	before := sess.Board
	if len(move.Plays) == 0 {
		sess.appendPass(side, before.Dice[0], before.Dice[1])
		sess.Board.Remaining = nil
		return 1, nil
	}
	beforeEq := bg.Cubeless(&before)
	decision := len(before.LegalMoves()) > 1
	var analysis *bg.MoveAnalysis
	if side == bg.White {
		got, err := bg.AnalyzeMove(before, move, 5)
		if err != nil {
			return 0, err
		}
		analysis = &got
	}
	if err := sess.Board.ApplyMove(move); err != nil {
		return 0, err
	}
	sess.appendTurn(side, before.Dice[0], before.Dice[1], move.Plays, beforeEq, decision, analysis)
	return 1, nil
}
