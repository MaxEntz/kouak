package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strings"

	"github.com/MaxEntz/kouak/internal/api"
	"github.com/MaxEntz/kouak/internal/game"
	"github.com/MaxEntz/kouak/internal/store"
)

func (s *Server) handleLeaderboard(r *http.Request, uid int64) (any, error) {
	by := r.URL.Query().Get("by")
	if by == "" {
		by = api.BoardScore
	}
	switch by {
	case api.BoardScore, api.BoardCollection, api.BoardTrophies, api.BoardStreak:
	default:
		return nil, badRequest("classement inconnu")
	}
	resp := api.LeaderboardResponse{By: by, Entries: []api.LeaderboardEntry{}}
	err := s.Store.Tx(r.Context(), func(tx *store.Tx) error {
		rows, err := tx.Leaderboard(by, 50)
		if err != nil {
			return err
		}
		for i, row := range rows {
			resp.Entries = append(resp.Entries, api.LeaderboardEntry{Rank: i + 1, Username: row.Username, Value: row.Value, Champion: row.Champion})
		}
		u, err := tx.UserByID(uid)
		if err != nil {
			return err
		}
		rank, v, err := tx.Rank(by, uid)
		if err != nil {
			return err
		}
		resp.Me = &api.LeaderboardEntry{Rank: rank, Username: u.Username, Value: v, Champion: u.Champion}
		return nil
	})
	return resp, err
}

func (s *Server) handleFeedEvents(r *http.Request, uid int64) (any, error) {
	resp := api.FeedResponse{Events: []api.Event{}}
	err := s.Store.Tx(r.Context(), func(tx *store.Tx) error {
		evs, err := tx.Events(50)
		for _, e := range evs {
			resp.Events = append(resp.Events, api.Event{At: e.At, Kind: e.Kind, Username: e.Username, Message: e.Message})
		}
		return err
	})
	return resp, err
}

func (s *Server) loadPlayer(tx *store.Tx, name string) (*store.User, error) {
	u, err := tx.UserByName(name)
	if errors.Is(err, store.ErrNotFound) {
		return nil, errf(http.StatusNotFound, "joueur introuvable")
	}
	return u, err
}

func (s *Server) handlePlayer(r *http.Request, uid int64) (any, error) {
	now := s.Now()
	var resp api.PlayerView
	err := s.Store.Tx(r.Context(), func(tx *store.Tx) error {
		u, err := s.loadPlayer(tx, r.PathValue("name"))
		if err != nil {
			return err
		}
		nest, err := tx.Kouaks(u.ID, true)
		if err != nil {
			return err
		}
		resp = api.PlayerView{Username: u.Username, Score: u.Score, Trophies: u.Trophies, Unique: u.Unique,
			Streak: u.Streak, CreatedAt: u.CreatedAt, Nest: []api.Kouak{}}
		for _, k := range nest {
			settle(k, now) // view only: not saved
			resp.Nest = append(resp.Nest, toAPI(k))
		}
		done, err := tx.HasCoucou(uid, u.ID, now.Format("2006-01-02"))
		resp.CanCoucou = u.ID != uid && !done
		return err
	})
	return resp, err
}

func (s *Server) handleCoucou(r *http.Request, uid int64) (any, error) {
	now := s.Now()
	var resp api.CoucouResponse
	err := s.Store.Tx(r.Context(), func(tx *store.Tx) error {
		target, err := s.loadPlayer(tx, r.PathValue("name"))
		if err != nil {
			return err
		}
		if target.ID == uid {
			return badRequest("tu ne peux pas te faire coucou à toi-même")
		}
		ok, err := tx.Coucou(uid, target.ID, now.Format("2006-01-02"))
		if err != nil {
			return err
		}
		if !ok {
			return errf(http.StatusConflict, "tu as déjà fait coucou à "+target.Username+" aujourd'hui")
		}
		nest, err := tx.Kouaks(target.ID, true)
		if err != nil {
			return err
		}
		for _, k := range nest {
			settle(k, now)
			k.Happiness = math.Min(100, k.Happiness+game.CoucouHappiness)
			if err := tx.SaveKouak(k); err != nil {
				return err
			}
		}
		u, err := tx.UserByID(uid)
		if err != nil {
			return err
		}
		u.Plumes += game.CoucouReward
		if err := tx.IncStat(uid, game.StatCoucous, 1); err != nil {
			return err
		}
		resp.Unlocked, err = s.finish(tx, u, now, false)
		if err != nil {
			return err
		}
		resp.Gained, resp.Plumes = game.CoucouReward, u.Plumes
		resp.Message = fmt.Sprintf("Tu as fait coucou aux kouaks de %s, ils sont tout contents !", target.Username)
		return nil
	})
	return resp, err
}

// bestFighter picks the strongest kouak, preferring the nest.
func bestFighter(ks []*store.Kouak) *store.Kouak {
	var best *store.Kouak
	bestP := -1.0
	for _, inNest := range []bool{true, false} {
		for _, k := range ks {
			if (k.NestSlot != nil) != inNest {
				continue
			}
			if p := fighterOf(k).Power(); p > bestP {
				best, bestP = k, p
			}
		}
		if best != nil {
			return best
		}
	}
	return best
}

func apiFighter(k *store.Kouak) api.Fighter {
	f := fighterOf(k)
	return api.Fighter{Species: k.Species, Level: k.Level, Shiny: k.Shiny, Mood: string(f.Mood), Power: round1(f.Power())}
}

func (s *Server) handleDuel(r *http.Request, uid int64) (any, error) {
	var req api.DuelRequest
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	now := s.Now()
	rng := s.NewRNG()
	var resp api.DuelResponse
	err := s.Store.Tx(r.Context(), func(tx *store.Tx) error {
		u, err := tx.UserByID(uid)
		if err != nil {
			return err
		}
		def, err := s.loadPlayer(tx, req.Opponent)
		if err != nil {
			return err
		}
		if def.ID == uid {
			return badRequest("tu ne peux pas te battre contre toi-même")
		}
		n, err := tx.DuelsSince(uid, startOfDay(now))
		if err != nil {
			return err
		}
		if n >= game.DuelsPerDay {
			return errf(http.StatusTooManyRequests, "tes kouaks sont épuisés, reviens demain pour d'autres duels")
		}
		mine, err := tx.Kouaks(uid, false)
		if err != nil {
			return err
		}
		theirs, err := tx.Kouaks(def.ID, false)
		if err != nil {
			return err
		}
		for _, k := range append(append([]*store.Kouak{}, mine...), theirs...) {
			settle(k, now)
		}
		var att *store.Kouak
		if req.Champion == "" {
			att = bestFighter(mine)
		} else {
			for _, k := range mine {
				if k.Species == req.Champion {
					att = k
				}
			}
		}
		if att == nil {
			return badRequest("champion introuvable")
		}
		dk := bestFighter(theirs)
		if dk == nil {
			return badRequest(def.Username + " n'a aucun kouak à opposer")
		}

		d := game.Duel(fighterOf(att), fighterOf(dk), rng)
		duel := api.Duel{At: now, Attacker: u.Username, Defender: def.Username,
			AttChampion: apiFighter(att), DefChampion: apiFighter(dk), AttackerWon: d.AttackerWon}
		for _, rd := range d.Rounds {
			duel.Rounds = append(duel.Rounds, api.DuelRound{Attacker: rd.Attacker, Defender: rd.Defender, AttackerWon: rd.AttackerWon})
		}
		winner, loser := u, def
		if !d.AttackerWon {
			winner, loser = def, u
		}
		delta := game.TrophyDelta(winner.Trophies, loser.Trophies)
		winner.Trophies += delta
		loser.Trophies = max(0, loser.Trophies-delta)
		duel.Trophies = delta
		if d.AttackerWon {
			u.Plumes += game.DuelWinPlumes
			duel.Plumes = game.DuelWinPlumes
		}
		if att.NestSlot != nil {
			att.Happiness = math.Max(0, att.Happiness-game.DuelHappinessCost)
		}
		for _, k := range append(append([]*store.Kouak{}, mine...), theirs...) {
			if err := tx.SaveKouak(k); err != nil {
				return err
			}
		}
		if err := tx.IncStat(winner.ID, game.StatDuelsWon, 1); err != nil {
			return err
		}
		if err := tx.IncStat(loser.ID, game.StatDuelsLost, 1); err != nil {
			return err
		}
		data, _ := json.Marshal(duel)
		if duel.ID, err = tx.AddDuel(uid, def.ID, string(data), now); err != nil {
			return err
		}
		// Store again with the id so history entries carry it.
		data, _ = json.Marshal(duel)
		if err := tx.SetDuelData(duel.ID, string(data)); err != nil {
			return err
		}
		verb := "a battu"
		if !d.AttackerWon {
			verb = "s'est fait plumer par"
		}
		attSp, _ := game.SpeciesByID(att.Species)
		if err := tx.AddEvent(uid, "duel", fmt.Sprintf("%s %s %s en duel (%s) !", u.Username, verb, def.Username, attSp.Name), now); err != nil {
			return err
		}
		if err := tx.SaveUser(def); err != nil {
			return err
		}
		resp.Unlocked, err = s.finish(tx, u, now, false)
		resp.Duel = duel
		return err
	})
	return resp, err
}

func (s *Server) handleDuels(r *http.Request, uid int64) (any, error) {
	resp := api.DuelsResponse{Duels: []api.Duel{}}
	err := s.Store.Tx(r.Context(), func(tx *store.Tx) error {
		rows, err := tx.Duels(uid, 30)
		if err != nil {
			return err
		}
		for _, raw := range rows {
			var d api.Duel
			if err := json.NewDecoder(strings.NewReader(raw)).Decode(&d); err == nil {
				resp.Duels = append(resp.Duels, d)
			}
		}
		return nil
	})
	return resp, err
}
