package game

import (
	"fmt"
	"log"
	"time"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/gamelog"
)

func (s *Session) initLog(openW, openB int8, first bg.Color) {
	flags := uint8(0)
	if s.MatchLength > 0 {
		flags = gamelog.FlagMatch
	}
	s.LogHeader = gamelog.Header{
		Version:     gamelog.VersionV6,
		Flags:       flags,
		Analysis:    1,
		First:       gamelog.SideFromColor(first),
		BotLevel:    2,
		OpenW:       uint8(openW),
		OpenB:       uint8(openB),
		MatchLength: u8(s.MatchLength),
		ScoreWhite:  u8(s.ScoreWhite),
		ScoreBlack:  u8(s.ScoreBlack),
		HumanSide:   gamelog.SideFromColor(s.human()),
	}
	s.LogEvents = nil
}

func u8(n int) uint8 {
	if n < 0 {
		return 0
	}
	if n > 255 {
		return 255
	}
	return uint8(n)
}

func (s *Session) appendTurn(side bg.Color, d1, d2 int8, plays []bg.Play, before float64, decision bool, analysis *bg.MoveAnalysis) {
	pr := bg.EstimateProbs(&s.Board)
	eq := pr.Equity()
	s.LogEvents = append(s.LogEvents, gamelog.Event{
		Kind:              gamelog.KindTurn,
		Side:              gamelog.SideFromColor(side),
		D1:                uint8(d1),
		D2:                uint8(d2),
		Plays:             gamelog.PlaysFromBG(plays),
		EquityMilli:       gamelog.EquityMilli(eq),
		EquityBeforeMilli: gamelog.EquityMilli(before),
		DeltaMilli:        gamelog.EquityMilli(eq - before),
		Decision:          decision,
		WinMilli:          gamelog.ProbMilli(pr.Win),
		GammonMilli:       gamelog.ProbMilli(pr.Gammon),
		BgMilli:           gamelog.ProbMilli(pr.Bg),
		LoseGammonMilli:   gamelog.ProbMilli(pr.LoseGammon),
		LoseBgMilli:       gamelog.ProbMilli(pr.LoseBg),
	})
	if analysis != nil {
		e := &s.LogEvents[len(s.LogEvents)-1]
		e.BestEquityMilli = gamelog.EquityMilli(analysis.BestEquity)
		e.PlayedEquityMilli = gamelog.EquityMilli(analysis.PlayedEquity)
		e.LossMilli = gamelog.LossMilli(analysis.EquityLoss)
		e.LuckMilli = gamelog.EquityMilli(analysis.RollLuck)
		e.WinMilli = gamelog.ProbMilli(analysis.PlayedProbs.Win)
		e.GammonMilli = gamelog.ProbMilli(analysis.PlayedProbs.Gammon)
		e.BgMilli = gamelog.ProbMilli(analysis.PlayedProbs.Bg)
		e.LoseGammonMilli = gamelog.ProbMilli(analysis.PlayedProbs.LoseGammon)
		e.LoseBgMilli = gamelog.ProbMilli(analysis.PlayedProbs.LoseBg)
		for _, c := range analysis.Candidates {
			e.Candidates = append(e.Candidates, gamelog.Candidate{
				Plays:           gamelog.PlaysFromBG(c.Move.Plays),
				EquityMilli:     gamelog.EquityMilli(c.Equity),
				LossMilli:       gamelog.LossMilli(c.Loss),
				WinMilli:        gamelog.ProbMilli(c.Probs.Win),
				GammonMilli:     gamelog.ProbMilli(c.Probs.Gammon),
				BgMilli:         gamelog.ProbMilli(c.Probs.Bg),
				LoseGammonMilli: gamelog.ProbMilli(c.Probs.LoseGammon),
				LoseBgMilli:     gamelog.ProbMilli(c.Probs.LoseBg),
			})
		}
	}
}

func (s *Session) setCubeGrade(a bg.CubeAnalysis) {
	s.LastGrade = &MoveGrade{
		Label:      bg.GradeLabel(a.EquityLoss),
		Loss:       a.EquityLoss,
		Rank:       a.Rank,
		Kind:       "cube",
		CubeAction: a.Played,
		BestAction: a.Best,
	}
}

func (s *Session) attachCubeGrade(a bg.CubeAnalysis, decision bool) {
	if len(s.LogEvents) == 0 {
		return
	}
	e := &s.LogEvents[len(s.LogEvents)-1]
	e.Decision = decision
	e.CubeAction = a.Played
	e.BestAction = a.Best
	e.BestEquityMilli = gamelog.EquityMilli(a.BestEquity)
	e.PlayedEquityMilli = gamelog.EquityMilli(a.PlayedEquity)
	e.LossMilli = gamelog.LossMilli(a.EquityLoss)
	e.NoDoubleMilli = gamelog.EquityMilli(a.Market.NoDouble)
	e.DoubleTakeMilli = gamelog.EquityMilli(a.Market.DoubleTake)
	e.DoublePassMilli = gamelog.EquityMilli(a.Market.DoublePass)
}

func (s *Session) gradeCubeOffer(doubled bool) bg.CubeAnalysis {
	view := s.cubeView()
	a := bg.GradeCubeOffer(&view, doubled)
	s.setCubeGrade(a)
	return a
}

func (s *Session) gradeCubeResponse(took bool) bg.CubeAnalysis {
	view := s.cubeView()
	a := bg.GradeCubeResponse(&view, took)
	s.setCubeGrade(a)
	return a
}

func (s *Session) humanCouldDouble() bool {
	if s.Crawford {
		return false
	}
	view := s.cubeView()
	return view.OfferDouble(s.human(), s.PendingDouble) == nil
}

func (s *Session) appendPass(side bg.Color, d1, d2 int8) {
	s.LogEvents = append(s.LogEvents, gamelog.Event{
		Kind: gamelog.KindPass,
		Side: gamelog.SideFromColor(side),
		D1:   uint8(d1),
		D2:   uint8(d2),
	})
}

func (s *Session) appendEnd() {
	var w uint8
	switch s.Winner {
	case "white":
		w = gamelog.SideWhite
	case "black":
		w = gamelog.SideBlack
	}
	eq := bg.Cubeless(&s.Board)
	s.LogEvents = append(s.LogEvents, gamelog.Event{
		Kind:        gamelog.KindEnd,
		Winner:      w,
		EquityMilli: gamelog.EquityMilli(eq),
		Points:      u8(s.Points),
		Cube:        u8(s.Board.CubeStake()),
		Owner:       gamelog.OwnerFromCube(s.Board.CubeOwner),
	})
}

func (s *Session) appendDouble(by bg.Color) {
	s.LogEvents = append(s.LogEvents, gamelog.Event{
		Kind:  gamelog.KindDouble,
		Side:  gamelog.SideFromColor(by),
		Cube:  u8(s.Board.CubeStake()),
		Owner: gamelog.OwnerFromCube(s.Board.CubeOwner),
	})
}

func (s *Session) appendTake(taker bg.Color) {
	s.LogEvents = append(s.LogEvents, gamelog.Event{
		Kind:  gamelog.KindTake,
		Side:  gamelog.SideFromColor(taker),
		Cube:  u8(s.Board.CubeStake()),
		Owner: gamelog.OwnerFromCube(s.Board.CubeOwner),
	})
}

func (s *Session) appendDrop(dropper bg.Color, points int) {
	s.LogEvents = append(s.LogEvents, gamelog.Event{
		Kind:   gamelog.KindDrop,
		Side:   gamelog.SideFromColor(dropper),
		Cube:   u8(s.Board.CubeStake()),
		Owner:  gamelog.OwnerFromCube(s.Board.CubeOwner),
		Points: u8(points),
	})
}

func (s *Session) appendNoDouble(by bg.Color) {
	s.LogEvents = append(s.LogEvents, gamelog.Event{
		Kind:  gamelog.KindNoDouble,
		Side:  gamelog.SideFromColor(by),
		Cube:  u8(s.Board.CubeStake()),
		Owner: gamelog.OwnerFromCube(s.Board.CubeOwner),
	})
}

func (s *Store) persist(sess *Session, status string) error {
	if s.db == nil {
		return nil
	}
	winner := uint8(0)
	if sess.Winner == "white" {
		winner = gamelog.SideWhite
	} else if sess.Winner == "black" {
		winner = gamelog.SideBlack
	}
	eq := bg.Cubeless(&sess.Board)
	if sess.MatchLength > 0 {
		sess.LogHeader.Flags |= gamelog.FlagMatch
	} else {
		sess.LogHeader.Flags &^= gamelog.FlagMatch
	}
	sess.LogHeader.MatchLength = u8(sess.MatchLength)
	sess.LogHeader.ScoreWhite = u8(sess.ScoreWhite)
	sess.LogHeader.ScoreBlack = u8(sess.ScoreBlack)
	if sess.Source == ImportSource {
		sess.LogHeader.HumanSide = 0
	} else {
		sess.LogHeader.HumanSide = gamelog.SideFromColor(sess.human())
	}
	var persistErr error
	if sess.AccountID != "" {
		persistErr = s.db.UpsertGameForAccount(sess.AccountID,
			sess.ID, sess.Created, sess.BotName, sess.LogHeader, sess.LogEvents, status, winner, eq, sess.Result, sess.Source)
	} else {
		persistErr = s.db.UpsertGame(
			sess.ID,
			sess.Created,
			sess.BotName,
			sess.LogHeader,
			sess.LogEvents,
			status,
			winner,
			eq,
			sess.Result,
			sess.Source,
		)
	}
	if persistErr != nil {
		log.Printf("persist game: game %s: %v", sess.ID, persistErr)
		return fmt.Errorf("%w: game %s: %v", ErrPersist, sess.ID, persistErr)
	}
	if sess.MatchLength > 0 {
		if err := s.persistMatch(sess, status); err != nil {
			return err
		}
	}
	// Starting a new game: drop other half-finished sessions from the history list
	if status == "playing" {
		var err error
		if sess.AccountID != "" {
			err = s.db.AbandonPlayingForAccount(sess.AccountID, sess.ID)
		} else {
			err = s.db.AbandonPlaying(sess.ID)
		}
		if err != nil {
			log.Printf("abandon playing: game %s: %v", sess.ID, err)
		}
	}
	return nil
}

func (s *Store) persistMatch(sess *Session, status string) error {
	row := db.MatchRecord{
		ID:         sess.ID,
		CreatedAt:  sess.Created.Unix(),
		BotName:    sess.BotName,
		BotLevel:   int(sess.Diff),
		Length:     sess.MatchLength,
		ScoreWhite: sess.ScoreWhite,
		ScoreBlack: sess.ScoreBlack,
		Status:     "playing",
	}
	if sess.MatchOver || status == "finished" {
		row.Status = "finished"
		now := time.Now().Unix()
		row.EndedAt = &now
		if sess.ScoreWhite >= sess.MatchLength {
			row.Winner = int(gamelog.SideWhite)
		} else if sess.ScoreBlack >= sess.MatchLength {
			row.Winner = int(gamelog.SideBlack)
		}
	}
	var matchErr error
	if sess.AccountID != "" {
		matchErr = s.db.UpsertMatchForAccount(sess.AccountID, row)
	} else {
		matchErr = s.db.UpsertMatch(row)
	}
	if matchErr != nil {
		log.Printf("persist match: game %s: %v", sess.ID, matchErr)
		return fmt.Errorf("%w: match %s: %v", ErrPersist, sess.ID, matchErr)
	}
	if err := s.db.LinkGameMatch(sess.ID, sess.ID, sess.GameNumber); err != nil {
		log.Printf("link match: game %s: %v", sess.ID, err)
		return fmt.Errorf("%w: match %s: %v", ErrPersist, sess.ID, err)
	}
	return nil
}

// ListHistory returns saved games for the history list.
// The second result is an opaque cursor for the next page, or "" when the page is the last.
func (s *Store) ListHistory(q db.HistoryQuery) ([]db.GameSummary, string, error) {
	if s.db == nil {
		return nil, "", nil
	}
	return s.db.ListGames(q)
}

func (s *Store) ListHistoryForAccount(accountID string, q db.HistoryQuery) ([]db.GameSummary, string, error) {
	q.AccountID = accountID
	return s.ListHistory(q)
}

// GetHistory returns one game with decoded move log.
func (s *Store) GetHistory(id string) (*db.GameDetail, error) {
	if s.db == nil {
		return nil, nil
	}
	return s.db.GetGame(id)
}

func (s *Store) GetHistoryForAccount(accountID, id string) (*db.GameDetail, error) {
	if s.db == nil {
		return nil, nil
	}
	return s.db.GetGameForAccount(accountID, id)
}

// ListHistoryDetails returns a filtered page of saved games with decoded logs.
func (s *Store) ListHistoryDetails(q db.HistoryQuery) ([]db.GameDetail, string, error) {
	if s.db == nil {
		return nil, "", nil
	}
	return s.db.ListGameDetails(q)
}

func (s *Store) ListHistoryDetailsForAccount(accountID string, q db.HistoryQuery) ([]db.GameDetail, string, error) {
	q.AccountID = accountID
	return s.ListHistoryDetails(q)
}
