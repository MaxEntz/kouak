package server

import (
	"math"
	"time"

	"github.com/MaxEntz/kouak/internal/api"
	"github.com/MaxEntz/kouak/internal/game"
	"github.com/MaxEntz/kouak/internal/store"
)

func newKouak(uid int64, species string, shiny bool, slot *int, now time.Time) *store.Kouak {
	return &store.Kouak{
		UserID: uid, Species: species, Copies: 1, Level: 1, Shiny: shiny, NestSlot: slot,
		Hunger: game.StartHunger, Happiness: game.StartHappiness, SettledAt: now, ObtainedAt: now,
	}
}

func speciesOf(k *store.Kouak) *game.Species {
	sp, ok := game.SpeciesByID(k.Species)
	if !ok { // species removed from the catalog: degrade gracefully
		sp, _ = game.SpeciesByID(game.StarterSpecies)
	}
	return sp
}

// settle advances a nest kouak's needs to now and accrues its income.
// Kouaks outside the nest are asleep: their needs are frozen.
func settle(k *store.Kouak, now time.Time) {
	if k.NestSlot != nil && now.After(k.SettledAt) {
		n, earned := game.Settle(game.Needs{Hunger: k.Hunger, Happiness: k.Happiness},
			speciesOf(k).Rarity, k.Level, k.Shiny, now.Sub(k.SettledAt))
		k.Hunger, k.Happiness = n.Hunger, n.Happiness
		k.Pending += earned
	}
	k.SettledAt = now
}

func moodOf(k *store.Kouak) game.Mood {
	if k.NestSlot == nil {
		return game.MoodContent
	}
	return game.MoodOf(game.Needs{Hunger: k.Hunger, Happiness: k.Happiness})
}

func toAPI(k *store.Kouak) api.Kouak {
	m := moodOf(k)
	income := 0.0
	if k.NestSlot != nil {
		income = game.IncomePerHour(speciesOf(k).Rarity, k.Level, k.Shiny, m)
	}
	canPet := k.LastPet.Add(game.PetCooldown)
	return api.Kouak{
		Species: k.Species, Nickname: k.Nickname, Level: k.Level, Points: k.Points, Copies: k.Copies,
		Shiny: k.Shiny, NestSlot: k.NestSlot, Hunger: round1(k.Hunger), Happiness: round1(k.Happiness),
		Mood: string(m), Pending: math.Floor(k.Pending), IncomeHour: round1(income), CanPetAt: canPet,
		ObtainedAt: k.ObtainedAt,
	}
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }

func fighterOf(k *store.Kouak) game.Fighter {
	return game.Fighter{Species: speciesOf(k), Level: k.Level, Shiny: k.Shiny, Mood: moodOf(k)}
}

// finish must end every mutating action on a user: it optionally recomputes
// the collection score, unlocks achievements (crediting their rewards to u)
// and saves u. Always call it last, after other changes to u.
func (s *Server) finish(tx *store.Tx, u *store.User, now time.Time, rescore bool) ([]api.Achievement, error) {
	if rescore {
		if err := rescoreUser(tx, u); err != nil {
			return nil, err
		}
	}
	stats, err := tx.Stats(u.ID)
	if err != nil {
		return nil, err
	}
	done, err := tx.Achievements(u.ID)
	if err != nil {
		return nil, err
	}
	var out []api.Achievement
	for _, a := range game.NewlyUnlocked(stats, done) {
		if err := tx.UnlockAchievement(u.ID, a.ID, now); err != nil {
			return nil, err
		}
		u.Plumes += a.Reward
		out = append(out, api.Achievement{ID: a.ID, Name: a.Name, Reward: a.Reward})
		if a.Reward >= 1000 {
			if err := tx.AddEvent(u.ID, "achievement", u.Username+" a débloqué le succès « "+a.Name+" » !", now); err != nil {
				return nil, err
			}
		}
	}
	return out, tx.SaveUser(u)
}

// rescoreUser recomputes the leaderboard values derived from the collection.
func rescoreUser(tx *store.Tx, u *store.User) error {
	ks, err := tx.Kouaks(u.ID, false)
	if err != nil {
		return err
	}
	score, best, maxLevel := 0, -1, 0
	champion := ""
	for _, k := range ks {
		sp := speciesOf(k)
		v := game.Score(sp.Rarity, k.Level, k.Shiny)
		score += v
		if v > best {
			best, champion = v, k.Species
		}
		maxLevel = max(maxLevel, k.Level)
	}
	u.Score, u.Unique, u.Champion = score, len(ks), champion
	if err := tx.SetStat(u.ID, game.StatUnique, len(ks)); err != nil {
		return err
	}
	return tx.MaxStat(u.ID, game.StatMaxLevel, maxLevel)
}

func startOfDay(t time.Time) time.Time {
	y, m, d := t.UTC().Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func (s *Server) profile(tx *store.Tx, u *store.User, now time.Time) (api.Profile, error) {
	inv, err := tx.Inventory(u.ID)
	if err != nil {
		return api.Profile{}, err
	}
	stats, err := tx.Stats(u.ID)
	if err != nil {
		return api.Profile{}, err
	}
	done, err := tx.Achievements(u.ID)
	if err != nil {
		return api.Profile{}, err
	}
	duels, err := tx.DuelsSince(u.ID, startOfDay(now))
	if err != nil {
		return api.Profile{}, err
	}
	ach := make([]string, 0, len(done))
	for _, a := range game.Achievements {
		if done[a.ID] {
			ach = append(ach, a.ID)
		}
	}
	next := time.Time{}
	if !u.LastDaily.IsZero() {
		next = u.LastDaily.Add(game.DailyCooldown)
	}
	return api.Profile{
		Username: u.Username, Plumes: u.Plumes, Streak: u.Streak, NextDaily: next, Trophies: u.Trophies,
		Score: u.Score, NestSlots: u.NestSlots, Pity: u.Pity, Inventory: inv, Stats: stats,
		KouakOfDay: game.KouakOfTheDay(now).ID, DuelsLeft: max(0, game.DuelsPerDay-duels),
		CreatedAt: u.CreatedAt, Achievements: ach,
	}, nil
}
