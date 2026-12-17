package game

import (
	"math/rand/v2"
	"time"
)

// Booster is a pack of random kouaks.
type Booster struct {
	ID    string
	Name  string
	Price int
	Cards int
	// Weights per rarity (any scale). Index = Rarity.
	Weights [6]float64
	// Guaranteed minimum rarity for the last card.
	LastCardMin Rarity
	Desc        string
}

// Boosters available in the shop, cheapest first.
var Boosters = []Booster{
	{
		ID: "mare", Name: "Booster Mare", Price: 120, Cards: 3,
		Weights:     [6]float64{60, 25, 10, 4, 0.9, 0.1},
		LastCardMin: Common,
		Desc:        "3 kouaks. Le booster du quotidien.",
	},
	{
		ID: "etang", Name: "Booster Étang", Price: 350, Cards: 3,
		Weights:     [6]float64{35, 30, 22, 9, 3.5, 0.5},
		LastCardMin: Rare,
		Desc:        "3 kouaks, dont un Rare minimum.",
	},
	{
		ID: "ocean", Name: "Booster Océan", Price: 1200, Cards: 5,
		Weights:     [6]float64{10, 25, 30, 22, 10, 3},
		LastCardMin: Epic,
		Desc:        "5 kouaks, dont un Épique minimum.",
	},
}

// BoosterByID looks a booster up.
func BoosterByID(id string) (*Booster, bool) {
	for i := range Boosters {
		if Boosters[i].ID == id {
			return &Boosters[i], true
		}
	}
	return nil, false
}

// Pity: after PityThreshold cards without a Legendary or better,
// the next card is forced to Legendary.
const PityThreshold = 90

// ShinyChance is the probability that a pulled card is shiny.
const ShinyChance = 1.0 / 64

// Card is one kouak pulled from a booster.
type Card struct {
	Species *Species
	Shiny   bool
}

// OpenResult is the outcome of opening a booster.
type OpenResult struct {
	Cards []Card
	Pity  int // new pity counter
}

// Open rolls a booster. pity is the player's current pity counter.
func Open(b *Booster, pity int, now time.Time, rng *rand.Rand) OpenResult {
	daily := KouakOfTheDay(now)
	cards := make([]Card, 0, b.Cards)
	for i := 0; i < b.Cards; i++ {
		var r Rarity
		switch {
		case pity+1 >= PityThreshold:
			r = rollRarity(b.Weights, Legendary, rng)
		case i == b.Cards-1:
			r = rollRarity(b.Weights, b.LastCardMin, rng)
		default:
			r = rollRarity(b.Weights, Common, rng)
		}
		if r >= Legendary {
			pity = 0
		} else {
			pity++
		}
		cards = append(cards, Card{
			Species: rollSpecies(r, daily, rng),
			Shiny:   rng.Float64() < ShinyChance,
		})
	}
	return OpenResult{Cards: cards, Pity: pity}
}

func rollRarity(w [6]float64, min Rarity, rng *rand.Rand) Rarity {
	total := 0.0
	for r := min; r <= Mythic; r++ {
		total += w[r]
	}
	x := rng.Float64() * total
	for r := min; r <= Mythic; r++ {
		x -= w[r]
		if x < 0 {
			return r
		}
	}
	return Mythic
}

func rollSpecies(r Rarity, daily *Species, rng *rand.Rand) *Species {
	pool := SpeciesOfRarity(r)
	total := 0.0
	for _, s := range pool {
		total += speciesWeight(s, daily)
	}
	x := rng.Float64() * total
	for _, s := range pool {
		x -= speciesWeight(s, daily)
		if x < 0 {
			return s
		}
	}
	return pool[len(pool)-1]
}

func speciesWeight(s, daily *Species) float64 {
	if s == daily {
		return DailyBoost
	}
	return 1
}
