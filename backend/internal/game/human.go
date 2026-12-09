package game

import (
	"context"
	"fmt"
	"time"

	"github.com/Elliot727/pip-backend/internal/bg"
)

func (s *Store) ApplyHuman(id string, m bg.Move) (*Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, err := s.lookup(id)
	if err != nil {
		return nil, err
	}
	if sess.GameOver {
		return nil, fmt.Errorf("game is over")
	}
	if sess.Board.Turn != sess.human() {
		return nil, fmt.Errorf("not your turn")
	}
	if sess.Board.Dice[0] < 1 || sess.Board.Dice[1] < 1 {
		return nil, fmt.Errorf("roll before moving")
	}
	if sess.PendingDouble != bg.None {
		return nil, bg.IllegalCube("a double is pending")
	}
	sess.BotTurns = nil
	sess.pendingWhitePass = nil

	// Pass: empty plays when no legal move
	turnDice := sess.TurnDice
	if len(m.Plays) == 0 {
		if hasRealMoves(&sess.Board) {
			return nil, fmt.Errorf("you have legal moves — play one")
		}
		sess.Board.Remaining = nil
		sess.Message = "You cannot move — pass."
		sess.appendPass(sess.human(), turnDice[0], turnDice[1])
	} else {
		before := bg.Cubeless(&sess.Board)
		decision := len(sess.Board.LegalMoves()) > 1
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		analysis, static, engine, err := bg.GradeLiveMove(ctx, sess.Board, m, sess.Diff, 5)
		cancel()
		if err != nil {
			return nil, err
		}
		if err := sess.Board.ApplyMove(m); err != nil {
			return nil, err
		}
		sess.Message = "You moved."
		sess.appendTurn(sess.human(), turnDice[0], turnDice[1], m.Plays, before, decision, &analysis)
		if decision {
			g := &MoveGrade{
				Label:      bg.GradeLabel(analysis.EquityLoss),
				Loss:       analysis.EquityLoss,
				Rank:       analysis.Rank,
				Win:        analysis.PlayedProbs.Win,
				Gammon:     analysis.PlayedProbs.Gammon,
				Bg:         analysis.PlayedProbs.Bg,
				LoseGammon: analysis.PlayedProbs.LoseGammon,
				LoseBg:     analysis.PlayedProbs.LoseBg,
				BestWin:    analysis.BestProbs.Win,
				BestGammon: analysis.BestProbs.Gammon,
				BestBg:     analysis.BestProbs.Bg,
				Engine:     engine,
				StaticRank: static.Rank,
				StaticLoss: static.EquityLoss,
			}
			if engine != "static" {
				g.SearchRank = analysis.Rank
				g.SearchLoss = analysis.EquityLoss
			}
			if analysis.Rank > 1 && len(analysis.Candidates) > 0 {
				g.Best = append([]bg.Play(nil), analysis.Candidates[0].Move.Plays...)
			}
			sess.LastGrade = g
		}
	}

	sess.LastBot = nil
	if w := sess.Board.Winner(); w != bg.None {
		sess.finishCheckers(w)
		if w == sess.human() {
			sess.Message = "You win!"
		} else {
			sess.Message = "Bot wins."
		}
		s.endGameLocked(sess)
		return sess, nil
	}

	// Bot may double before rolling. resolveTurnsLocked rolls if it does not.
	sess.Board.Turn = sess.botColor()
	sess.Board.Dice = [2]int8{}
	sess.Board.Remaining = nil
	sess.LastBotDice = [2]int8{}
	sess.TurnDice = [2]int8{}
	s.resolveTurnsLocked(sess)
	if sess.GameOver {
		s.endGameLocked(sess)
	} else {
		_ = s.persist(sess, "playing")
	}
	return sess, nil
}
