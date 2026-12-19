package game

import (
	"context"
	"fmt"
	mrand "math/rand"
	"strings"
	"sync"
	"time"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/gamelog"
)

type Session struct {
	ID        string    `json:"id"`
	AccountID string    `json:"-"`
	Board     bg.Board  `json:"-"`
	Created   time.Time `json:"created"`
	used      time.Time
	BotName   string `json:"botName"`
	Message   string `json:"message,omitempty"`
	GameOver  bool   `json:"gameOver"`
	Winner    string `json:"winner,omitempty"` // white|black|none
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

	// MatchLength 0 is a money game. Score, Crawford, and game number also live
	// on a persisted match row (PIP-42). The game table still stores the last
	// game only until PIP-45.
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
	Kind       string    `json:"kind,omitempty"`
	CubeAction string    `json:"cubeAction,omitempty"`
	BestAction string    `json:"bestAction,omitempty"`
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

func (s *Store) Get(id string) (*Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lookup(id)
}

// GetForAccount prevents one signed-in player from acting on another player's
// in-memory game.
func (s *Store) GetForAccount(accountID, id string) (*Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, err := s.lookup(id)
	if err != nil || sess.AccountID != accountID {
		return nil, fmt.Errorf("game not found")
	}
	return sess, nil
}
