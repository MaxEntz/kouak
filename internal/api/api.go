// Package api holds the JSON types exchanged between kouak-server and the
// kouak client. Every endpoint lives under /api/v1.
package api

import "time"

// Version of the protocol. Bump when a breaking change is made.
const Version = "1"

// Error is the body of every non-2xx response.
type Error struct {
	Error string `json:"error"`
}

type AuthRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type AuthResponse struct {
	Token   string  `json:"token"`
	Profile Profile `json:"profile"`
}

// Profile is the logged-in player's state.
type Profile struct {
	Username     string         `json:"username"`
	Plumes       int            `json:"plumes"`
	Streak       int            `json:"streak"`
	NextDaily    time.Time      `json:"next_daily"`
	Trophies     int            `json:"trophies"`
	Score        int            `json:"score"`
	NestSlots    int            `json:"nest_slots"`
	Pity         int            `json:"pity"`
	Inventory    map[string]int `json:"inventory"`
	Stats        map[string]int `json:"stats"`
	KouakOfDay   string         `json:"kouak_of_day"`
	DuelsLeft    int            `json:"duels_left"`
	CreatedAt    time.Time      `json:"created_at"`
	Achievements []string       `json:"achievements"`
}

// Kouak is an owned kouak.
type Kouak struct {
	Species    string    `json:"species"`
	Nickname   string    `json:"nickname,omitempty"`
	Level      int       `json:"level"`
	Points     int       `json:"points"` // duplicate points
	Copies     int       `json:"copies"`
	Shiny      bool      `json:"shiny"`
	NestSlot   *int      `json:"nest_slot,omitempty"`
	Hunger     float64   `json:"hunger"`
	Happiness  float64   `json:"happiness"`
	Mood       string    `json:"mood"`
	Pending    float64   `json:"pending"` // plumes waiting to be collected
	IncomeHour float64   `json:"income_hour"`
	CanPetAt   time.Time `json:"can_pet_at"`
	ObtainedAt time.Time `json:"obtained_at"`
}

type CollectionResponse struct {
	Kouaks []Kouak `json:"kouaks"`
}

type NestResponse struct {
	Slots   int     `json:"slots"`
	Kouaks  []Kouak `json:"kouaks"` // only kouaks in the nest, ordered by slot
	Pending int     `json:"pending"`
}

type AssignRequest struct {
	Slot    int    `json:"slot"`
	Species string `json:"species"` // "" empties the slot
}

type CollectResponse struct {
	Collected int `json:"collected"`
	Plumes    int `json:"plumes"`
}

type FeedRequest struct {
	Food string `json:"food"`
}

type RenameRequest struct {
	Nickname string `json:"nickname"`
}

// ActionResponse is returned by actions on a single kouak.
type ActionResponse struct {
	Kouak    Kouak         `json:"kouak"`
	Message  string        `json:"message"`
	Unlocked []Achievement `json:"unlocked,omitempty"`
}

type BuyRequest struct {
	Item string `json:"item"` // food id, booster id or "nest_slot"
	Qty  int    `json:"qty"`
}

type BuyResponse struct {
	Plumes    int            `json:"plumes"`
	Inventory map[string]int `json:"inventory"`
	NestSlots int            `json:"nest_slots"`
}

type OpenRequest struct {
	Booster string `json:"booster"`
}

// Card is one kouak revealed from a booster.
type Card struct {
	Species   string `json:"species"`
	Shiny     bool   `json:"shiny"`
	New       bool   `json:"new"`
	Level     int    `json:"level"`
	LeveledUp bool   `json:"leveled_up"`
	Refund    int    `json:"refund,omitempty"`
}

type OpenResponse struct {
	Cards    []Card        `json:"cards"`
	Plumes   int           `json:"plumes"`
	Pity     int           `json:"pity"`
	UsedItem bool          `json:"used_item"` // true if a booster from the inventory was used
	Unlocked []Achievement `json:"unlocked,omitempty"`
}

type DailyResponse struct {
	Plumes    int           `json:"plumes"`
	Gained    int           `json:"gained"`
	Streak    int           `json:"streak"`
	Booster   string        `json:"booster,omitempty"`
	NextDaily time.Time     `json:"next_daily"`
	Unlocked  []Achievement `json:"unlocked,omitempty"`
}

type LeaderboardEntry struct {
	Rank     int    `json:"rank"`
	Username string `json:"username"`
	Value    int    `json:"value"`
	Champion string `json:"champion,omitempty"` // species id of their best kouak
}

type LeaderboardResponse struct {
	By      string             `json:"by"`
	Entries []LeaderboardEntry `json:"entries"`
	Me      *LeaderboardEntry  `json:"me,omitempty"`
}

// Leaderboard categories.
const (
	BoardScore      = "score"
	BoardCollection = "collection"
	BoardTrophies   = "trophies"
	BoardStreak     = "streak"
)

type Event struct {
	At       time.Time `json:"at"`
	Kind     string    `json:"kind"`
	Username string    `json:"username"`
	Message  string    `json:"message"`
}

type FeedResponse struct {
	Events []Event `json:"events"`
}

type DuelRequest struct {
	Opponent string `json:"opponent"`
	Champion string `json:"champion"` // species id, "" = best nest kouak
}

type DuelRound struct {
	Attacker    float64 `json:"attacker"`
	Defender    float64 `json:"defender"`
	AttackerWon bool    `json:"attacker_won"`
}

type Duel struct {
	ID          int64       `json:"id"`
	At          time.Time   `json:"at"`
	Attacker    string      `json:"attacker"`
	Defender    string      `json:"defender"`
	AttChampion Fighter     `json:"att_champion"`
	DefChampion Fighter     `json:"def_champion"`
	Rounds      []DuelRound `json:"rounds"`
	AttackerWon bool        `json:"attacker_won"`
	Trophies    int         `json:"trophies"`
	Plumes      int         `json:"plumes"`
}

type Fighter struct {
	Species string  `json:"species"`
	Level   int     `json:"level"`
	Shiny   bool    `json:"shiny"`
	Mood    string  `json:"mood"`
	Power   float64 `json:"power"`
}

type DuelResponse struct {
	Duel     Duel          `json:"duel"`
	Unlocked []Achievement `json:"unlocked,omitempty"`
}

type DuelsResponse struct {
	Duels []Duel `json:"duels"`
}

// PlayerView is the public profile of another player.
type PlayerView struct {
	Username  string    `json:"username"`
	Score     int       `json:"score"`
	Trophies  int       `json:"trophies"`
	Unique    int       `json:"unique"`
	Streak    int       `json:"streak"`
	Nest      []Kouak   `json:"nest"`
	CreatedAt time.Time `json:"created_at"`
	CanCoucou bool      `json:"can_coucou"`
}

type CoucouResponse struct {
	Gained   int           `json:"gained"`
	Plumes   int           `json:"plumes"`
	Message  string        `json:"message"`
	Unlocked []Achievement `json:"unlocked,omitempty"`
}

type Achievement struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Reward int    `json:"reward"`
}

type VersionResponse struct {
	API    string `json:"api"`
	Server string `json:"server"`
	Motd   string `json:"motd,omitempty"`
}
