package server

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"net/http"
	"regexp"
	"strings"

	"github.com/MaxEntz/kouak/internal/api"
	"github.com/MaxEntz/kouak/internal/game"
	"github.com/MaxEntz/kouak/internal/store"
)

const pbkdf2Iter = 210_000

var usernameRe = regexp.MustCompile(`^[a-zA-Z0-9_-]{3,16}$`)

func hashPassword(pw string, salt []byte) ([]byte, error) {
	return pbkdf2.Key(sha256.New, pw, salt, pbkdf2Iter, 32)
}

func hashToken(tok string) string {
	h := sha256.Sum256([]byte(tok))
	return hex.EncodeToString(h[:])
}

func newToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func (s *Server) authenticate(r *http.Request) (int64, error) {
	tok, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || tok == "" {
		return 0, errf(http.StatusUnauthorized, "non connecté")
	}
	var uid int64
	err := s.Store.Tx(r.Context(), func(tx *store.Tx) error {
		var err error
		uid, err = tx.SessionUser(hashToken(tok), s.Now())
		return err
	})
	if errors.Is(err, store.ErrNotFound) {
		return 0, errf(http.StatusUnauthorized, "session expirée, reconnecte-toi")
	}
	return uid, err
}

func (s *Server) handleRegister(r *http.Request) (any, error) {
	var req api.AuthRequest
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if !usernameRe.MatchString(req.Username) {
		return nil, badRequest("pseudo invalide (3-16 caractères: lettres, chiffres, _ ou -)")
	}
	if len(req.Password) < 6 || len(req.Password) > 128 {
		return nil, badRequest("mot de passe invalide (6 caractères minimum)")
	}
	salt := make([]byte, 16)
	rand.Read(salt)
	hash, err := hashPassword(req.Password, salt)
	if err != nil {
		return nil, err
	}
	now := s.Now()
	tok := newToken()
	var resp api.AuthResponse
	err = s.Store.Tx(r.Context(), func(tx *store.Tx) error {
		uid, err := tx.CreateUser(&store.User{
			Username: req.Username, PassHash: hash, PassSalt: salt,
			Plumes: game.StartPlumes, NestSlots: game.StartNestSize, Trophies: game.StartTrophies, CreatedAt: now,
		})
		if errors.Is(err, store.ErrUsernameTaken) {
			return errf(http.StatusConflict, "ce pseudo est déjà pris")
		}
		if err != nil {
			return err
		}
		slot := 0
		if err := tx.SaveKouak(newKouak(uid, game.StarterSpecies, false, &slot, now)); err != nil {
			return err
		}
		if err := tx.AddItem(uid, game.StartBooster, 1); err != nil {
			return err
		}
		if err := tx.AddItem(uid, "graines", game.StartGraines); err != nil {
			return err
		}
		u, err := tx.UserByID(uid)
		if err != nil {
			return err
		}
		if _, err := s.finish(tx, u, now, true); err != nil {
			return err
		}
		if err := tx.CreateSession(hashToken(tok), uid, now); err != nil {
			return err
		}
		if err := tx.AddEvent(uid, "join", req.Username+" a rejoint la mare !", now); err != nil {
			return err
		}
		resp.Profile, err = s.profile(tx, u, now)
		return err
	})
	if err != nil {
		return nil, err
	}
	resp.Token = tok
	return resp, nil
}

func (s *Server) handleLogin(r *http.Request) (any, error) {
	var req api.AuthRequest
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	bad := errf(http.StatusUnauthorized, "pseudo ou mot de passe incorrect")
	now := s.Now()
	tok := newToken()
	var resp api.AuthResponse
	err := s.Store.Tx(r.Context(), func(tx *store.Tx) error {
		u, err := tx.UserByName(req.Username)
		if errors.Is(err, store.ErrNotFound) {
			return bad
		}
		if err != nil {
			return err
		}
		h, err := hashPassword(req.Password, u.PassSalt)
		if err != nil {
			return err
		}
		if subtle.ConstantTimeCompare(h, u.PassHash) != 1 {
			return bad
		}
		if err := tx.CreateSession(hashToken(tok), u.ID, now); err != nil {
			return err
		}
		resp.Profile, err = s.profile(tx, u, now)
		return err
	})
	if err != nil {
		return nil, err
	}
	resp.Token = tok
	return resp, nil
}

func (s *Server) handleLogout(r *http.Request, uid int64) (any, error) {
	tok := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	return map[string]bool{"ok": true}, s.Store.Tx(r.Context(), func(tx *store.Tx) error {
		return tx.DeleteSession(hashToken(tok))
	})
}
