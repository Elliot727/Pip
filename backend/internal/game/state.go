package game

import (
	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/rating"
)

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

func pendingDoubleLabel(c bg.Color) string {
	if c == bg.White || c == bg.Black {
		return c.String()
	}
	return ""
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
