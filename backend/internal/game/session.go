package game

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	mrand "math/rand"
	"strings"
	"sync"
	"time"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/gamelog"
	"github.com/Elliot727/pip-backend/internal/rating"
)

type Session struct {
	ID       string    `json:"id"`
	Board    bg.Board  `json:"-"`
	Created  time.Time `json:"created"`
	used     time.Time
	BotName  string `json:"botName"`
	Message  string `json:"message,omitempty"`
	GameOver bool   `json:"gameOver"`
	Winner   string `json:"winner,omitempty"` // white|black|none
	// Result is "" for a normal finish and "resigned" when the human resigns.
	Result string `json:"-"`
	// Source is "" for live games, "import" for match-file imports (unrated).
	Source  string    `json:"-"`
	LastBot []bg.Play `json:"lastBotPlays,omitempty"`
	// LastBotDice is the roll the bot actually played (or passed on) this half-turn.
	// Separate from Board.Dice, which is always the side currently to move.
	LastBotDice [2]int8 `json:"-"`
	// BotTurns contains every bot half-turn resolved by the latest request.
	// Usually this has one item; forced human passes can produce several.
	BotTurns         []BotTurn `json:"-"`
	pendingWhitePass *[2]int8  `json:"-"`
	HumanTurn        bool      `json:"humanTurn"`
	// Human is the colour the person plays. White is the default.
	Human bg.Color `json:"-"`

	// Persistent move log (custom binary via gamelog).
	LogHeader gamelog.Header  `json:"-"`
	LogEvents []gamelog.Event `json:"-"`
	// Dice on the board at the start of the current side's turn (for logging).
	TurnDice [2]int8 `json:"-"`

	Diff bg.Difficulty `json:"-"`
	bot  bg.Bot        `json:"-"`
	// Seed is this game's dice seed. It stays on the session; history does not store it.
	Seed int64       `json:"-"`
	rng  *mrand.Rand `json:"-"`

	// LastGrade is the most recent human decision (checker play or cube action).
	LastGrade *MoveGrade `json:"-"`

	// PendingDouble is the player who offered a double that is not yet taken
	// or dropped. None means no offer is live. A human double is answered
	// immediately. A bot double waits for /take or /drop.
	PendingDouble bg.Color `json:"-"`
	// Points is the stake the winner of the current game collects.
	// It stays on the session: the game table has no points column.
	Points int `json:"-"`

	// MatchLength 0 is a money game. The score, Crawford flag, and game number
	// live on the session only. Nothing here is written to the database.
	MatchLength  int  `json:"-"`
	ScoreWhite   int  `json:"-"`
	ScoreBlack   int  `json:"-"`
	Crawford     bool `json:"-"`
	PostCrawford bool `json:"-"`
	GameNumber   int  `json:"-"`
	MatchOver    bool `json:"-"`
	// matchWinners is each finished game in this match, white or black.
	// One Glicko-2 period at match end uses the whole list.
	matchWinners []string
}

// MoveGrade is the live after-move evaluation shown to the human.
type MoveGrade struct {
	Label      string    `json:"label"`
	Loss       float64   `json:"loss"`
	Rank       int       `json:"rank"`
	Best       []bg.Play `json:"best,omitempty"`
	Win        float64   `json:"win,omitempty"`
	Gammon     float64   `json:"gammon,omitempty"`
	Bg         float64   `json:"bg,omitempty"`
	LoseGammon float64   `json:"loseGammon,omitempty"`
	LoseBg     float64   `json:"loseBg,omitempty"`
	BestWin    float64   `json:"bestWin,omitempty"`
	BestGammon float64   `json:"bestGammon,omitempty"`
	BestBg     float64   `json:"bestBg,omitempty"`
	Kind       string `json:"kind,omitempty"`
	CubeAction string `json:"cubeAction,omitempty"`
	BestAction string `json:"bestAction,omitempty"`
	// Engine is "static" or the opponent ladder id used to rank a checker play.
	Engine     string  `json:"engine,omitempty"`
	StaticRank int     `json:"staticRank,omitempty"`
	StaticLoss float64 `json:"staticLoss,omitempty"`
	SearchRank int     `json:"searchRank,omitempty"`
	SearchLoss float64 `json:"searchLoss,omitempty"`
}

type BotTurn struct {
	Dice            [2]int8   `json:"dice"`
	Plays           []bg.Play `json:"plays"`
	WhitePassBefore *[2]int8  `json:"whitePassBefore,omitempty"`
}

// Public state for JSON.
type State struct {
	ID       string   `json:"id"`
	Seed     int64    `json:"seed"`
	Points   [25]int8 `json:"points"` // 1-24 used
	BarWhite int8     `json:"barWhite"`
	BarBlack int8     `json:"barBlack"`
	OffWhite int8     `json:"offWhite"`
	OffBlack int8     `json:"offBlack"`
	Turn     string   `json:"turn"`
	// Dice is the roll for the side currently to move.
	Dice       [2]int8   `json:"dice"`
	Remaining  []int8    `json:"remaining"`
	LegalMoves []bg.Move `json:"legalMoves"`
	BotName    string    `json:"botName"`
	BotLevel   string    `json:"botLevel"`
	BotStyle   string    `json:"botStyle,omitempty"`
	Message    string    `json:"message,omitempty"`
	GameOver   bool      `json:"gameOver"`
	Winner     string    `json:"winner,omitempty"`
	LastBot    []bg.Play `json:"lastBotPlays,omitempty"`
	// LastBotDice is what the bot rolled for its last turn (not the same as dice).
	LastBotDice [2]int8   `json:"lastBotDice"`
	BotTurns    []BotTurn `json:"botTurns,omitempty"`
	PipWhite    int       `json:"pipWhite"`
	PipBlack    int       `json:"pipBlack"`
	HumanColor  string    `json:"humanColor"`
	CanMove     bool      `json:"canMove"`
	// Equity is cubeless money from White's view, about −3…+3.
	Equity float64 `json:"equity"`
	// WinPct is P(White wins) including gammons, 0–100.
	WinPct     float64 `json:"winPct"`
	Win        float64 `json:"win"`
	Gammon     float64 `json:"gammon"`
	Bg         float64 `json:"bg"`
	LoseGammon float64 `json:"loseGammon"`
	LoseBg     float64 `json:"loseBg"`
	// CubeValue is 1, 2, 4, ..., 64. CubeOwner is centre, white, or black.
	CubeValue int8   `json:"cubeValue"`
	CubeOwner string `json:"cubeOwner"`
	// PendingDouble is white or black when a double is waiting for a
	// take or a drop. Empty when nothing is offered.
	PendingDouble string `json:"pendingDouble,omitempty"`
	// Result is the stake once this game (or the match) is over.
	Result *GameResult `json:"result,omitempty"`
	// Match is set for a match. Money games omit it.
	Match *MatchState `json:"match,omitempty"`
	XGID  string      `json:"xgid"`
	// Glicko-2 ratings (you + current bot), if DB available.
	YourElo int     `json:"yourElo,omitempty"`
	YourRD  float64 `json:"yourRd,omitempty"`
	BotElo  int     `json:"botElo,omitempty"`
	BotRD   float64 `json:"botRd,omitempty"`
	// DeltaElo is rating change from the game just finished (0 if still playing).
	DeltaElo *int `json:"deltaElo,omitempty"`
	// LastGrade is the human's most recent checker or cube decision, if any.
	LastGrade *MoveGrade `json:"lastGrade,omitempty"`
}

// GameResult is the stake returned with a finished game.
// Points is cube × (1 single / 2 gammon / 3 backgammon).
// Jacoby applies in money games when the board's Jacoby bit is set.
type GameResult struct {
	Winner string `json:"winner"`
	Points int    `json:"points"`
}

// MatchState is the in-memory match score. Over is true once someone reaches Length.
type MatchState struct {
	Length     int  `json:"length"`
	ScoreWhite int  `json:"scoreWhite"`
	ScoreBlack int  `json:"scoreBlack"`
	Crawford   bool `json:"crawford"`
	Game       int  `json:"game"`
	Over       bool `json:"over"`
}

type Store struct {
	mu   sync.Mutex
	byID map[string]*Session
	db   *db.DB
}

// sessionTTL is how long an idle in-memory game stays in RAM.
// Finished games are dropped immediately after a successful history write.
const sessionTTL = 4 * time.Hour

func NewStore(database *db.DB) *Store {
	return &Store{byID: make(map[string]*Session), db: database}
}

// Sweep drops idle sessions older than a few hours.
func (s *Store) Sweep() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sweepLocked(time.Now())
}

func (s *Store) sweepLocked(now time.Time) {
	for id, sess := range s.byID {
		if now.Sub(sess.used) >= sessionTTL {
			delete(s.byID, id)
		}
	}
}

// lookup returns an in-memory session and marks it used. Caller holds mu.
func (s *Store) lookup(id string) (*Session, error) {
	s.sweepLocked(time.Now())
	sess, ok := s.byID[id]
	if !ok {
		return nil, fmt.Errorf("game not found")
	}
	sess.used = time.Now()
	return sess, nil
}

// SessionCount returns the number of live in-memory games.
func (s *Store) SessionCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.byID)
}

// Ping reports whether the session database still answers. A nil store or a
// store with no database is treated as healthy so tests without SQLite keep working.
func (s *Store) Ping(ctx context.Context) error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.PingContext(ctx)
}

func newID() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// cannotMove is true when the side to move has dice but no legal plays (must pass).
func cannotMove(b *bg.Board) bool {
	if b.Turn == bg.None || len(b.Remaining) == 0 {
		return true
	}
	moves := b.LegalMoves()
	if len(moves) == 0 {
		return true
	}
	// Sole “empty” move = pass
	if len(moves) == 1 && len(moves[0].Plays) == 0 {
		return true
	}
	return false
}

func hasRealMoves(b *bg.Board) bool {
	return !cannotMove(b)
}

func (sess *Session) human() bg.Color {
	if sess.Human == bg.Black {
		return bg.Black
	}
	return bg.White
}

func (sess *Session) botColor() bg.Color {
	return sess.human().Opp()
}

func ParseHumanColor(s string) (bg.Color, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "white":
		return bg.White, nil
	case "black":
		return bg.Black, nil
	default:
		return bg.None, fmt.Errorf("humanColor must be white or black")
	}
}

// Start creates a new game. human is White unless it is Black.
// Opening: both roll; higher starts with those dice.
// seed, when non-nil, fixes this game's dice. A nil seed chooses a random one.
// matchLength 0 is a money game. A positive length starts a match at 0–0.
// The usual match to request is 7. Crawford is on: a 1-point match starts as Crawford.
func (s *Store) Start(diff bg.Difficulty, seed *int64, matchLength int, human bg.Color, style bg.Style) (*Session, error) {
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
		ID:      newID(),
		Created: now,
		used:    now,
		Diff:    diff,
		bot:     bot,
		BotName: bot.Name(),
		Seed:    chosen,
		rng:     newDiceRNG(chosen),
		Human:   human,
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

// cubeView is the board plus the session match, for a cube decision.
func (sess *Session) cubeView() bg.Board {
	b := sess.Board
	b.MatchLength = sess.MatchLength
	b.ScoreWhite = sess.ScoreWhite
	b.ScoreBlack = sess.ScoreBlack
	b.Crawford = sess.Crawford
	return b
}

// XGID encodes the board plus the session's match score.
func (sess *Session) XGID() string {
	b := sess.Board
	b.MatchLength = sess.MatchLength
	b.ScoreWhite = sess.ScoreWhite
	b.ScoreBlack = sess.ScoreBlack
	b.Crawford = sess.Crawford
	return bg.EncodeXGID(&b)
}

// LoadXGID starts (or resets) a session from an XGID position.
// human is White unless it is Black. If the bot is on roll, it plays through.
func (s *Store) LoadXGID(xgid string, diff bg.Difficulty, human bg.Color, style bg.Style) (*Session, error) {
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
		ID:      newID(),
		Created: now,
		used:    now,
		Diff:    diff,
		bot:     bot,
		Seed:    chosen,
		rng:     newDiceRNG(chosen),
		Human:   human,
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

func (s *Store) Get(id string) (*Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lookup(id)
}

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

// ErrFinished is returned when a game that is already over is resigned.
var ErrFinished = errors.New("game already finished")

// ErrPersist is returned when the first save of a new game fails.
var ErrPersist = errors.New("persist game")

// Resign ends the game as a loss for the human at the given stake
// (1 single, 2 gammon, 3 backgammon) and records it through the same
// history and Glicko-2 path as a normal finish.
func (s *Store) Resign(id string, level int) (*Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, err := s.lookup(id)
	if err != nil {
		return nil, err
	}
	if sess.GameOver {
		return nil, ErrFinished
	}
	points, err := sess.Board.ResignStake(sess.human(), level)
	if err != nil {
		return nil, err
	}
	sess.GameOver = true
	sess.HumanTurn = false
	sess.Winner = sess.botColor().String()
	sess.Result = "resigned"
	sess.Points = points
	sess.Message = "You resigned."
	s.endGameLocked(sess)
	return sess, nil
}

// endGameLocked scores a finished game. Money games are saved and rated.
// A match adds the stake to the winner. The next game starts in this same
// session until someone reaches the match length. Caller holds mu.
// Match history is not stored: the database row is the last game only,
// written when the match ends. Glicko-2 waits for the match and then
// applies every game as one rating period.
func (s *Store) endGameLocked(sess *Session) {
	if sess.MatchLength <= 0 {
		s.finishLocked(sess)
		return
	}
	switch sess.Winner {
	case bg.White.String():
		sess.ScoreWhite += sess.Points
		sess.matchWinners = append(sess.matchWinners, sess.Winner)
	case bg.Black.String():
		sess.ScoreBlack += sess.Points
		sess.matchWinners = append(sess.matchWinners, sess.Winner)
	}
	if sess.ScoreWhite >= sess.MatchLength || sess.ScoreBlack >= sess.MatchLength {
		sess.MatchOver = true
		sess.GameOver = true
		sess.HumanTurn = false
		lead := "You win"
		if sess.Winner == sess.botColor().String() {
			lead = "Bot wins"
		}
		if sess.Result == "resigned" {
			lead = "You resigned."
			sess.Message = fmt.Sprintf("%s Match %d–%d.", lead, sess.ScoreWhite, sess.ScoreBlack)
		} else {
			sess.Message = fmt.Sprintf("%s the match, %d–%d.", lead, sess.ScoreWhite, sess.ScoreBlack)
		}
		s.finishLocked(sess)
		return
	}
	points := sess.Points
	winner := sess.Winner
	if sess.Crawford || sess.PostCrawford {
		sess.PostCrawford = true
		sess.Crawford = false
	} else {
		sess.Crawford = bg.CrawfordNow(sess.MatchLength, sess.ScoreWhite, sess.ScoreBlack, false)
	}
	sess.GameNumber++
	sess.GameOver = false
	sess.MatchOver = false
	sess.Winner = ""
	sess.Result = ""
	sess.Points = 0
	sess.PendingDouble = bg.None
	sess.LastBot = nil
	sess.BotTurns = nil
	sess.pendingWhitePass = nil
	sess.LastGrade = nil
	who := "You score"
	if winner == sess.botColor().String() {
		who = "Bot scores"
	}
	note := ""
	if sess.Crawford {
		note = " Crawford."
	}
	opening := sess.dealOpening()
	sess.Message = fmt.Sprintf("%s %d. Match %d–%d.%s %s", who, points, sess.ScoreWhite, sess.ScoreBlack, note, opening)
	s.resolveTurnsLocked(sess)
	if sess.GameOver {
		// A fresh opening cannot already be won. Save it if that ever changes
		// rather than chaining again.
		s.finishLocked(sess)
		return
	}
	_ = s.persist(sess, "playing")
}

// finishLocked writes the gamelog end event, saves history, and updates ratings.
// Caller holds mu. GameOver and Winner are already set. A second call would
// rate the game again, so callers must invoke it only on the transition to finished.
// After a successful history write the live session is dropped from memory.
func (s *Store) finishLocked(sess *Session) {
	if len(sess.LogEvents) == 0 || sess.LogEvents[len(sess.LogEvents)-1].Kind != gamelog.KindEnd {
		sess.appendEnd()
	}
	if err := s.persist(sess, "finished"); err != nil {
		s.recordHumanResult(sess)
		return
	}
	s.recordHumanResult(sess)
	delete(s.byID, sess.ID)
}

// recordHumanResult updates Glicko-2 for the human vs the bot.
// Money games are one result. A match is one period of every finished game.
func (s *Store) recordHumanResult(sess *Session) {
	if s.db == nil || sess.Winner == "" || sess.Winner == "none" {
		return
	}
	winners := sess.matchWinners
	if len(winners) == 0 {
		winners = []string{sess.Winner}
	}
	botID := rating.BotID(sess.Diff)
	whiteID, blackID := rating.HumanID, botID
	if sess.human() == bg.Black {
		whiteID, blackID = botID, rating.HumanID
	}
	// Snapshot human rating before for delta display
	before, _ := s.db.GetRating(rating.HumanID)
	if err := rating.ApplyPeriod(s.db, whiteID, blackID, winners, "human", true); err != nil {
		log.Printf("apply match: game %s player %s: %v", sess.ID, rating.HumanID, err)
		return
	}
	after, err := s.db.GetRating(rating.HumanID)
	if err != nil {
		return
	}
	if before != nil {
		d := after.Elo - before.Elo
		sess.Message += fmt.Sprintf("  Rating %d → %d (%+d).", before.Elo, after.Elo, d)
	}
	if err := s.db.AppendRatingHistory(db.RatingHistory{
		GameID:     sess.ID,
		GameNumber: sess.GameNumber,
		Bot:        sess.Diff.String(),
		Result:     ratingHistoryResult(sess),
		Rating:     after.Rating,
		RD:         after.RD,
	}); err != nil {
		log.Printf("append rating history: game %s player %s: %v", sess.ID, rating.HumanID, err)
	}
}

// ratingHistoryResult matches the game-history vocabulary: win, loss, or resigned.
func ratingHistoryResult(sess *Session) string {
	if sess.Result == "resigned" {
		return "resigned"
	}
	if sess.Winner == sess.human().String() {
		return "win"
	}
	return "loss"
}

func pendingDoubleLabel(c bg.Color) string {
	if c == bg.White || c == bg.Black {
		return c.String()
	}
	return ""
}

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

func (s *Store) Public(sess *Session) State {
	b := sess.Board
	legal := []bg.Move{}
	can := false
	if !sess.GameOver && b.Turn == sess.human() && b.Dice[0] >= 1 && b.Dice[1] >= 1 {
		legal = b.LegalMoves()
		can = hasRealMoves(&b)
		// Always expose a pass option when stuck
		if !can && len(legal) == 0 {
			legal = []bg.Move{{Plays: []bg.Play{}}}
		}
	}
	rem := append([]int8(nil), b.Remaining...)
	pr := bg.EstimateProbs(&b)
	eq := pr.Equity()
	winPct := pr.Win * 100
	st := State{
		ID:            sess.ID,
		Seed:          sess.Seed,
		Points:        b.Points,
		BarWhite:      b.BarWhite,
		BarBlack:      b.BarBlack,
		OffWhite:      b.OffWhite,
		OffBlack:      b.OffBlack,
		Turn:          b.Turn.String(),
		Dice:          b.Dice,
		Remaining:     rem,
		LegalMoves:    legal,
		BotName:       sess.BotName,
		BotLevel:      sess.Diff.String(),
		Message:       sess.Message,
		GameOver:      sess.GameOver,
		Winner:        sess.Winner,
		LastBot:       sess.LastBot,
		LastBotDice:   sess.LastBotDice,
		BotTurns:      append([]BotTurn(nil), sess.BotTurns...),
		PipWhite:      b.PipCount(bg.White),
		PipBlack:      b.PipCount(bg.Black),
		HumanColor:    sess.human().String(),
		CanMove:       can,
		Equity:        eq,
		WinPct:        winPct,
		Win:           pr.Win,
		Gammon:        pr.Gammon,
		Bg:            pr.Bg,
		LoseGammon:    pr.LoseGammon,
		LoseBg:        pr.LoseBg,
		CubeValue:     b.CubeValue,
		CubeOwner:     b.CubeOwner.String(),
		PendingDouble: pendingDoubleLabel(sess.PendingDouble),
		XGID:          sess.XGID(),
		LastGrade:     sess.LastGrade,
	}
	if sess.bot.Style != bg.StyleStandard {
		st.BotStyle = sess.bot.Style.String()
	}
	if sess.MatchLength > 0 {
		st.Match = &MatchState{
			Length:     sess.MatchLength,
			ScoreWhite: sess.ScoreWhite,
			ScoreBlack: sess.ScoreBlack,
			Crawford:   sess.Crawford,
			Game:       sess.GameNumber,
			Over:       sess.MatchOver,
		}
	}
	if st.CubeValue < 1 {
		st.CubeValue = 1
	}
	if sess.GameOver && (sess.Winner == bg.White.String() || sess.Winner == bg.Black.String()) {
		st.Result = &GameResult{Winner: sess.Winner, Points: sess.Points}
	}
	if s.db != nil {
		if you, err := s.db.GetRating(rating.HumanID); err == nil {
			st.YourElo = you.Elo
			st.YourRD = you.RD
		}
		if bot, err := s.db.GetRating(rating.BotID(sess.Diff)); err == nil {
			st.BotElo = bot.Elo
			st.BotRD = bot.RD
		}
	}
	return st
}

// Ratings returns full ladder ratings + pair stats.
func (s *Store) Ratings() (*db.RatingSummary, error) {
	if s.db == nil {
		return &db.RatingSummary{}, nil
	}
	players, err := s.db.ListRatings()
	if err != nil {
		return nil, err
	}
	pairs, err := s.db.ListPairStats(false)
	if err != nil {
		return nil, err
	}
	return &db.RatingSummary{Players: players, Pairs: pairs}, nil
}

// HumanRatingHistory returns the human rating after each finished game, oldest first.
func (s *Store) HumanRatingHistory(limit int) ([]db.RatingHistory, error) {
	if s.db == nil {
		return []db.RatingHistory{}, nil
	}
	return s.db.ListHumanRatingHistory(limit)
}
