package game

// Stat keys tracked per player. They feed achievements and the profile.
const (
	StatBoosters     = "boosters_opened"
	StatFeeds        = "feeds"
	StatPets         = "pets"
	StatDuelsWon     = "duels_won"
	StatDuelsLost    = "duels_lost"
	StatCoucous      = "coucous"
	StatShinies      = "shinies"
	StatBestStreak   = "best_streak"
	StatMaxRarity    = "max_rarity" // highest Rarity ever pulled (int)
	StatUnique       = "unique"     // distinct species owned
	StatMaxLevel     = "max_level"  // highest level of any kouak
	StatPlumesEarned = "plumes_earned"
)

// Achievement is a one-time goal with a plume reward.
type Achievement struct {
	ID     string
	Name   string
	Desc   string
	Reward int
	Stat   string
	Goal   int
}

// Achievements, evaluated against player stats after every action.
var Achievements = []Achievement{
	{ID: "premier_booster", Name: "Premier déballage", Desc: "Ouvrir un booster", Reward: 50, Stat: StatBoosters, Goal: 1},
	{ID: "accro_boosters", Name: "Accro aux boosters", Desc: "Ouvrir 25 boosters", Reward: 300, Stat: StatBoosters, Goal: 25},
	{ID: "baron_boosters", Name: "Baron du carton", Desc: "Ouvrir 100 boosters", Reward: 1000, Stat: StatBoosters, Goal: 100},
	{ID: "nounou", Name: "Nounou", Desc: "Nourrir 50 fois", Reward: 200, Stat: StatFeeds, Goal: 50},
	{ID: "papouilles", Name: "Papouilles", Desc: "Caresser 100 fois", Reward: 200, Stat: StatPets, Goal: 100},
	{ID: "epique", Name: "C'est épique !", Desc: "Obtenir un kouak Épique", Reward: 150, Stat: StatMaxRarity, Goal: int(Epic)},
	{ID: "legende", Name: "Légende vivante", Desc: "Obtenir un kouak Légendaire", Reward: 500, Stat: StatMaxRarity, Goal: int(Legendary)},
	{ID: "mythe", Name: "Mythe de la mare", Desc: "Obtenir un kouak Mythique", Reward: 2000, Stat: StatMaxRarity, Goal: int(Mythic)},
	{ID: "brillant", Name: "Ça brille !", Desc: "Obtenir un kouak shiny", Reward: 300, Stat: StatShinies, Goal: 1},
	{ID: "collection_10", Name: "Collectionneur", Desc: "Posséder 10 espèces", Reward: 200, Stat: StatUnique, Goal: 10},
	{ID: "collection_20", Name: "Ornithologue", Desc: "Posséder 20 espèces", Reward: 600, Stat: StatUnique, Goal: 20},
	{ID: "collection_all", Name: "Kouakdex complet", Desc: "Posséder toutes les espèces", Reward: 5000, Stat: StatUnique, Goal: len(Catalog)},
	{ID: "niveau_5", Name: "Ça monte", Desc: "Un kouak niveau 5", Reward: 250, Stat: StatMaxLevel, Goal: 5},
	{ID: "niveau_10", Name: "Couronné", Desc: "Un kouak niveau 10", Reward: 1500, Stat: StatMaxLevel, Goal: 10},
	{ID: "assidu", Name: "Assidu", Desc: "Série quotidienne de 7 jours", Reward: 300, Stat: StatBestStreak, Goal: 7},
	{ID: "fidele", Name: "Fidèle au poste", Desc: "Série quotidienne de 30 jours", Reward: 2000, Stat: StatBestStreak, Goal: 30},
	{ID: "duelliste", Name: "Duelliste", Desc: "Gagner 10 duels", Reward: 300, Stat: StatDuelsWon, Goal: 10},
	{ID: "champion", Name: "Champion de la mare", Desc: "Gagner 100 duels", Reward: 2000, Stat: StatDuelsWon, Goal: 100},
	{ID: "sociable", Name: "Sociable", Desc: "Faire coucou 20 fois", Reward: 200, Stat: StatCoucous, Goal: 20},
}

// NewlyUnlocked returns achievements reached by stats and not yet in done.
func NewlyUnlocked(stats map[string]int, done map[string]bool) []Achievement {
	var out []Achievement
	for _, a := range Achievements {
		if !done[a.ID] && stats[a.Stat] >= a.Goal {
			out = append(out, a)
		}
	}
	return out
}
