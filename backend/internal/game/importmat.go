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
// Cube actions are replayed and graded with the live v6 cube grader.
// A drop ends the game at the current stake. Beavers are rejected.
// Illegal checker plays or cube actions fail with the game and move number.
func (s *Store) ImportMAT(text string) ([]db.GameSummary, error) {
	return s.ImportMATForAccount("", text)
}

func (s *Store) ImportMATForAccount(accountID, text string) ([]db.GameSummary, error) {
	if s == nil || s.db == nil {
		return nil, fmt.Errorf("history unavailable")
	}
	file, err := mat.Parse(text)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	out := make([]db.GameSummary, 0, len(file.Games))
	crawfordPlayed := false
	for i, g := range file.Games {
		sess, err := replayMAT(g, file.MatchLength, crawfordPlayed)
		if err != nil {
			return nil, err
		}
		sess.AccountID = accountID
		if sess.Crawford {
			crawfordPlayed = true
		}
		sess.Created = now.Add(time.Duration(i) * time.Second)
		if err := s.persist(sess, "finished"); err != nil {
			return nil, err
		}
		var detail *db.GameDetail
		if accountID != "" {
			detail, err = s.GetHistoryForAccount(accountID, sess.ID)
		} else {
			detail, err = s.GetHistory(sess.ID)
		}
		if err != nil {
			return nil, err
		}
		out = append(out, detail.GameSummary)
	}
	return out, nil
}

func replayMAT(g mat.Game, matchLength int, crawfordPlayed bool) (*Session, error) {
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
	applyMATMatch(sess, g, matchLength, crawfordPlayed)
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
		case mat.ActDouble:
			if err := sess.importCubeOffer(ply); err != nil {
				return nil, fmt.Errorf("game %d move %d: %w", g.Number, ply.Number, err)
			}
		case mat.ActTake:
			if err := sess.importCubeTake(ply); err != nil {
				return nil, fmt.Errorf("game %d move %d: %w", g.Number, ply.Number, err)
			}
		case mat.ActDrop:
			if err := sess.importCubeDrop(ply); err != nil {
				return nil, fmt.Errorf("game %d move %d: %w", g.Number, ply.Number, err)
			}
			ended = true
		case mat.ActWin:
			sess.Winner = ply.Side.String()
			if ply.Points > 0 {
				sess.Points = ply.Points
			}
			ended = true
		case mat.ActPlay, mat.ActPass:
			if sess.PendingDouble != bg.None {
				return nil, fmt.Errorf("game %d move %d: play with a double pending", g.Number, ply.Number)
			}
			sess.Board.Turn = ply.Side
			sess.Board.SetDice(ply.D1, ply.D2)
			move, err := sess.Board.MatchMove(ply.Hops)
			if err != nil {
				return nil, fmt.Errorf("game %d move %d: illegal play %s", g.Number, ply.Number, ply.Raw)
			}
			sess.TurnDice = sess.Board.Dice
			n, err := sess.importCheckerTurn(ply.Side, move)
			if err != nil {
				return nil, fmt.Errorf("game %d move %d: %w", g.Number, ply.Number, err)
			}
			plays += n
			if w := sess.Board.Winner(); w != bg.None {
				sess.Winner = w.String()
				sess.Points = sess.importCheckerPoints(w)
				ended = true
			}
		}
	}

	if plays == 0 {
		return nil, fmt.Errorf("game %d: no checker plays", g.Number)
	}
	sess.appendEnd()
	return sess, nil
}

func applyMATMatch(sess *Session, g mat.Game, matchLength int, crawfordPlayed bool) {
	sess.MatchLength = matchLength
	sess.ScoreWhite = g.WhiteScore
	sess.ScoreBlack = g.BlackScore
	sess.Crawford = bg.CrawfordNow(matchLength, g.WhiteScore, g.BlackScore, crawfordPlayed)
	away := matchLength > 0 &&
		(g.WhiteScore == matchLength-1 || g.BlackScore == matchLength-1) &&
		g.WhiteScore < matchLength && g.BlackScore < matchLength
	sess.PostCrawford = !sess.Crawford && away
	sess.Board = bg.NewStartingBoard()
	sess.Board.MatchLength = matchLength
	sess.Board.ScoreWhite = g.WhiteScore
	sess.Board.ScoreBlack = g.BlackScore
	sess.Board.Crawford = sess.Crawford
}

func (sess *Session) importCheckerPoints(w bg.Color) int {
	if sess.MatchLength > 0 {
		return sess.Board.MatchPoints(w)
	}
	return sess.Board.MoneyPoints(w)
}

func (sess *Session) clearDiceForCube(side bg.Color) {
	sess.Board.Turn = side
	sess.Board.Dice = [2]int8{}
	sess.Board.Remaining = nil
	sess.TurnDice = [2]int8{}
}

func matBeaver(raw string) bool {
	s := strings.ToLower(strings.TrimSpace(raw))
	return s == "beaver" || s == "beavers"
}

func (sess *Session) importCubeOffer(ply mat.Ply) error {
	if sess.Crawford {
		return bg.IllegalCube("no doubling in the Crawford game")
	}
	if sess.PendingDouble != bg.None {
		return bg.IllegalCube("beavers are not allowed")
	}
	sess.clearDiceForCube(ply.Side)
	if err := sess.Board.OfferDouble(ply.Side, sess.PendingDouble); err != nil {
		return err
	}
	if ply.Cube > 0 && sess.Board.CubeStake()*2 != ply.Cube {
		return fmt.Errorf("cube %d, want %d", sess.Board.CubeStake()*2, ply.Cube)
	}
	grade := sess.gradeCubeOffer(true)
	sess.appendDouble(ply.Side)
	sess.attachCubeGrade(grade, ply.Side == bg.White)
	sess.PendingDouble = ply.Side
	return nil
}

func (sess *Session) importCubeTake(ply mat.Ply) error {
	if matBeaver(ply.Raw) {
		return bg.IllegalCube("beavers are not allowed")
	}
	if sess.PendingDouble == bg.None {
		return bg.IllegalCube("no double is pending")
	}
	if ply.Side != sess.PendingDouble.Opp() {
		return bg.IllegalCube("not your turn")
	}
	grade := sess.gradeCubeResponse(true)
	if err := sess.Board.TakeDouble(sess.PendingDouble); err != nil {
		return err
	}
	sess.appendTake(ply.Side)
	sess.attachCubeGrade(grade, ply.Side == bg.White)
	sess.PendingDouble = bg.None
	return nil
}

func (sess *Session) importCubeDrop(ply mat.Ply) error {
	if sess.PendingDouble == bg.None {
		return bg.IllegalCube("no double is pending")
	}
	if ply.Side != sess.PendingDouble.Opp() {
		return bg.IllegalCube("not your turn")
	}
	grade := sess.gradeCubeResponse(false)
	winner, points, err := sess.Board.DropResult(sess.PendingDouble)
	if err != nil {
		return err
	}
	sess.appendDrop(ply.Side, points)
	sess.attachCubeGrade(grade, ply.Side == bg.White)
	sess.PendingDouble = bg.None
	sess.Winner = winner.String()
	sess.Points = points
	return nil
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
