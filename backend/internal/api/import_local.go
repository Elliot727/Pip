package api

import (
	"errors"
	"net/http"
	"time"

	"github.com/Elliot727/pip-backend/internal/db"
)

type localImportResponse struct {
	AlreadyImported bool  `json:"alreadyImported"`
	Games           int   `json:"games"`
	Matches         int   `json:"matches"`
	RatingHistory   int   `json:"ratingHistory"`
	QuizAttempts    int   `json:"quizAttempts"`
	ClaimedAt       int64 `json:"claimedAt"`
}

// importLocal attaches this database's pre-account local games, matches,
// rating history, and quiz attempts to the signed-in account. It does not
// change online rating or league points. Unsigned play is unchanged.
func (s *Server) importLocal(w http.ResponseWriter, r *http.Request) {
	acct, err := s.accountFromRequest(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, "not signed in")
		return
	}
	database := s.database()
	if database == nil {
		writeErr(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	row, err := database.ClaimPreaccountLocal(acct.ID, time.Now())
	if errors.Is(err, db.ErrLocalImportTaken) {
		writeErr(w, http.StatusConflict, "local history already linked to another account")
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "could not import local history")
		return
	}
	writeJSON(w, http.StatusOK, localImportResponse{
		AlreadyImported: row.AlreadyImported,
		Games:           row.Games,
		Matches:         row.Matches,
		RatingHistory:   row.RatingHistory,
		QuizAttempts:    row.QuizAttempts,
		ClaimedAt:       row.ClaimedAt,
	})
}
