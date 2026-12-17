// Package game contains the pure rules of Kouak: catalog, boosters, levels,
// needs, income, duels and achievements. It performs no I/O: time and
// randomness are always passed in by the caller, so every rule is testable.
package game

// Rarity of a kouak species, from most common to rarest.
type Rarity int

const (
	Common Rarity = iota
	Uncommon
	Rare
	Epic
	Legendary
	Mythic
)

// AllRarities lists rarities in ascending order.
var AllRarities = []Rarity{Common, Uncommon, Rare, Epic, Legendary, Mythic}

type rarityInfo struct {
	name       string
	color      string  // hex, used by the TUI
	stars      int     // display only
	score      int     // leaderboard points per level
	income     float64 // plumes per hour at level 1, mood "Content"
	power      float64 // duel base power
	dupeValue  int     // level points granted by one duplicate
	maxedValue int     // plumes granted by a duplicate once at max level
}

var rarities = map[Rarity]rarityInfo{
	Common:    {"Commun", "#A8A8A8", 1, 1, 4, 10, 1, 15},
	Uncommon:  {"Peu commun", "#5FD75F", 2, 2, 6, 13, 1, 30},
	Rare:      {"Rare", "#5FAFFF", 3, 4, 10, 17, 2, 60},
	Epic:      {"Épique", "#AF5FFF", 4, 8, 16, 22, 3, 150},
	Legendary: {"Légendaire", "#FFAF00", 5, 16, 28, 28, 5, 400},
	Mythic:    {"Mythique", "#FF5FAF", 6, 32, 50, 36, 8, 1000},
}

func (r Rarity) info() rarityInfo {
	if i, ok := rarities[r]; ok {
		return i
	}
	return rarities[Common]
}

func (r Rarity) String() string   { return r.info().name }
func (r Rarity) Color() string    { return r.info().color }
func (r Rarity) Stars() int       { return r.info().stars }
func (r Rarity) Score() int       { return r.info().score }
func (r Rarity) Income() float64  { return r.info().income }
func (r Rarity) Power() float64   { return r.info().power }
func (r Rarity) DupeValue() int   { return r.info().dupeValue }
func (r Rarity) MaxedPlumes() int { return r.info().maxedValue }
func (r Rarity) Valid() bool      { _, ok := rarities[r]; return ok }
