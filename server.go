package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

// Server is the HTTP API around a Store.
type Server struct {
	store *Store
	base  string // public address used to build short URLs, e.g. http://localhost:8080
}

type linkView struct {
	Link
	Short string `json:"short_url"`
}

func (s *Server) view(l Link) linkView {
	return linkView{Link: l, Short: strings.TrimRight(s.base, "/") + "/" + l.Code}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /api/links", s.create)
	mux.HandleFunc("GET /api/links", s.list)
	mux.HandleFunc("GET /api/links/{code}", s.stats)
	mux.HandleFunc("DELETE /api/links/{code}", s.remove)
	mux.HandleFunc("GET /{code}", s.redirect)
	return mux
}

func (s *Server) create(w http.ResponseWriter, r *http.Request) {
	var body struct {
		URL  string `json:"url"`
		Code string `json:"code"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "send JSON like {\"url\": \"https://example.com\"}")
		return
	}
	link, created, err := s.store.Create(body.URL, body.Code)
	switch {
	case errors.Is(err, ErrBadURL), errors.Is(err, ErrBadCode):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrCodeTaken):
		writeError(w, http.StatusConflict, err.Error())
	case err != nil:
		writeError(w, http.StatusInternalServerError, "could not save the link")
	case created:
		writeJSON(w, http.StatusCreated, s.view(link))
	default:
		writeJSON(w, http.StatusOK, s.view(link))
	}
}

func (s *Server) list(w http.ResponseWriter, r *http.Request) {
	views := []linkView{}
	for _, l := range s.store.List() {
		views = append(views, s.view(l))
	}
	writeJSON(w, http.StatusOK, views)
}

func (s *Server) stats(w http.ResponseWriter, r *http.Request) {
	l, err := s.store.Get(r.PathValue("code"))
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.view(l))
}

func (s *Server) remove(w http.ResponseWriter, r *http.Request) {
	if err := s.store.Delete(r.PathValue("code")); err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) redirect(w http.ResponseWriter, r *http.Request) {
	target, err := s.store.Visit(r.PathValue("code"))
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	// A failed save still redirects: the visitor shouldn't pay for a missed count.
	http.Redirect(w, r, target, http.StatusFound)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
