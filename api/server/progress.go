package server

import (
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"time"

	"riichi-pro-trainer/api/auth"
	"riichi-pro-trainer/api/store"
)

// UseProgress turns on server-side progress. Both arguments come from main:
// a Store (where it is kept) and an Authenticator (whose it is). Call it
// before Handler. Without it the /api/progress routes answer 404 and the web
// app keeps progress in the browser, as before.
func (s *Server) UseProgress(st store.Store, a auth.Authenticator) {
	s.progress, s.auth = st, a
}

// storeTimeout bounds one store call, so a slow database cannot hold a request open.
const storeTimeout = 3 * time.Second

// progressInfo is what /api/health reports, so the web app can choose its store.
func (s *Server) progressInfo() map[string]string {
	if s.progress == nil {
		return map[string]string{"store": "off"}
	}
	return map[string]string{"store": s.progress.Kind(), "auth": s.auth.Kind()}
}

// withUser runs next for an identified caller and handles the "off" and
// "unauthenticated" cases in one place.
func (s *Server) withUser(next func(ctx context.Context, w http.ResponseWriter, r *http.Request, u store.UserID)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.progress == nil {
			writeError(w, http.StatusNotFound, "progress storage is off on this server")
			return
		}
		u, err := s.auth.UserFromRequest(r)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "missing or invalid "+auth.ClientIDHeader)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), storeTimeout)
		defer cancel()
		next(ctx, w, r, u)
	}
}

func (s *Server) storeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "no progress saved yet")
	case errors.Is(err, store.ErrInvalid):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, store.ErrFull):
		writeError(w, http.StatusInsufficientStorage, "the progress store is full")
	default:
		// Do not leak internals to the client; the log has the detail.
		log.Printf("progress store: %v", err)
		writeError(w, http.StatusBadGateway, "the progress store is unavailable")
	}
}

func (s *Server) getProgress(ctx context.Context, w http.ResponseWriter, _ *http.Request, u store.UserID) {
	p, err := s.progress.Load(ctx, u)
	if errors.Is(err, store.ErrNotFound) {
		// 204, not 404: "nothing saved yet" is normal for a new learner, and a
		// 404 would show up as a red error in the browser's console.
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if err != nil {
		s.storeError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(p)
}

func (s *Server) putProgress(ctx context.Context, w http.ResponseWriter, r *http.Request, u store.UserID) {
	// MaxBytesReader stops reading past the limit, so a huge body cannot use up memory.
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, store.MaxProgressBytes))
	if err != nil {
		writeError(w, http.StatusRequestEntityTooLarge, "progress is too large")
		return
	}
	if err := s.progress.Save(ctx, u, body); err != nil {
		s.storeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) deleteProgress(ctx context.Context, w http.ResponseWriter, _ *http.Request, u store.UserID) {
	if err := s.progress.Delete(ctx, u); err != nil {
		s.storeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
