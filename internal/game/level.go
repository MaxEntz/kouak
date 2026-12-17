package game

// MaxLevel is the highest level a kouak can reach.
const MaxLevel = 10

// levelThresholds[i] is the number of duplicate points needed to reach level i+1.
// Triangular: 1, 3, 6, 10, ... A duplicate is worth Rarity.DupeValue() points.
var levelThresholds = [MaxLevel]int{0, 1, 3, 6, 10, 15, 21, 28, 36, 45}

// LevelFor returns the level matching an amount of duplicate points.
func LevelFor(points int) int {
	lvl := 1
	for i := 1; i < MaxLevel; i++ {
		if points >= levelThresholds[i] {
			lvl = i + 1
		}
	}
	return lvl
}

// PointsForLevel returns the duplicate points needed to reach a level.
func PointsForLevel(level int) int {
	if level <= 1 {
		return 0
	}
	if level > MaxLevel {
		level = MaxLevel
	}
	return levelThresholds[level-1]
}

// DupeResult describes what a duplicate did to an owned kouak.
type DupeResult struct {
	Points    int // new duplicate points total
	Level     int // new level
	LeveledUp bool
	Refund    int // plumes given back when the kouak was already max level
}

// ApplyDuplicate adds one duplicate of a species to an owned kouak.
func ApplyDuplicate(r Rarity, points int) DupeResult {
	oldLevel := LevelFor(points)
	if oldLevel >= MaxLevel {
		return DupeResult{Points: points, Level: MaxLevel, Refund: r.MaxedPlumes()}
	}
	np := points + r.DupeValue()
	nl := LevelFor(np)
	return DupeResult{Points: np, Level: nl, LeveledUp: nl > oldLevel}
}

// Effect is a perk unlocked when a kouak reaches a level.
type Effect struct {
	ID    string
	Level int
	Name  string
	Desc  string
}

// Effects are unlocked cumulatively. The TUI keys its animations on the IDs.
var Effects = []Effect{
	{ID: "plumes", Level: 2, Name: "Plumes soyeuses", Desc: "+15% de plumes par niveau au-delà du 1"},
	{ID: "bulles", Level: 3, Name: "Bulles", Desc: "Fait des bulles quand il est content"},
	{ID: "aura", Level: 5, Name: "Aura", Desc: "Une aura colorée l'entoure"},
	{ID: "cri", Level: 7, Name: "Cri de guerre", Desc: "Pousse son cri de temps en temps (+10% en duel)"},
	{ID: "couronne", Level: 10, Name: "Couronne d'or", Desc: "Couronne dorée et plumes x1.2"},
}

// HasEffect reports whether a level unlocks the given effect.
func HasEffect(level int, id string) bool {
	for _, e := range Effects {
		if e.ID == id {
			return level >= e.Level
		}
	}
	return false
}

// UnlockedEffects lists effects available at a level.
func UnlockedEffects(level int) []Effect {
	var out []Effect
	for _, e := range Effects {
		if level >= e.Level {
			out = append(out, e)
		}
	}
	return out
}

// LevelMultiplier scales income with level and effects.
func LevelMultiplier(level int) float64 {
	m := 1 + 0.15*float64(level-1)
	if HasEffect(level, "couronne") {
		m *= 1.2
	}
	return m
}

// ShinyMultiplier is applied to income for shiny kouaks.
const ShinyMultiplier = 1.5

// Score is the leaderboard value of one owned kouak.
func Score(r Rarity, level int, shiny bool) int {
	s := r.Score() * level
	if shiny {
		s = s * 3 / 2
	}
	return s
}
