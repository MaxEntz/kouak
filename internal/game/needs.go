package game

import (
	"math"
	"time"
)

// Needs of a kouak living in the nest. Both values range from 0 to 100.
type Needs struct {
	Hunger    float64 `json:"hunger"`    // satiété: 100 = repu, 0 = affamé
	Happiness float64 `json:"happiness"` // humeur
}

// Mood is derived from needs and drives income.
type Mood string

const (
	MoodRavi    Mood = "ravi"
	MoodContent Mood = "content"
	MoodTriste  Mood = "triste"
	MoodBoude   Mood = "boude"
)

// Tuning of the needs simulation. Kept together so balancing stays easy.
const (
	HungerDecayPerHour    = 3.0
	HappinessDecayPerHour = 2.0
	HungryExtraSadPerHour = 3.0 // extra happiness loss while hunger < HungryThreshold
	HungryThreshold       = 25.0
	SettleStep            = 10 * time.Minute
	MaxSettle             = 72 * time.Hour // offline time beyond this is ignored
	PetHappiness          = 15.0
	PetCooldown           = 15 * time.Minute
	FullThreshold         = 95.0 // feeding is refused above this hunger
	StartHunger           = 80.0
	StartHappiness        = 80.0
)

// MoodOf returns the mood for a set of needs.
func MoodOf(n Needs) Mood {
	switch {
	case n.Hunger <= 0 || n.Happiness <= 10:
		return MoodBoude
	case n.Hunger < 30 || n.Happiness < 35:
		return MoodTriste
	case n.Hunger >= 70 && n.Happiness >= 70:
		return MoodRavi
	default:
		return MoodContent
	}
}

// IncomeFactor is the income multiplier of a mood.
func (m Mood) IncomeFactor() float64 {
	switch m {
	case MoodRavi:
		return 1.25
	case MoodContent:
		return 1
	case MoodTriste:
		return 0.5
	}
	return 0
}

// PowerFactor is the duel multiplier of a mood.
func (m Mood) PowerFactor() float64 {
	switch m {
	case MoodRavi:
		return 1.1
	case MoodContent:
		return 1
	case MoodTriste:
		return 0.85
	}
	return 0.7
}

// Label is the French display label of a mood.
func (m Mood) Label() string {
	switch m {
	case MoodRavi:
		return "Ravi"
	case MoodContent:
		return "Content"
	case MoodTriste:
		return "Triste"
	}
	return "Boude"
}

// Clamp keeps needs within [0, 100].
func (n Needs) Clamp() Needs {
	return Needs{Hunger: clamp(n.Hunger, 0, 100), Happiness: clamp(n.Happiness, 0, 100)}
}

func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }

// IncomePerHour is the plumes a nest kouak earns per hour in a given mood.
func IncomePerHour(r Rarity, level int, shiny bool, m Mood) float64 {
	v := r.Income() * LevelMultiplier(level) * m.IncomeFactor()
	if shiny {
		v *= ShinyMultiplier
	}
	return v
}

// Settle advances needs over elapsed time and returns the plumes earned.
// It simulates in SettleStep increments so mood changes are accounted for.
func Settle(n Needs, r Rarity, level int, shiny bool, elapsed time.Duration) (Needs, float64) {
	if elapsed <= 0 {
		return n.Clamp(), 0
	}
	if elapsed > MaxSettle {
		elapsed = MaxSettle
	}
	earned := 0.0
	for elapsed > 0 {
		step := SettleStep
		if elapsed < step {
			step = elapsed
		}
		h := step.Hours()
		earned += IncomePerHour(r, level, shiny, MoodOf(n)) * h
		sad := HappinessDecayPerHour
		if n.Hunger < HungryThreshold {
			sad += HungryExtraSadPerHour
		}
		n.Hunger -= HungerDecayPerHour * h
		n.Happiness -= sad * h
		n = n.Clamp()
		elapsed -= step
	}
	return n, earned
}

// Food is an item that can be fed to a kouak.
type Food struct {
	ID        string
	Name      string
	Price     int
	Hunger    float64
	Happiness float64
	Desc      string
}

// Foods available in the shop.
var Foods = []Food{
	{ID: "pain", Name: "Pain", Price: 3, Hunger: 15, Happiness: -8, Desc: "Pas cher... mais le pain c'est mauvais pour les canards !"},
	{ID: "graines", Name: "Graines", Price: 8, Hunger: 20, Happiness: 0, Desc: "Le classique. Nourrissant."},
	{ID: "ver", Name: "Ver de terre", Price: 15, Hunger: 10, Happiness: 20, Desc: "Gluant. Adoré."},
	{ID: "petitspois", Name: "Petits pois", Price: 20, Hunger: 35, Happiness: 5, Desc: "Le vrai festin du kouak."},
	{ID: "salade", Name: "Salade", Price: 35, Hunger: 45, Happiness: 10, Desc: "Croquante et fraîche."},
	{ID: "caviar", Name: "Caviar de Mare", Price: 150, Hunger: 100, Happiness: 50, Desc: "Le luxe absolu. Repu et ravi."},
}

// FoodByID looks a food up.
func FoodByID(id string) (*Food, bool) {
	for i := range Foods {
		if Foods[i].ID == id {
			return &Foods[i], true
		}
	}
	return nil, false
}

// Feed applies a food to needs. ok is false when the kouak is already full.
func Feed(n Needs, f *Food) (Needs, bool) {
	if n.Hunger >= FullThreshold {
		return n, false
	}
	n.Hunger += f.Hunger
	n.Happiness += f.Happiness
	return n.Clamp(), true
}
