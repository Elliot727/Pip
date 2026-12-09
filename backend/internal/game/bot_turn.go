package game

import (
	"fmt"

	"github.com/Elliot727/pip-backend/internal/bg"
)

// beginHumanTurn hands the turn to the human with no dice, so they may double or roll.
func beginHumanTurn(sess *Session) {
	sess.Board.Turn = sess.human()
	sess.Board.Dice = [2]int8{}
	sess.Board.Remaining = nil
	sess.TurnDice = [2]int8{}
	sess.HumanTurn = true
}

// resolveTurnsLocked runs from the current side-to-move.
// The bot may double before rolling, then rolls and plays. The human's turn is
// returned with no dice unless dice were already on the board (the opening
// roll). Call with mu held.
func (s *Store) resolveTurnsLocked(sess *Session) {
	// Cap passes so a pathological state cannot spin forever
	for i := 0; i < 64 && !sess.GameOver; i++ {
		turn := sess.Board.Turn

		if turn == sess.botColor() {
			if sess.Board.Dice[0] < 1 || sess.Board.Dice[1] < 1 {
				if sess.PendingDouble != bg.None {
					sess.HumanTurn = true
					return
				}
				if s.botDoubles(sess) {
					view := sess.cubeView()
					a := bg.GradeCubeOffer(&view, true)
					sess.appendDouble(sess.botColor())
					sess.attachCubeGrade(a, false)
					sess.PendingDouble = sess.botColor()
					sess.HumanTurn = true
					sess.Message += " Bot doubles."
					return
				}
				d1, d2 := sess.rollDice()
				sess.Board.SetDice(d1, d2)
				sess.Message += fmt.Sprintf(" Bot rolls %d–%d.", d1, d2)
			}
			// Remember the dice currently on the board as the bot's roll
			sess.LastBotDice = sess.Board.Dice
			sess.TurnDice = sess.Board.Dice
			if cannotMove(&sess.Board) {
				sess.LastBot = nil
				sess.appendBotResolution(sess.TurnDice, []bg.Play{})
				sess.Board.Remaining = nil
				sess.Message += " Bot cannot move — pass."
				sess.appendPass(sess.botColor(), sess.TurnDice[0], sess.TurnDice[1])
				beginHumanTurn(sess)
				return
			}
			// Bot plays with LastBotDice already set
			s.applyBotTurn(sess)
			if sess.GameOver {
				sess.appendEnd()
				return
			}
			beginHumanTurn(sess)
			return
		}

		// Human to act. No dice yet: wait for /double or /roll.
		if sess.Board.Dice[0] < 1 || sess.Board.Dice[1] < 1 {
			beginHumanTurn(sess)
			return
		}

		// Human's turn, dice already rolled (opening, or /roll).
		sess.TurnDice = sess.Board.Dice
		if cannotMove(&sess.Board) {
			sess.Board.Remaining = nil
			sess.Message += " You cannot move — pass."
			sess.appendPass(sess.human(), sess.TurnDice[0], sess.TurnDice[1])
			passDice := sess.TurnDice
			sess.pendingWhitePass = &passDice
			sess.Board.Turn = sess.botColor()
			sess.Board.Dice = [2]int8{}
			sess.Board.Remaining = nil
			sess.LastBotDice = [2]int8{}
			sess.TurnDice = [2]int8{}
			continue
		}

		// Human can move — wait for them
		sess.HumanTurn = true
		return
	}
	// Safety: give human the turn even if loop cap hit. Do not roll for them.
	if !sess.GameOver {
		if sess.Board.Turn != sess.human() || sess.Board.Dice[0] < 1 || sess.Board.Dice[1] < 1 {
			beginHumanTurn(sess)
			return
		}
		sess.HumanTurn = true
	}
}

func (s *Store) applyBotTurn(sess *Session) {
	dice := sess.TurnDice
	if cannotMove(&sess.Board) {
		sess.LastBot = nil
		sess.appendBotResolution(dice, []bg.Play{})
		sess.Board.Remaining = nil
		sess.appendPass(sess.botColor(), dice[0], dice[1])
		return
	}
	before := bg.Cubeless(&sess.Board)
	decision := len(sess.Board.LegalMoves()) > 1
	m := sess.bot.Choose(sess.Board)
	// Bot might return empty if Choose is confused — treat as pass
	if len(m.Plays) == 0 {
		sess.LastBot = nil
		sess.appendBotResolution(dice, []bg.Play{})
		sess.Board.Remaining = nil
		sess.Message += " Bot passes."
		sess.appendPass(sess.botColor(), dice[0], dice[1])
		return
	}
	sess.LastBot = append([]bg.Play(nil), m.Plays...)
	sess.appendBotResolution(dice, m.Plays)
	sess.Board.ApplyMoveForced(m)
	sess.Message += " Bot moved."
	sess.appendTurn(sess.botColor(), dice[0], dice[1], m.Plays, before, decision, nil)
	if w := sess.Board.Winner(); w != bg.None {
		sess.finishCheckers(w)
		if w == sess.botColor() {
			sess.Message = "Bot wins."
		} else {
			sess.Message = "You win!"
		}
	}
}

func (sess *Session) appendBotResolution(dice [2]int8, plays []bg.Play) {
	turn := BotTurn{
		Dice:            dice,
		Plays:           append([]bg.Play(nil), plays...),
		WhitePassBefore: sess.pendingWhitePass,
	}
	sess.pendingWhitePass = nil
	sess.BotTurns = append(sess.BotTurns, turn)
}
