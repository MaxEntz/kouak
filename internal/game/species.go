package game

import (
	"hash/fnv"
	"sort"
	"time"
)

// Species is a kind of kouak that can be collected.
type Species struct {
	ID      string  // stable slug, stored in the database: never rename
	Name    string  // display name (French)
	Rarity  Rarity  //
	Element Element //
	Color   string  // hex body color
	Eye     rune    // ASCII eye
	Hat     string  // optional ASCII line drawn above the head
	Desc    string  // flavor text
	Cry     string  // catchphrase, shown once the "Cri" effect is unlocked
}

// Catalog is the full list of species. Order matters for the Kouakdex.
// Adding a species is safe; removing or renaming an ID breaks saved data.
var Catalog = []Species{
	// --- Communs ---
	{ID: "classique", Name: "Kouak Classique", Rarity: Common, Element: Water, Color: "#F5D547", Eye: 'o', Desc: "Le kouak de base. Simple, efficace, iconique.", Cry: "Kouak."},
	{ID: "gris", Name: "Kouak Gris", Rarity: Common, Element: Shadow, Color: "#9E9E9E", Eye: 'o', Desc: "Discret comme un lundi matin.", Cry: "...kouak ?"},
	{ID: "bain", Name: "Kanar de Bain", Rarity: Common, Element: Water, Color: "#FFE135", Eye: 'O', Hat: "     o", Desc: "Il couine quand on le serre. Fait des bulles.", Cry: "Pouic pouic !"},
	{ID: "boueux", Name: "Kouak Boueux", Rarity: Common, Element: Plant, Color: "#8B6B3E", Eye: 'o', Hat: "   . o .", Desc: "A trouvé une flaque. Ne regrette rien.", Cry: "Splotch !"},
	{ID: "endormi", Name: "Kouak Endormi", Rarity: Common, Element: Cosmos, Color: "#B0A8D9", Eye: '-', Hat: "      zZ", Desc: "Dort 23h par jour. La 24e, il bâille.", Cry: "Zzzkouak..."},
	{ID: "pepere", Name: "Kouak Pépère", Rarity: Common, Element: Plant, Color: "#D9C27A", Eye: '^', Hat: "   _==", Desc: "Casquette vissée, transat déplié.", Cry: "Tranquille."},
	{ID: "colvert", Name: "Colvert", Rarity: Common, Element: Water, Color: "#2E8B57", Eye: 'o', Desc: "Tête verte, ego surdimensionné.", Cry: "Coin-coin, respect."},
	{ID: "raleur", Name: "Kouak Râleur", Rarity: Common, Element: Fire, Color: "#D2691E", Eye: '>', Hat: "    #@!", Desc: "Il n'est jamais content. Jamais.", Cry: "C'était mieux avant !"},

	// --- Peu communs ---
	{ID: "pirate", Name: "Kouak Pirate", Rarity: Uncommon, Element: Water, Color: "#C0392B", Eye: '#', Hat: "   _x_", Desc: "Cherche le trésor de la mare.", Cry: "À l'abordage !"},
	{ID: "sportif", Name: "Kouak Sportif", Rarity: Uncommon, Element: Thunder, Color: "#3498DB", Eye: 'o', Hat: "   ---=", Desc: "Dix tours de bassin avant le petit-déj.", Cry: "No pain no grain !"},
	{ID: "chef", Name: "Kouak Chef", Rarity: Uncommon, Element: Fire, Color: "#ECF0F1", Eye: 'o', Hat: "   (__)", Desc: "Ne cuisine jamais de canard. Évidemment.", Cry: "Oui chef !"},
	{ID: "rockeur", Name: "Kouak Rockeur", Rarity: Uncommon, Element: Thunder, Color: "#2C3E50", Eye: 'x', Hat: "   /^^\\", Desc: "A un groupe. Le groupe, c'est lui.", Cry: "KOUAAAK'N'ROLL !"},
	{ID: "jardinier", Name: "Kouak Jardinier", Rarity: Uncommon, Element: Plant, Color: "#7CB342", Eye: 'o', Hat: "  _/\\_", Desc: "Fait pousser des petits pois en secret.", Cry: "Ça pousse !"},
	{ID: "nageur", Name: "Kouak Nageur", Rarity: Uncommon, Element: Water, Color: "#00ACC1", Eye: '8', Desc: "Lunettes de piscine, bonnet, motivation.", Cry: "Encore une longueur !"},
	{ID: "geek", Name: "Kouak Geek", Rarity: Uncommon, Element: Thunder, Color: "#26A69A", Eye: '@', Hat: "    |o", Desc: "Code en Go depuis la mare. Utilise vim.", Cry: ":wq kouak"},

	// --- Rares ---
	{ID: "ninja", Name: "Kouak Ninja", Rarity: Rare, Element: Shadow, Color: "#34495E", Eye: '-', Hat: "   ~~=", Desc: "Tu ne l'as pas vu. Il était là.", Cry: "...shhh."},
	{ID: "viking", Name: "Kouak Viking", Rarity: Rare, Element: Fire, Color: "#B9770E", Eye: 'o', Hat: "  >-^-<", Desc: "A traversé l'océan sur un bout de pain.", Cry: "SKÅL !"},
	{ID: "mage", Name: "Kouak Mage", Rarity: Rare, Element: Cosmos, Color: "#5B2C6F", Eye: '*', Hat: "    /\\", Desc: "Lance des sorts de niveau 1 (mais très bien).", Cry: "Abrakouakabra !"},
	{ID: "astronaute", Name: "Kouak Astronaute", Rarity: Rare, Element: Cosmos, Color: "#F8F9F9", Eye: '0', Hat: "   .--.", Desc: "Premier kouak sur la Lune. Personne ne le croit.", Cry: "Houston, on a un kouak."},
	{ID: "detective", Name: "Kouak Détective", Rarity: Rare, Element: Shadow, Color: "#A04000", Eye: 'Q', Hat: "  _===_", Desc: "Élémentaire, mon cher colvert.", Cry: "L'indice est dans la mare !"},
	{ID: "samourai", Name: "Kouak Samouraï", Rarity: Rare, Element: Plant, Color: "#922B21", Eye: '-', Hat: "    _|_", Desc: "Suit la voie de la plume.", Cry: "Hai... kouak."},

	// --- Épiques ---
	{ID: "feu", Name: "Kouak de Feu", Rarity: Epic, Element: Fire, Color: "#FF5722", Eye: '^', Hat: "   ) ) )", Desc: "Ne s'approche jamais de l'eau. Ironique.", Cry: "Ça chauffe !"},
	{ID: "electrique", Name: "Kouak Électrique", Rarity: Epic, Element: Thunder, Color: "#FFEB3B", Eye: '*', Hat: "    /\\/", Desc: "Chargé à 220 volts. Ne pas caresser à contre-plume.", Cry: "BZZZKOUAK !"},
	{ID: "fantome", Name: "Kouak Fantôme", Rarity: Epic, Element: Shadow, Color: "#D6EAF8", Eye: 'O', Hat: "   ~~~", Desc: "Hante la mare depuis 1987.", Cry: "Boooouak..."},
	{ID: "cyborg", Name: "Kouak Cyborg", Rarity: Epic, Element: Thunder, Color: "#85929E", Eye: '=', Hat: "    |=", Desc: "50% kouak, 50% machine, 100% kouak.", Cry: "KOUAK.EXE"},

	// --- Légendaires ---
	{ID: "royal", Name: "Kouak Royal", Rarity: Legendary, Element: Water, Color: "#F1C40F", Eye: '$', Hat: "   www", Desc: "Règne sur toutes les mares du royaume.", Cry: "Inclinez-vous, manants !"},
	{ID: "dragon", Name: "Kouak Dragon", Rarity: Legendary, Element: Fire, Color: "#1E8449", Eye: '>', Hat: "   /\\/\\", Desc: "Crache du feu. Et parfois des graines.", Cry: "ROOOAAKOUAK !"},
	{ID: "phenix", Name: "Kouak Phénix", Rarity: Legendary, Element: Fire, Color: "#E67E22", Eye: '^', Hat: "   .^^.", Desc: "Renaît de ses plumes à chaque lundi.", Cry: "Je reviendrai !"},

	// --- Mythiques ---
	{ID: "cosmique", Name: "Kouak Cosmique", Rarity: Mythic, Element: Cosmos, Color: "#8E44AD", Eye: '*', Hat: "  * . *", Desc: "Contient une galaxie. Littéralement.", Cry: "L'univers fait kouak."},
	{ID: "grand", Name: "Le Grand Kouak", Rarity: Mythic, Element: Shadow, Color: "#FFFFFF", Eye: '@', Hat: "  \\www/", Desc: "On raconte qu'il a pondu la première mare.", Cry: "JE SUIS LE KOUAK."},
}

var byID = func() map[string]*Species {
	m := make(map[string]*Species, len(Catalog))
	for i := range Catalog {
		if _, dup := m[Catalog[i].ID]; dup {
			panic("game: duplicate species id " + Catalog[i].ID)
		}
		m[Catalog[i].ID] = &Catalog[i]
	}
	return m
}()

// SpeciesByID looks a species up by its slug.
func SpeciesByID(id string) (*Species, bool) {
	s, ok := byID[id]
	return s, ok
}

// SpeciesOfRarity returns the species of a rarity, in catalog order.
func SpeciesOfRarity(r Rarity) []*Species {
	var out []*Species
	for i := range Catalog {
		if Catalog[i].Rarity == r {
			out = append(out, &Catalog[i])
		}
	}
	return out
}

// StarterSpecies is given to every new player.
const StarterSpecies = "classique"

// KouakOfTheDay returns the species whose drop rate is boosted today (UTC).
// It is never a Mythic, to keep those special.
func KouakOfTheDay(now time.Time) *Species {
	h := fnv.New32a()
	h.Write([]byte(now.UTC().Format("2006-01-02")))
	var pool []*Species
	for i := range Catalog {
		if Catalog[i].Rarity != Mythic {
			pool = append(pool, &Catalog[i])
		}
	}
	sort.SliceStable(pool, func(i, j int) bool { return pool[i].ID < pool[j].ID })
	return pool[int(h.Sum32())%len(pool)]
}

// DailyBoost multiplies the weight of the kouak of the day inside its rarity.
const DailyBoost = 3.0
