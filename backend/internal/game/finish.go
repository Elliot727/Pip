package game

import (
	"errors"
	"fmt"
	"log"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/gamelog"
	"github.com/Elliot727/pip-backend/internal/rating"
)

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
// A match row is written at start and updated at end; the game row is still
// the last game only (PIP-45 saves every game). Glicko-2 waits for the match
// and then applies every game as one rating period.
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
	playerID := rating.HumanID
	if sess.AccountID != "" {
		acct, err := s.db.GetAccount(sess.AccountID)
		if err != nil {
			log.Printf("account rating: game %s: %v", sess.ID, err)
			return
		}
		playerID, err = s.db.EnsureAccountPlayer(sess.AccountID, acct.Handle)
		if err != nil {
			log.Printf("account rating: game %s: %v", sess.ID, err)
			return
		}
	}
	whiteID, blackID := playerID, botID
	if sess.human() == bg.Black {
		whiteID, blackID = botID, playerID
	}
	// Snapshot human rating before for delta display
	before, _ := s.db.GetRating(playerID)
	if err := rating.ApplyPeriod(s.db, whiteID, blackID, winners, "human", true); err != nil {
		log.Printf("apply match: game %s player %s: %v", sess.ID, playerID, err)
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
	history := db.RatingHistory{
		AccountID:  sess.AccountID,
		GameID:     sess.ID,
		GameNumber: sess.GameNumber,
		Bot:        sess.Diff.String(),
		Result:     ratingHistoryResult(sess),
		Rating:     after.Rating,
		RD:         after.RD,
	}
	if err := s.db.AppendRatingHistory(history); err != nil {
		log.Printf("append rating history: game %s player %s: %v", sess.ID, playerID, err)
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

func (s *Store) RatingsForAccount(accountID string) (*db.RatingSummary, error) {
	if s.db == nil {
		return &db.RatingSummary{}, nil
	}
	return s.db.ListRatingsForAccount(accountID)
}

// HumanRatingHistory returns the human rating after each finished game, oldest first.
func (s *Store) HumanRatingHistory(limit int) ([]db.RatingHistory, error) {
	if s.db == nil {
		return []db.RatingHistory{}, nil
	}
	return s.db.ListHumanRatingHistory(limit)
}

func (s *Store) HumanRatingHistoryForAccount(accountID string, limit int) ([]db.RatingHistory, error) {
	if s.db == nil {
		return []db.RatingHistory{}, nil
	}
	return s.db.ListHumanRatingHistoryForAccount(accountID, limit)
}
