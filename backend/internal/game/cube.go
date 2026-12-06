package game

import (
	"fmt"
	"os"

	"github.com/Elliot727/pip-backend/internal/bg"
)

// live returns the session for a cube action. Caller holds mu.
func (s *Store) live(id string) (*Session, error) {
	sess, err := s.lookup(id)
	if err != nil {
		return nil, err
	}
	if sess.GameOver {
		return nil, ErrFinished
	}
	return sess, nil
}

// finishCheckers records a natural win.
// Money games use Jacoby when the board's Jacoby bit is set.
// Match games pay the full gammon multiplier.
func (sess *Session) finishCheckers(w bg.Color) {
	sess.GameOver = true
	sess.HumanTurn = false
	sess.Winner = w.String()
	if sess.MatchLength > 0 {
		sess.Points = sess.Board.MatchPoints(w)
		return
	}
	sess.Points = sess.Board.MoneyPoints(w)
}

// Double is the human offering the cube before rolling.
// The bot takes or drops from the cube market. Beavers are rejected
// unless the imported position's beaver bit is set. The cube never goes past 64.
func (s *Store) Double(id string) (*Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, err := s.live(id)
	if err != nil {
		return nil, err
	}
	if sess.Crawford {
		return nil, bg.IllegalCube("no doubling in the Crawford game")
	}
	if err := sess.Board.OfferDouble(sess.human(), sess.PendingDouble); err != nil {
		return nil, err
	}
	grade := sess.gradeCubeOffer(true)
	sess.appendDouble(sess.human())
	sess.attachCubeGrade(grade, true)
	view := sess.cubeView()
	market := bg.EvaluateCube(&view)
	if market.DoubleTake <= market.DoublePass {
		if err := sess.Board.TakeDouble(sess.human()); err != nil {
			return nil, err
		}
		sess.appendTake(sess.botColor())
		sess.PendingDouble = bg.None
		sess.HumanTurn = true
		sess.Message = "You double. Bot takes."
		_ = s.persist(sess, "playing")
		return sess, nil
	}
	winner, points, err := sess.Board.DropResult(sess.human())
	if err != nil {
		return nil, err
	}
	sess.appendDrop(sess.botColor(), points)
	sess.PendingDouble = bg.None
	sess.GameOver = true
	sess.HumanTurn = false
	sess.Winner = winner.String()
	sess.Points = points
	sess.Message = "You double. Bot drops."
	s.endGameLocked(sess)
	sess.setCubeGrade(grade)
	return sess, nil
}

// botOffersDouble is off unless PIP_BOT_OFFERS_DOUBLE=1, same style as
// PIP_LONG_TESTS. The client cannot take or drop yet, so an offer would
// leave the game waiting on pendingDouble.
func botOffersDouble() bool {
	return os.Getenv("PIP_BOT_OFFERS_DOUBLE") == "1"
}

// botDoubles reports whether the bot, on roll with no dice, should offer.
func (s *Store) botDoubles(sess *Session) bool {
	if !botOffersDouble() {
		return false
	}
	b := sess.cubeView()
	if err := b.OfferDouble(sess.botColor(), sess.PendingDouble); err != nil {
		return false
	}
	d := bg.EvaluateCube(&b)
	return d.Action == bg.ActionDoubleTake || d.Action == bg.ActionDoublePass
}

// Roll throws the human's dice. 409 if it is not their turn or the dice are already rolled.
func (s *Store) Roll(id string) (*Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, err := s.live(id)
	if err != nil {
		return nil, err
	}
	if sess.Board.Turn != sess.human() {
		return nil, bg.IllegalCube("not your turn")
	}
	if sess.PendingDouble != bg.None {
		return nil, bg.IllegalCube("a double is pending")
	}
	if sess.Board.Dice[0] >= 1 && sess.Board.Dice[1] >= 1 {
		return nil, bg.IllegalCube("already rolled")
	}
	if sess.humanCouldDouble() {
		grade := sess.gradeCubeOffer(false)
		sess.appendNoDouble(sess.human())
		sess.attachCubeGrade(grade, true)
	}
	d1, d2 := sess.rollDice()
	sess.Board.SetDice(d1, d2)
	sess.TurnDice = sess.Board.Dice
	sess.HumanTurn = true
	if sess.Message == "" {
		sess.Message = fmt.Sprintf("You roll %d–%d.", d1, d2)
	} else {
		sess.Message += fmt.Sprintf(" You roll %d–%d.", d1, d2)
	}
	_ = s.persist(sess, "playing")
	return sess, nil
}

// Take accepts a double the bot offered. The cube goes to the human at 2×,
// then the bot rolls and plays. The bot does not offer a double of its own.
func (s *Store) Take(id string) (*Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, err := s.live(id)
	if err != nil {
		return nil, err
	}
	if sess.PendingDouble != sess.botColor() {
		return nil, bg.IllegalCube("no double is pending")
	}
	grade := sess.gradeCubeResponse(true)
	if err := sess.Board.TakeDouble(sess.botColor()); err != nil {
		return nil, err
	}
	sess.appendTake(sess.human())
	sess.attachCubeGrade(grade, true)
	sess.PendingDouble = bg.None
	sess.BotTurns = nil
	sess.pendingWhitePass = nil
	sess.Message = "You take."
	d1, d2 := sess.rollDice()
	sess.Board.Turn = sess.botColor()
	sess.LastBotDice = [2]int8{d1, d2}
	sess.TurnDice = [2]int8{d1, d2}
	sess.Board.SetDice(d1, d2)
	s.resolveTurnsLocked(sess)
	if sess.GameOver {
		s.endGameLocked(sess)
		sess.setCubeGrade(grade)
	} else {
		_ = s.persist(sess, "playing")
	}
	return sess, nil
}

// Drop refuses a double the bot offered. The bot wins the current cube value.
func (s *Store) Drop(id string) (*Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, err := s.live(id)
	if err != nil {
		return nil, err
	}
	if sess.PendingDouble != sess.botColor() {
		return nil, bg.IllegalCube("no double is pending")
	}
	grade := sess.gradeCubeResponse(false)
	winner, points, err := sess.Board.DropResult(sess.PendingDouble)
	if err != nil {
		return nil, err
	}
	sess.appendDrop(sess.human(), points)
	sess.attachCubeGrade(grade, true)
	sess.PendingDouble = bg.None
	sess.GameOver = true
	sess.HumanTurn = false
	sess.Winner = winner.String()
	sess.Points = points
	sess.Message = "You drop."
	s.endGameLocked(sess)
	sess.setCubeGrade(grade)
	return sess, nil
}
