// Package server implements the kouak-server HTTP JSON API.
// The server is the only authority on game state: clients never send
// computed values, only intents (open this booster, feed this kouak...).
package server

import (
	crand "crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"log/slog"
	"math/rand/v2"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/MaxEntz/kouak/internal/api"
	"github.com/MaxEntz/kouak/internal/store"
)

// BuildVersion is set at link time (-ldflags "-X ...server.BuildVersion=v1.2.3").
var BuildVersion = "dev"

// Server holds dependencies. Now and NewRNG are swappable for tests.
type Server struct {
	Store  *store.Store
	Log    *slog.Logger
	Motd   string
	Now    func() time.Time
	NewRNG func() *rand.Rand

	limiter *limiter
}

// New creates a server with production defaults.
func New(st *store.Store, log *slog.Logger) *Server {
	return &Server{
		Store: st,
		Log:   log,
		Now:   func() time.Time { return time.Now().UTC() },
		NewRNG: func() *rand.Rand {
			var seed [32]byte
			crand.Read(seed[:])
			return rand.New(rand.NewChaCha8(seed))
		},
		limiter: newLimiter(20, time.Minute),
	}
}

// Handler returns the HTTP routes.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })
	mux.HandleFunc("GET /api/v1/version", s.public(s.handleVersion))
	mux.HandleFunc("POST /api/v1/auth/register", s.limited(s.public(s.handleRegister)))
	mux.HandleFunc("POST /api/v1/auth/login", s.limited(s.public(s.handleLogin)))
	mux.HandleFunc("POST /api/v1/auth/logout", s.authed(s.handleLogout))

	mux.HandleFunc("GET /api/v1/me", s.authed(s.handleProfile))
	mux.HandleFunc("POST /api/v1/daily", s.authed(s.handleDaily))

	mux.HandleFunc("GET /api/v1/collection", s.authed(s.handleCollection))
	mux.HandleFunc("GET /api/v1/nest", s.authed(s.handleNest))
	mux.HandleFunc("POST /api/v1/nest/assign", s.authed(s.handleAssign))
	mux.HandleFunc("POST /api/v1/nest/collect", s.authed(s.handleCollect))
	mux.HandleFunc("POST /api/v1/kouaks/{species}/feed", s.authed(s.handleFeed))
	mux.HandleFunc("POST /api/v1/kouaks/{species}/pet", s.authed(s.handlePet))
	mux.HandleFunc("POST /api/v1/kouaks/{species}/rename", s.authed(s.handleRename))

	mux.HandleFunc("POST /api/v1/shop/buy", s.authed(s.handleBuy))
	mux.HandleFunc("POST /api/v1/boosters/open", s.authed(s.handleOpen))

	mux.HandleFunc("GET /api/v1/leaderboard", s.authed(s.handleLeaderboard))
	mux.HandleFunc("GET /api/v1/feed", s.authed(s.handleFeedEvents))
	mux.HandleFunc("GET /api/v1/players/{name}", s.authed(s.handlePlayer))
	mux.HandleFunc("POST /api/v1/players/{name}/coucou", s.authed(s.handleCoucou))
	mux.HandleFunc("POST /api/v1/duels", s.authed(s.handleDuel))
	mux.HandleFunc("GET /api/v1/duels", s.authed(s.handleDuels))
	return s.logRequests(mux)
}

// httpError carries a status code and a French, user-facing message.
type httpError struct {
	status int
	msg    string
}

func (e *httpError) Error() string { return e.msg }

func errf(status int, msg string) error { return &httpError{status, msg} }

func badRequest(msg string) error { return errf(http.StatusBadRequest, msg) }

type publicHandler func(r *http.Request) (any, error)
type authedHandler func(r *http.Request, uid int64) (any, error)

func (s *Server) public(h publicHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		v, err := h(r)
		s.reply(w, v, err)
	}
}

func (s *Server) authed(h authedHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uid, err := s.authenticate(r)
		if err != nil {
			s.reply(w, nil, err)
			return
		}
		v, err := h(r, uid)
		s.reply(w, v, err)
	}
}

func (s *Server) reply(w http.ResponseWriter, v any, err error) {
	w.Header().Set("Content-Type", "application/json")
	if err != nil {
		var he *httpError
		if errors.As(err, &he) {
			w.WriteHeader(he.status)
			json.NewEncoder(w).Encode(api.Error{Error: he.msg})
			return
		}
		s.Log.Error("internal error", "err", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(api.Error{Error: "erreur interne du serveur"})
		return
	}
	json.NewEncoder(w).Encode(v)
}

// decode reads a JSON body (max 64 KiB).
func decode(r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(nil, r.Body, 64<<10)
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		return badRequest("requête invalide")
	}
	return nil
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(c int) { w.status = c; w.ResponseWriter.WriteHeader(c) }

func (s *Server) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: 200}
		next.ServeHTTP(sw, r)
		s.Log.Info("req", "method", r.Method, "path", r.URL.Path, "status", sw.status, "dur", time.Since(start).Round(time.Millisecond))
	})
}

// limiter is a tiny fixed-window rate limiter keyed by client IP,
// used on auth endpoints to slow down password guessing.
type limiter struct {
	mu     sync.Mutex
	max    int
	window time.Duration
	hits   map[string]*window
}

type window struct {
	start time.Time
	n     int
}

func newLimiter(max int, w time.Duration) *limiter {
	return &limiter{max: max, window: w, hits: map[string]*window{}}
}

func (l *limiter) allow(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.hits) > 10000 { // crude memory bound
		l.hits = map[string]*window{}
	}
	w, ok := l.hits[key]
	if !ok || now.Sub(w.start) > l.window {
		l.hits[key] = &window{start: now, n: 1}
		return true
	}
	w.n++
	return w.n <= l.max
}

func (s *Server) limited(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			ip = r.RemoteAddr
		}
		if s.limiter != nil && !s.limiter.allow(ip, time.Now()) {
			s.reply(w, nil, errf(http.StatusTooManyRequests, "trop de tentatives, réessaie dans une minute"))
			return
		}
		next(w, r)
	}
}

func (s *Server) handleVersion(r *http.Request) (any, error) {
	return api.VersionResponse{API: api.Version, Server: BuildVersion, Motd: s.Motd}, nil
}

// seedFrom is used by tests to build deterministic generators.
func seedFrom(n uint64) [32]byte {
	var b [32]byte
	binary.LittleEndian.PutUint64(b[:], n)
	return b
}
