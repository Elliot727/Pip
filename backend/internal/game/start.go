package game

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/Elliot727/pip-backend/internal/bg"
)

func newID() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// Start creates a new game. human is White unless it is Black.
// Opening: both roll; higher starts with those dice.
// seed, when non-nil, fixes this game's dice. A nil seed chooses a random one.
// matchLength 0 is a money game. A positive length starts a match at 0–0.
// The usual match to request is 7. Crawford is on: a 1-point match starts as Crawford.
func (s *Store) Start(diff bg.Difficulty, seed *int64, matchLength int, human bg.Color, style bg.Style) (*Session, error) {
	return s.startForAccount("", diff, seed, matchLength, human, style)
}

func (s *Store) StartForAccount(accountID string, diff bg.Difficulty, seed *int64, matchLength int, human bg.Color, style bg.Style) (*Session, error) {
	return s.startForAccount(accountID, diff, seed, matchLength, human, style)
}

func (s *Store) startForAccount(accountID string, diff bg.Difficulty, seed *int64, matchLength int, human bg.Color, style bg.Style) (*Session, error) {
	if !diff.Valid() {
		diff = bg.DiffPly2Full
	}
	if err := bg.ValidMatchLength(matchLength); err != nil {
		return nil, err
	}
	if human != bg.Black {
		human = bg.White
	}
	chosen := int64(seedFromCrypto())
	if seed != nil {
		chosen = *seed
	}
	bot := bg.Bot{Diff: diff, Style: style}
	now := time.Now()
	sess := &Session{
		ID:        newID(),
		AccountID: accountID,
		Created:   now,
		used:      now,
		Diff:      diff,
		bot:       bot,
		BotName:   bot.Name(),
		Seed:      chosen,
		rng:       newDiceRNG(chosen),
		Human:     human,
	}
	if matchLength > 0 {
		sess.MatchLength = matchLength
		sess.GameNumber = 1
		sess.Crawford = bg.CrawfordNow(matchLength, 0, 0, false)
	}
	sess.Message = sess.dealOpening()
	if sess.Crawford {
		sess.Message = "Crawford. " + sess.Message
	}

	s.mu.Lock()
	s.sweepLocked(time.Now())
	s.byID[sess.ID] = sess
	// Opening may force passes (rare) or bot first move
	s.resolveTurnsLocked(sess)
	if err := s.persist(sess, "playing"); err != nil {
		delete(s.byID, sess.ID)
		s.mu.Unlock()
		return nil, err
	}
	if sess.GameOver {
		s.endGameLocked(sess)
	}
	s.mu.Unlock()

	return sess, nil
}

// dealOpening rolls the opening dice onto a fresh board.
// It consumes the session RNG, so a seeded match stays reproducible across games.
func (sess *Session) dealOpening() string {
	board := bg.NewStartingBoard()
	var dW, dB int8
	for {
		dW, dB = sess.rollDie(), sess.rollDie()
		if dW != dB {
			break
		}
	}
	var first bg.Color
	var msg string
	// Opening: each side rolls one die; winner plays both as their first turn
	// (standard backgammon — not the same as sharing rolls every turn).
	youDie, botDie := dW, dB
	if sess.human() == bg.Black {
		youDie, botDie = dB, dW
	}
	if dW > dB {
		first = bg.White
		board.Turn = bg.White
		board.SetDice(dW, dB)
	} else {
		first = bg.Black
		board.Turn = bg.Black
		board.SetDice(dB, dW)
	}
	if first == sess.human() {
		msg = fmt.Sprintf(
			"Opening (one die each): you %d · bot %d — you start with %d–%d. Later turns: full independent rolls. [%s]",
			youDie, botDie, youDie, botDie, sess.BotName,
		)
	} else {
		msg = fmt.Sprintf(
			"Opening (one die each): you %d · bot %d — bot starts with %d–%d. Later turns: full independent rolls. [%s]",
			youDie, botDie, botDie, youDie, sess.BotName,
		)
	}
	sess.Board = board
	sess.HumanTurn = board.Turn == sess.human()
	sess.TurnDice = board.Dice
	sess.LastBot = nil
	sess.LastBotDice = [2]int8{}
	if board.Turn == sess.botColor() {
		sess.LastBotDice = board.Dice
	}
	sess.initLog(dW, dB, first)
	sess.LogHeader.BotLevel = uint8(sess.Diff)
	return msg
}

// adoptMatch copies XGID match fields off the board onto the session.
func (sess *Session) adoptMatch() {
	b := sess.Board
	sess.MatchLength = b.MatchLength
	sess.ScoreWhite = b.ScoreWhite
	sess.ScoreBlack = b.ScoreBlack
	sess.Crawford = false
	sess.PostCrawford = false
	sess.GameNumber = 0
	sess.MatchOver = false
	if b.MatchLength <= 0 {
		return
	}
	sess.GameNumber = 1
	sess.Crawford = b.Crawford
	away := (b.ScoreWhite == b.MatchLength-1 || b.ScoreBlack == b.MatchLength-1) &&
		b.ScoreWhite < b.MatchLength && b.ScoreBlack < b.MatchLength
	sess.PostCrawford = !b.Crawford && away
}

// LoadXGID starts (or resets) a session from an XGID position.
// human is White unless it is Black. If the bot is on roll, it plays through.
func (s *Store) LoadXGID(xgid string, diff bg.Difficulty, human bg.Color, style bg.Style) (*Session, error) {
	return s.loadXGIDForAccount("", xgid, diff, human, style)
}

func (s *Store) LoadXGIDForAccount(accountID, xgid string, diff bg.Difficulty, human bg.Color, style bg.Style) (*Session, error) {
	return s.loadXGIDForAccount(accountID, xgid, diff, human, style)
}

func (s *Store) loadXGIDForAccount(accountID, xgid string, diff bg.Difficulty, human bg.Color, style bg.Style) (*Session, error) {
	if !diff.Valid() {
		diff = bg.DiffPly2Full
	}
	if human != bg.Black {
		human = bg.White
	}
	board, err := bg.ParseXGID(xgid)
	if err != nil {
		return nil, err
	}
	chosen := int64(seedFromCrypto())
	bot := bg.Bot{Diff: diff, Style: style}
	now := time.Now()
	sess := &Session{
		ID:        newID(),
		AccountID: accountID,
		Created:   now,
		used:      now,
		Diff:      diff,
		bot:       bot,
		Seed:      chosen,
		rng:       newDiceRNG(chosen),
		Human:     human,
	}
	// A side with no dice may double before rolling. The human waits for
	// /double or /roll. The bot decides in resolveTurnsLocked.
	// Opening dice unknown — store turn die as open
	openW, openB := board.Dice[0], board.Dice[1]
	if board.Turn == bg.Black {
		openW, openB = openB, openW
	}
	sess.Board = board
	sess.BotName = bot.Name()
	sess.adoptMatch()
	sess.Message = fmt.Sprintf("Loaded XGID. [%s] You are %s.", bot.Name(), sess.human())
	sess.HumanTurn = board.Turn == sess.human()
	sess.TurnDice = board.Dice
	sess.initLog(openW, openB, board.Turn)
	sess.LogHeader.BotLevel = uint8(diff)
	if board.Turn == sess.botColor() {
		sess.LastBotDice = board.Dice
	}

	s.mu.Lock()
	s.sweepLocked(time.Now())
	s.byID[sess.ID] = sess
	// If bot to move, play through until human
	if board.Turn == sess.botColor() {
		s.resolveTurnsLocked(sess)
	}
	if err := s.persist(sess, "playing"); err != nil {
		delete(s.byID, sess.ID)
		s.mu.Unlock()
		return nil, err
	}
	if sess.GameOver {
		s.endGameLocked(sess)
	}
	s.mu.Unlock()
	return sess, nil
}
