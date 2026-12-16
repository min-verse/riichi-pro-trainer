// Package server is the HTTP API: read-only content (lessons, glossary,
// questions) and freshly generated drills, all as JSON.
//
// Go note: the standard library's net/http is enough here. Since Go 1.22 the
// ServeMux understands methods and path wildcards ("GET /api/lessons/{id}"),
// so no router framework is needed.
package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"riichi-pro-trainer/api/auth"
	"riichi-pro-trainer/api/content"
	"riichi-pro-trainer/api/store"
)

// Server holds the content, loaded once at start-up. The maps and slices are
// never written after New returns, so handlers (which Go runs on many
// goroutines at once) can read them without locks.
type Server struct {
	lessons   []content.Lesson
	lessonBy  map[string]content.Lesson
	questions []content.Question
	questBy   map[string]content.Question
	glossary  []content.Term
	zodiac    *content.Zodiac

	// Optional server-side progress (see progress.go). nil means "off".
	progress store.Store
	auth     auth.Authenticator
}

// New loads and validates every content file under dataDir. It fails if any
// file has an unknown field (the loader is strict), so a bad file stops the
// server at start-up instead of failing on a request.
func New(dataDir string) (*Server, error) {
	s := &Server{lessonBy: map[string]content.Lesson{}, questBy: map[string]content.Question{}}
	var err error
	if s.lessons, err = content.LoadLessons(dataDir + "/lessons"); err != nil {
		return nil, err
	}
	if s.questions, err = content.LoadQuestions(dataDir + "/questions"); err != nil {
		return nil, err
	}
	if s.glossary, err = content.LoadGlossary(dataDir + "/glossary.json"); err != nil {
		return nil, err
	}
	if s.zodiac, err = content.LoadZodiac(dataDir + "/zodiac/yaku-zodiac.json"); err != nil {
		return nil, err
	}
	sort.SliceStable(s.lessons, func(i, j int) bool { return s.lessons[i].Order < s.lessons[j].Order })
	for _, l := range s.lessons {
		s.lessonBy[l.ID] = l
	}
	for _, q := range s.questions {
		if _, dup := s.questBy[q.ID]; dup {
			return nil, fmt.Errorf("duplicate question id %q", q.ID)
		}
		s.questBy[q.ID] = q
	}
	return s, nil
}

// Handler returns the routes wrapped in logging.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", s.health)
	mux.HandleFunc("GET /api/lessons", s.listLessons)
	mux.HandleFunc("GET /api/lessons/{id}", s.getLesson)
	mux.HandleFunc("GET /api/glossary", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, http.StatusOK, s.glossary) })
	mux.HandleFunc("GET /api/questions", s.listQuestions)
	mux.HandleFunc("GET /api/questions/{id}", s.getQuestion)
	mux.HandleFunc("GET /api/drills/hand", s.handDrill)
	mux.HandleFunc("GET /api/drills/game-state", s.gameStateDrill)
	mux.HandleFunc("GET /api/drills/waits", s.waitDrill)
	mux.HandleFunc("GET /api/drills/table", s.tableDrill)
	mux.HandleFunc("GET /api/scoring-table", s.scoringTable)
	mux.HandleFunc("GET /api/yaku", s.yakuList)
	mux.HandleFunc("GET /api/zodiac/sun-sign", s.sunSign)
	mux.HandleFunc("POST /api/zodiac/chart", s.chart)
	mux.HandleFunc("GET /api/progress", s.withUser(s.getProgress))
	mux.HandleFunc("PUT /api/progress", s.withUser(s.putProgress))
	mux.HandleFunc("DELETE /api/progress", s.withUser(s.deleteProgress))
	return logRequests(mux)
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/zodiac/") {
			next.ServeHTTP(w, r) // birth data: these routes log nothing
			return
		}
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %v", r.Method, r.URL.RequestURI(), time.Since(start).Round(time.Microsecond))
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("encode: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "lessons": len(s.lessons),
		"questions": len(s.questions), "glossary_terms": len(s.glossary), "progress": s.progressInfo()})
}

type lessonSummary struct {
	ID           string  `json:"id"`
	Topic        string  `json:"topic"`
	Title        string  `json:"title"`
	Order        int     `json:"order"`
	UnlocksAfter *string `json:"unlocks_after"`
	NeedsReview  bool    `json:"needs_review"`
}

func (s *Server) listLessons(w http.ResponseWriter, r *http.Request) {
	out := make([]lessonSummary, 0, len(s.lessons))
	for _, l := range s.lessons {
		out = append(out, lessonSummary{l.ID, l.Topic, l.Title, l.Order, l.UnlocksAfter, l.NeedsReview})
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) getLesson(w http.ResponseWriter, r *http.Request) {
	l, ok := s.lessonBy[r.PathValue("id")]
	if !ok {
		writeError(w, http.StatusNotFound, "no such lesson")
		return
	}
	writeJSON(w, http.StatusOK, l)
}

// listQuestions: ?topic=train.t1 returns every question whose topic equals
// or starts below it ("train.t1" matches "train.t1.simple").
func (s *Server) listQuestions(w http.ResponseWriter, r *http.Request) {
	topic := r.URL.Query().Get("topic")
	out := []content.Question{}
	for _, q := range s.questions {
		if topic == "" || q.Topic == topic || strings.HasPrefix(q.Topic, topic+".") {
			out = append(out, q)
		}
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) getQuestion(w http.ResponseWriter, r *http.Request) {
	q, ok := s.questBy[r.PathValue("id")]
	if !ok {
		writeError(w, http.StatusNotFound, "no such question")
		return
	}
	writeJSON(w, http.StatusOK, q)
}

var errBadSeed = errors.New("seed must be a non-negative integer")

// seedParam reads ?seed=N, or picks one from the clock. The chosen seed is
// returned in the response so a drill can be replayed.
func seedParam(r *http.Request) (uint64, error) {
	v := r.URL.Query().Get("seed")
	if v == "" {
		return uint64(time.Now().UnixNano()), nil
	}
	n, err := strconv.ParseUint(v, 10, 64)
	if err != nil {
		return 0, errBadSeed
	}
	return n, nil
}
