package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
)

const importMaxBytes = 1 << 20

func (s *Server) importXG(w http.ResponseWriter, r *http.Request) {
	acct, ok := s.signedInAccount(w, r)
	if !ok {
		return
	}
	text, err := readImportBody(r)
	if err != nil {
		if bodyTooLarge(err) {
			writeBodyTooLarge(w)
			return
		}
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if !runHeavy(w, r, "import") {
		return
	}
	defer releaseHeavy()
	detail, err := s.Store.ImportXGForAccount(acct.ID, text)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

func (s *Server) importMAT(w http.ResponseWriter, r *http.Request) {
	acct, ok := s.signedInAccount(w, r)
	if !ok {
		return
	}
	text, err := readImportBody(r)
	if err != nil {
		if bodyTooLarge(err) {
			writeBodyTooLarge(w)
			return
		}
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if !runHeavy(w, r, "import") {
		return
	}
	defer releaseHeavy()
	games, err := s.Store.ImportMATForAccount(acct.ID, text)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"games": games})
}

func readImportBody(r *http.Request) (string, error) {
	ct := r.Header.Get("Content-Type")
	if strings.HasPrefix(ct, "multipart/") {
		if err := r.ParseMultipartForm(importMaxBytes); err != nil {
			return "", err
		}
		for _, name := range []string{"file", "mat", "xg"} {
			f, _, err := r.FormFile(name)
			if err != nil {
				continue
			}
			defer f.Close()
			b, err := io.ReadAll(f)
			if err != nil {
				return "", err
			}
			return string(b), nil
		}
		return "", errors.New("missing file")
	}
	b, err := io.ReadAll(r.Body)
	if err != nil {
		return "", err
	}
	if strings.Contains(ct, "application/json") {
		var body struct {
			Text string `json:"text"`
		}
		if json.Unmarshal(b, &body) == nil && strings.TrimSpace(body.Text) != "" {
			return body.Text, nil
		}
	}
	return string(b), nil
}
