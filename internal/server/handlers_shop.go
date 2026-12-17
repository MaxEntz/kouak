package server

import (
	"fmt"
	"net/http"

	"github.com/MaxEntz/kouak/internal/api"
	"github.com/MaxEntz/kouak/internal/game"
	"github.com/MaxEntz/kouak/internal/store"
)

// NestSlotItem is the shop item id used to unlock a nest slot.
const NestSlotItem = "nest_slot"

func (s *Server) handleBuy(r *http.Request, uid int64) (any, error) {
	var req api.BuyRequest
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if req.Qty <= 0 {
		req.Qty = 1
	}
	if req.Qty > 99 {
		return nil, badRequest("99 maximum à la fois")
	}
	now := s.Now()
	var resp api.BuyResponse
	err := s.Store.Tx(r.Context(), func(tx *store.Tx) error {
		u, err := tx.UserByID(uid)
		if err != nil {
			return err
		}
		price := 0
		switch {
		case req.Item == NestSlotItem:
			price = game.NestSlotPrice(u.NestSlots)
			if price == 0 {
				return badRequest("ton nid est déjà au maximum")
			}
			req.Qty = 1
		default:
			if f, ok := game.FoodByID(req.Item); ok {
				price = f.Price
			} else if b, ok := game.BoosterByID(req.Item); ok {
				price = b.Price
			} else {
				return badRequest("article inconnu")
			}
		}
		total := price * req.Qty
		if u.Plumes < total {
			return errf(http.StatusPaymentRequired, fmt.Sprintf("pas assez de plumes (%d requises)", total))
		}
		u.Plumes -= total
		if req.Item == NestSlotItem {
			u.NestSlots++
		} else if err := tx.AddItem(uid, req.Item, req.Qty); err != nil {
			return err
		}
		if _, err := s.finish(tx, u, now, false); err != nil {
			return err
		}
		inv, err := tx.Inventory(uid)
		if err != nil {
			return err
		}
		resp = api.BuyResponse{Plumes: u.Plumes, Inventory: inv, NestSlots: u.NestSlots}
		return nil
	})
	return resp, err
}

func (s *Server) handleOpen(r *http.Request, uid int64) (any, error) {
	var req api.OpenRequest
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	b, ok := game.BoosterByID(req.Booster)
	if !ok {
		return nil, badRequest("booster inconnu")
	}
	now := s.Now()
	rng := s.NewRNG()
	var resp api.OpenResponse
	err := s.Store.Tx(r.Context(), func(tx *store.Tx) error {
		u, err := tx.UserByID(uid)
		if err != nil {
			return err
		}
		qty, err := tx.ItemQty(uid, b.ID)
		if err != nil {
			return err
		}
		if err := s.consume(tx, u, b.ID, b.Price); err != nil {
			return err
		}
		resp.UsedItem = qty > 0

		owned, err := tx.Kouaks(uid, false)
		if err != nil {
			return err
		}
		bySpecies := map[string]*store.Kouak{}
		used := map[int]bool{}
		for _, k := range owned {
			bySpecies[k.Species] = k
			if k.NestSlot != nil {
				used[*k.NestSlot] = true
			}
		}

		res := game.Open(b, u.Pity, now, rng)
		u.Pity = res.Pity
		for _, c := range res.Cards {
			card := api.Card{Species: c.Species.ID, Shiny: c.Shiny}
			k, have := bySpecies[c.Species.ID]
			if !have {
				// New species: settle into the first free nest slot, if any.
				var slot *int
				for i := 0; i < u.NestSlots; i++ {
					if !used[i] {
						v := i
						slot, used[i] = &v, true
						break
					}
				}
				k = newKouak(uid, c.Species.ID, c.Shiny, slot, now)
				bySpecies[c.Species.ID] = k
				card.New, card.Level = true, 1
			} else {
				settle(k, now)
				d := game.ApplyDuplicate(c.Species.Rarity, k.Points)
				k.Copies++
				k.Points, k.Level = d.Points, d.Level
				k.Shiny = k.Shiny || c.Shiny
				u.Plumes += d.Refund
				card.Level, card.LeveledUp, card.Refund = d.Level, d.LeveledUp, d.Refund
				if d.LeveledUp && d.Level == game.MaxLevel {
					if err := tx.AddEvent(uid, "level", fmt.Sprintf("%s a couronné son %s (niveau %d) !", u.Username, c.Species.Name, game.MaxLevel), now); err != nil {
						return err
					}
				}
			}
			if err := tx.SaveKouak(k); err != nil {
				return err
			}
			if err := tx.MaxStat(uid, game.StatMaxRarity, int(c.Species.Rarity)); err != nil {
				return err
			}
			if c.Shiny {
				if err := tx.IncStat(uid, game.StatShinies, 1); err != nil {
					return err
				}
			}
			if msg := pullEvent(u.Username, c); msg != "" {
				if err := tx.AddEvent(uid, "pull", msg, now); err != nil {
					return err
				}
			}
			resp.Cards = append(resp.Cards, card)
		}
		if err := tx.IncStat(uid, game.StatBoosters, 1); err != nil {
			return err
		}
		resp.Unlocked, err = s.finish(tx, u, now, true)
		if err != nil {
			return err
		}
		resp.Plumes, resp.Pity = u.Plumes, u.Pity
		return nil
	})
	return resp, err
}

// pullEvent returns a feed message for noteworthy pulls, or "".
func pullEvent(user string, c game.Card) string {
	switch {
	case c.Shiny && c.Species.Rarity >= game.Legendary:
		return fmt.Sprintf("✦ INCROYABLE ✦ %s a obtenu un %s SHINY (%s) !", user, c.Species.Name, c.Species.Rarity)
	case c.Shiny:
		return fmt.Sprintf("✦ %s a obtenu un %s shiny !", user, c.Species.Name)
	case c.Species.Rarity >= game.Legendary:
		return fmt.Sprintf("%s a obtenu %s (%s) !", user, c.Species.Name, c.Species.Rarity)
	}
	return ""
}
