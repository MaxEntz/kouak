package server

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/MaxEntz/kouak/internal/api"
	"github.com/MaxEntz/kouak/internal/game"
	"github.com/MaxEntz/kouak/internal/store"
)

func (s *Server) handleProfile(r *http.Request, uid int64) (any, error) {
	var p api.Profile
	err := s.Store.Tx(r.Context(), func(tx *store.Tx) error {
		u, err := tx.UserByID(uid)
		if err != nil {
			return err
		}
		p, err = s.profile(tx, u, s.Now())
		return err
	})
	return p, err
}

func (s *Server) handleDaily(r *http.Request, uid int64) (any, error) {
	now := s.Now()
	var resp api.DailyResponse
	err := s.Store.Tx(r.Context(), func(tx *store.Tx) error {
		u, err := tx.UserByID(uid)
		if err != nil {
			return err
		}
		res, next, ok := game.ClaimDaily(u.LastDaily, u.Streak, now)
		if !ok {
			left := next.Sub(now).Round(60e9)
			return errf(http.StatusConflict, fmt.Sprintf("récompense déjà récupérée, reviens dans %s", left))
		}
		u.Plumes += res.Plumes
		u.Streak = res.Streak
		u.LastDaily = now
		if res.Booster != "" {
			if err := tx.AddItem(uid, res.Booster, 1); err != nil {
				return err
			}
		}
		if err := tx.MaxStat(uid, game.StatBestStreak, res.Streak); err != nil {
			return err
		}
		unlocked, err := s.finish(tx, u, now, false)
		if err != nil {
			return err
		}
		resp = api.DailyResponse{Plumes: u.Plumes, Gained: res.Plumes, Streak: res.Streak, Booster: res.Booster, NextDaily: next, Unlocked: unlocked}
		return nil
	})
	return resp, err
}

func (s *Server) handleCollection(r *http.Request, uid int64) (any, error) {
	now := s.Now()
	var resp api.CollectionResponse
	err := s.Store.Tx(r.Context(), func(tx *store.Tx) error {
		ks, err := tx.Kouaks(uid, false)
		if err != nil {
			return err
		}
		for _, k := range ks {
			settle(k, now)
			if err := tx.SaveKouak(k); err != nil {
				return err
			}
			resp.Kouaks = append(resp.Kouaks, toAPI(k))
		}
		return nil
	})
	return resp, err
}

func (s *Server) handleNest(r *http.Request, uid int64) (any, error) {
	var resp api.NestResponse
	err := s.Store.Tx(r.Context(), func(tx *store.Tx) error {
		var err error
		resp, err = s.nest(tx, uid)
		return err
	})
	return resp, err
}

// nest settles all nest kouaks and returns the nest view.
func (s *Server) nest(tx *store.Tx, uid int64) (api.NestResponse, error) {
	now := s.Now()
	u, err := tx.UserByID(uid)
	if err != nil {
		return api.NestResponse{}, err
	}
	ks, err := tx.Kouaks(uid, false)
	if err != nil {
		return api.NestResponse{}, err
	}
	resp := api.NestResponse{Slots: u.NestSlots, Kouaks: []api.Kouak{}}
	pending := 0.0
	for _, k := range ks {
		settle(k, now)
		if err := tx.SaveKouak(k); err != nil {
			return resp, err
		}
		pending += k.Pending
		if k.NestSlot != nil {
			resp.Kouaks = append(resp.Kouaks, toAPI(k))
		}
	}
	// Kouaks() orders by obtention; the nest view is ordered by slot.
	for i := 1; i < len(resp.Kouaks); i++ {
		for j := i; j > 0 && *resp.Kouaks[j].NestSlot < *resp.Kouaks[j-1].NestSlot; j-- {
			resp.Kouaks[j], resp.Kouaks[j-1] = resp.Kouaks[j-1], resp.Kouaks[j]
		}
	}
	resp.Pending = int(math.Floor(pending))
	return resp, nil
}

func (s *Server) handleAssign(r *http.Request, uid int64) (any, error) {
	var req api.AssignRequest
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	now := s.Now()
	var resp api.NestResponse
	err := s.Store.Tx(r.Context(), func(tx *store.Tx) error {
		u, err := tx.UserByID(uid)
		if err != nil {
			return err
		}
		if req.Slot < 0 || req.Slot >= u.NestSlots {
			return badRequest("emplacement de nid invalide")
		}
		ks, err := tx.Kouaks(uid, false)
		if err != nil {
			return err
		}
		var occupant, target *store.Kouak
		for _, k := range ks {
			settle(k, now)
			if k.NestSlot != nil && *k.NestSlot == req.Slot {
				occupant = k
			}
			if k.Species == req.Species {
				target = k
			}
		}
		if req.Species != "" && target == nil {
			return badRequest("tu ne possèdes pas ce kouak")
		}
		if occupant != nil && occupant == target {
			resp, err = s.nest(tx, uid)
			return err
		}
		// Free the slot first: the unique index forbids two kouaks in one slot.
		if occupant != nil {
			var swap *int
			if target != nil && target.NestSlot != nil {
				v := *target.NestSlot
				swap = &v
			}
			occupant.NestSlot = nil
			if err := tx.SaveKouak(occupant); err != nil {
				return err
			}
			if target != nil {
				target.NestSlot = nil
				if err := tx.SaveKouak(target); err != nil {
					return err
				}
			}
			occupant.NestSlot = swap
			if err := tx.SaveKouak(occupant); err != nil {
				return err
			}
		}
		if target != nil {
			slot := req.Slot
			target.NestSlot = &slot
			if err := tx.SaveKouak(target); err != nil {
				return err
			}
		}
		resp, err = s.nest(tx, uid)
		return err
	})
	return resp, err
}

func (s *Server) handleCollect(r *http.Request, uid int64) (any, error) {
	now := s.Now()
	var resp api.CollectResponse
	err := s.Store.Tx(r.Context(), func(tx *store.Tx) error {
		u, err := tx.UserByID(uid)
		if err != nil {
			return err
		}
		ks, err := tx.Kouaks(uid, false)
		if err != nil {
			return err
		}
		total := 0
		for _, k := range ks {
			settle(k, now)
			whole := int(math.Floor(k.Pending))
			total += whole
			k.Pending -= float64(whole) // keep the fraction for next time
			if err := tx.SaveKouak(k); err != nil {
				return err
			}
		}
		u.Plumes += total
		if err := tx.IncStat(uid, game.StatPlumesEarned, total); err != nil {
			return err
		}
		if _, err := s.finish(tx, u, now, false); err != nil {
			return err
		}
		resp = api.CollectResponse{Collected: total, Plumes: u.Plumes}
		return nil
	})
	return resp, err
}

// withKouak loads, settles and saves one owned kouak around fn.
func (s *Server) withKouak(r *http.Request, uid int64, fn func(tx *store.Tx, u *store.User, k *store.Kouak) (string, error)) (any, error) {
	species := r.PathValue("species")
	now := s.Now()
	var resp api.ActionResponse
	err := s.Store.Tx(r.Context(), func(tx *store.Tx) error {
		u, err := tx.UserByID(uid)
		if err != nil {
			return err
		}
		k, err := tx.Kouak(uid, species)
		if errors.Is(err, store.ErrNotFound) {
			return errf(http.StatusNotFound, "tu ne possèdes pas ce kouak")
		}
		if err != nil {
			return err
		}
		settle(k, now)
		msg, err := fn(tx, u, k)
		if err != nil {
			return err
		}
		if err := tx.SaveKouak(k); err != nil {
			return err
		}
		unlocked, err := s.finish(tx, u, now, false)
		if err != nil {
			return err
		}
		resp = api.ActionResponse{Kouak: toAPI(k), Message: msg, Unlocked: unlocked}
		return nil
	})
	return resp, err
}

func displayName(k *store.Kouak) string {
	if k.Nickname != "" {
		return k.Nickname
	}
	return speciesOf(k).Name
}

func (s *Server) handleFeed(r *http.Request, uid int64) (any, error) {
	var req api.FeedRequest
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	food, ok := game.FoodByID(req.Food)
	if !ok {
		return nil, badRequest("nourriture inconnue")
	}
	return s.withKouak(r, uid, func(tx *store.Tx, u *store.User, k *store.Kouak) (string, error) {
		if k.NestSlot == nil {
			return "", badRequest("ce kouak dort dans la réserve, mets-le dans ton nid pour le nourrir")
		}
		n, ok := game.Feed(game.Needs{Hunger: k.Hunger, Happiness: k.Happiness}, food)
		if !ok {
			return "", errf(http.StatusConflict, displayName(k)+" n'a plus faim !")
		}
		if err := s.consume(tx, u, food.ID, food.Price); err != nil {
			return "", err
		}
		k.Hunger, k.Happiness = n.Hunger, n.Happiness
		if err := tx.IncStat(uid, game.StatFeeds, 1); err != nil {
			return "", err
		}
		msg := fmt.Sprintf("%s a mangé : %s. Miam !", displayName(k), strings.ToLower(food.Name))
		if food.Happiness < 0 {
			msg = fmt.Sprintf("%s a mangé du pain... il a mal au ventre.", displayName(k))
		}
		return msg, nil
	})
}

// consume uses one item from the inventory, or buys it if there is none.
func (s *Server) consume(tx *store.Tx, u *store.User, item string, price int) error {
	qty, err := tx.ItemQty(u.ID, item)
	if err != nil {
		return err
	}
	if qty > 0 {
		return tx.AddItem(u.ID, item, -1)
	}
	if u.Plumes < price {
		return errf(http.StatusPaymentRequired, fmt.Sprintf("pas assez de plumes (%d requises)", price))
	}
	u.Plumes -= price
	return nil
}

func (s *Server) handlePet(r *http.Request, uid int64) (any, error) {
	now := s.Now()
	return s.withKouak(r, uid, func(tx *store.Tx, u *store.User, k *store.Kouak) (string, error) {
		if k.NestSlot == nil {
			return "", badRequest("ce kouak dort dans la réserve")
		}
		if wait := k.LastPet.Add(game.PetCooldown).Sub(now); wait > 0 {
			return "", errf(http.StatusConflict, fmt.Sprintf("%s veut un peu d'espace (encore %s)", displayName(k), wait.Round(1e9)))
		}
		k.Happiness = math.Min(100, k.Happiness+game.PetHappiness)
		k.LastPet = now
		if err := tx.IncStat(uid, game.StatPets, 1); err != nil {
			return "", err
		}
		return fmt.Sprintf("%s se blottit contre toi. %s", displayName(k), speciesOf(k).Cry), nil
	})
}

func (s *Server) handleRename(r *http.Request, uid int64) (any, error) {
	var req api.RenameRequest
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(req.Nickname)
	if utf8.RuneCountInString(name) > game.MaxNicknameLen {
		return nil, badRequest(fmt.Sprintf("surnom trop long (%d max)", game.MaxNicknameLen))
	}
	// Nicknames are printed in other players' terminals: refuse anything
	// that could act as a terminal escape or reorder text (C0/C1, bidi...).
	for _, c := range name {
		if unicode.IsControl(c) || unicode.Is(unicode.Cf, c) || !unicode.IsPrint(c) && c != ' ' {
			return nil, badRequest("surnom invalide")
		}
	}
	return s.withKouak(r, uid, func(tx *store.Tx, u *store.User, k *store.Kouak) (string, error) {
		k.Nickname = name
		if name == "" {
			return "Surnom retiré.", nil
		}
		return fmt.Sprintf("%s s'appelle désormais %s !", speciesOf(k).Name, name), nil
	})
}
