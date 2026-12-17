package game

import (
	"math"
	"math/rand/v2"
)

// Fighter is a kouak entering a duel.
type Fighter struct {
	Species *Species
	Level   int
	Shiny   bool
	Mood    Mood // use MoodContent for kouaks outside the nest
}

// Power is the base duel strength of a fighter, before type and luck.
func (f Fighter) Power() float64 {
	p := f.Species.Rarity.Power() * (1 + 0.12*float64(f.Level-1)) * f.Mood.PowerFactor()
	if f.Shiny {
		p *= 1.1
	}
	if HasEffect(f.Level, "cri") {
		p *= 1.1
	}
	return p
}

// Round is one exchange of a duel.
type Round struct {
	Attacker    float64 `json:"attacker"`
	Defender    float64 `json:"defender"`
	AttackerWon bool    `json:"attacker_won"`
}

// DuelResult is a best-of-3 outcome.
type DuelResult struct {
	Rounds      []Round
	AttackerWon bool
}

// Duel fights a best of three. Each roll is power x type x luck(0.75-1.25).
func Duel(att, def Fighter, rng *rand.Rand) DuelResult {
	ap := att.Power() * att.Species.Element.Multiplier(def.Species.Element)
	dp := def.Power() * def.Species.Element.Multiplier(att.Species.Element)
	var res DuelResult
	aw, dw := 0, 0
	for aw < 2 && dw < 2 {
		a := round1(ap * (0.75 + rng.Float64()*0.5))
		d := round1(dp * (0.75 + rng.Float64()*0.5))
		won := a >= d
		if won {
			aw++
		} else {
			dw++
		}
		res.Rounds = append(res.Rounds, Round{Attacker: a, Defender: d, AttackerWon: won})
	}
	res.AttackerWon = aw == 2
	return res
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }

// TrophyDelta is how many trophies change hands. Beating a stronger player
// is worth more, beating a weaker one less.
func TrophyDelta(winner, loser int) int {
	d := 20 + (loser-winner)/25
	return max(5, min(40, d))
}
