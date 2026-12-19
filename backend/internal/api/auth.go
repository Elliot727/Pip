package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/Elliot727/pip-backend/internal/auth"
	"github.com/Elliot727/pip-backend/internal/db"
)

type signupReq struct {
	Handle   string `json:"handle"`
	Password string `json:"password"`
	Email    string `json:"email"`
}

type signinReq struct {
	Handle   string `json:"handle"`
	Password string `json:"password"`
}

type accountJSON struct {
	ID        string `json:"id"`
	Handle    string `json:"handle"`
	CreatedAt int64  `json:"createdAt"`
}

type accountResponse struct {
	Account accountJSON `json:"account"`
}

func publicAccount(a *db.Account) accountJSON {
	return accountJSON{ID: a.ID, Handle: a.Handle, CreatedAt: a.CreatedAt}
}

func (s *Server) database() *db.DB {
	if s == nil || s.Store == nil {
		return nil
	}
	return s.Store.Database()
}

func (s *Server) signup(w http.ResponseWriter, r *http.Request) {
	database := s.database()
	if database == nil {
		writeErr(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	var req signupReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeDecodeErr(w, err)
		return
	}
	handle := strings.TrimSpace(req.Handle)
	if err := db.ValidateHandle(handle); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if len(req.Password) < auth.MinPasswordLen {
		writeErr(w, http.StatusBadRequest, "password must be at least 10 characters")
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	acct, err := database.CreateAccount(handle, strings.TrimSpace(req.Email), hash, time.Now())
	if errors.Is(err, db.ErrHandleTaken) {
		writeErr(w, http.StatusConflict, "handle taken")
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "could not create account")
		return
	}
	if err := issueSession(w, r, database, acct.ID); err != nil {
		writeErr(w, http.StatusInternalServerError, "could not create session")
		return
	}
	writeJSON(w, http.StatusCreated, accountResponse{Account: publicAccount(acct)})
}

func (s *Server) signin(w http.ResponseWriter, r *http.Request) {
	database := s.database()
	if database == nil {
		writeErr(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	var req signinReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeDecodeErr(w, err)
		return
	}
	acct, err := database.GetAccountByHandle(req.Handle)
	if err != nil || acct.Status != db.AccountStatusActive || !auth.VerifyPassword(acct.PasswordHash, req.Password) {
		writeErr(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	if err := issueSession(w, r, database, acct.ID); err != nil {
		writeErr(w, http.StatusInternalServerError, "could not create session")
		return
	}
	writeJSON(w, http.StatusOK, accountResponse{Account: publicAccount(acct)})
}

func (s *Server) signout(w http.ResponseWriter, r *http.Request) {
	database := s.database()
	if token, ok := auth.CookieToken(r); ok && database != nil {
		_ = database.DeleteSession(auth.HashToken(token))
	}
	auth.ClearSessionCookie(w, r)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	acct, err := s.accountFromRequest(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, "not signed in")
		return
	}
	writeJSON(w, http.StatusOK, accountResponse{Account: publicAccount(acct)})
}

func (s *Server) accountFromRequest(r *http.Request) (*db.Account, error) {
	database := s.database()
	if database == nil {
		return nil, db.ErrSessionNotFound
	}
	token, ok := auth.CookieToken(r)
	if !ok {
		return nil, db.ErrSessionNotFound
	}
	sess, err := database.GetSession(auth.HashToken(token))
	if err != nil {
		return nil, err
	}
	now := time.Now()
	if sess.ExpiresAt <= now.Unix() {
		_ = database.DeleteSession(sess.TokenHash)
		return nil, db.ErrSessionNotFound
	}
	acct, err := database.GetAccount(sess.AccountID)
	if err != nil {
		return nil, err
	}
	if acct.Status != db.AccountStatusActive {
		return nil, db.ErrSessionNotFound
	}
	_ = database.TouchSession(sess.TokenHash, now)
	return acct, nil
}

func (s *Server) signedInAccount(w http.ResponseWriter, r *http.Request) (*db.Account, bool) {
	a, err := s.accountFromRequest(r)
	if err != nil {
		if s != nil && !s.RequireAuth {
			return &db.Account{}, true
		}
		writeErr(w, http.StatusUnauthorized, "sign in required")
		return nil, false
	}
	return a, true
}

func issueSession(w http.ResponseWriter, r *http.Request, database *db.DB, accountID string) error {
	plain, hash, err := auth.NewToken()
	if err != nil {
		return err
	}
	now := time.Now()
	expires := now.Add(auth.SessionTTL)
	if err := database.CreateSession(db.Session{
		TokenHash: hash,
		AccountID: accountID,
		CreatedAt: now.Unix(),
		ExpiresAt: expires.Unix(),
		LastSeen:  now.Unix(),
	}); err != nil {
		return err
	}
	auth.SetSessionCookie(w, r, plain, expires)
	return nil
}
