package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/Elliot727/pip-backend/internal/db"
)

type onlineJSON struct {
	Rating      *float64 `json:"rating"`
	LeagueTier  *string  `json:"leagueTier"`
	GamesPlayed int      `json:"gamesPlayed"`
}

type profileJSON struct {
	Handle   string     `json:"handle"`
	JoinedAt int64      `json:"joinedAt"`
	Country  *string    `json:"country,omitempty"`
	AvatarID string     `json:"avatarId"`
	Online   onlineJSON `json:"online"`
}

type patchProfileReq struct {
	Handle   *string `json:"handle"`
	Country  *string `json:"country"`
	AvatarID *string `json:"avatarId"`
}

func publicProfile(a *db.Account) profileJSON {
	out := profileJSON{
		Handle:   a.Handle,
		JoinedAt: a.CreatedAt,
		AvatarID: a.AvatarID,
		Online: onlineJSON{
			Rating:      nil,
			LeagueTier:  nil,
			GamesPlayed: 0,
		},
	}
	if a.AvatarID == "" {
		out.AvatarID = db.DefaultAvatarID
	}
	if a.Country != "" {
		c := a.Country
		out.Country = &c
	}
	return out
}

func (s *Server) profileMe(w http.ResponseWriter, r *http.Request) {
	acct, err := s.accountFromRequest(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, "not signed in")
		return
	}
	writeJSON(w, http.StatusOK, publicProfile(acct))
}

func (s *Server) patchProfileMe(w http.ResponseWriter, r *http.Request) {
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
	var req patchProfileReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeDecodeErr(w, err)
		return
	}
	updated, err := database.UpdateProfile(acct.ID, db.ProfileUpdate{
		Handle:   req.Handle,
		Country:  req.Country,
		AvatarID: req.AvatarID,
	}, time.Now())
	if err != nil {
		writeProfileErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, publicProfile(updated))
}

func (s *Server) profileByHandle(w http.ResponseWriter, r *http.Request) {
	database := s.database()
	if database == nil {
		writeErr(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	handle := r.PathValue("handle")
	acct, err := database.GetAccountByHandle(handle)
	if err != nil || acct.Status != db.AccountStatusActive {
		writeErr(w, http.StatusNotFound, "profile not found")
		return
	}
	writeJSON(w, http.StatusOK, publicProfile(acct))
}

func writeProfileErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, db.ErrHandleInvalid), errors.Is(err, db.ErrHandleReserved),
		errors.Is(err, db.ErrHandleCooldown), errors.Is(err, db.ErrCountryInvalid),
		errors.Is(err, db.ErrAvatarInvalid):
		writeErr(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, db.ErrHandleTaken):
		writeErr(w, http.StatusConflict, "handle taken")
	case errors.Is(err, db.ErrAccountNotFound):
		writeErr(w, http.StatusNotFound, "profile not found")
	default:
		writeErr(w, http.StatusInternalServerError, "could not update profile")
	}
}
