package store

import (
	"database/sql"
	"errors"
	"strings"
	"time"
)

// User row.
type User struct {
	ID        int64
	Username  string
	PassHash  []byte
	PassSalt  []byte
	Plumes    int
	Streak    int
	LastDaily time.Time
	Pity      int
	NestSlots int
	Trophies  int
	Score     int
	Unique    int
	Champion  string
	CreatedAt time.Time
}

const userCols = `id, username, pass_hash, pass_salt, plumes, streak, last_daily, pity,
	nest_slots, trophies, score, unique_cnt, champion, created_at`

func scanUser(r interface{ Scan(...any) error }) (*User, error) {
	var u User
	var lastDaily, created int64
	err := r.Scan(&u.ID, &u.Username, &u.PassHash, &u.PassSalt, &u.Plumes, &u.Streak, &lastDaily,
		&u.Pity, &u.NestSlots, &u.Trophies, &u.Score, &u.Unique, &u.Champion, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	u.LastDaily, u.CreatedAt = fromUnix(lastDaily), fromUnix(created)
	return &u, nil
}

// ErrUsernameTaken is returned by CreateUser.
var ErrUsernameTaken = errors.New("username taken")

// CreateUser inserts a user and returns its id.
func (t *Tx) CreateUser(u *User) (int64, error) {
	res, err := t.exec(`INSERT INTO users (username, pass_hash, pass_salt, plumes, nest_slots, trophies, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`, u.Username, u.PassHash, u.PassSalt, u.Plumes, u.NestSlots, u.Trophies, unix(u.CreatedAt))
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return 0, ErrUsernameTaken
		}
		return 0, err
	}
	return res.LastInsertId()
}

func (t *Tx) UserByID(id int64) (*User, error) {
	return scanUser(t.row(`SELECT `+userCols+` FROM users WHERE id = ?`, id))
}

func (t *Tx) UserByName(name string) (*User, error) {
	return scanUser(t.row(`SELECT `+userCols+` FROM users WHERE username = ?`, name))
}

// SaveUser writes back the mutable fields of a user.
func (t *Tx) SaveUser(u *User) error {
	_, err := t.exec(`UPDATE users SET plumes=?, streak=?, last_daily=?, pity=?, nest_slots=?, trophies=?,
		score=?, unique_cnt=?, champion=? WHERE id=?`,
		u.Plumes, u.Streak, unix(u.LastDaily), u.Pity, u.NestSlots, u.Trophies, u.Score, u.Unique, u.Champion, u.ID)
	return err
}

// --- sessions ---

func (t *Tx) CreateSession(tokenHash string, userID int64, now time.Time) error {
	_, err := t.exec(`INSERT INTO sessions (token_hash, user_id, created_at, last_seen) VALUES (?, ?, ?, ?)`,
		tokenHash, userID, unix(now), unix(now))
	return err
}

func (t *Tx) SessionUser(tokenHash string, now time.Time) (int64, error) {
	var id int64
	err := t.row(`SELECT user_id FROM sessions WHERE token_hash = ?`, tokenHash).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrNotFound
	}
	if err != nil {
		return 0, err
	}
	_, err = t.exec(`UPDATE sessions SET last_seen = ? WHERE token_hash = ?`, unix(now), tokenHash)
	return id, err
}

func (t *Tx) DeleteSession(tokenHash string) error {
	_, err := t.exec(`DELETE FROM sessions WHERE token_hash = ?`, tokenHash)
	return err
}

// --- kouaks ---

// Kouak row: one per (user, species).
type Kouak struct {
	UserID     int64
	Species    string
	Nickname   string
	Copies     int
	Points     int
	Level      int
	Shiny      bool
	NestSlot   *int
	Hunger     float64
	Happiness  float64
	Pending    float64
	SettledAt  time.Time
	LastPet    time.Time
	ObtainedAt time.Time
}

const kouakCols = `user_id, species, nickname, copies, points, level, shiny, nest_slot, hunger, happiness,
	pending, settled_at, last_pet, obtained_at`

func scanKouak(r interface{ Scan(...any) error }) (*Kouak, error) {
	var k Kouak
	var slot sql.NullInt64
	var settled, pet, obtained int64
	err := r.Scan(&k.UserID, &k.Species, &k.Nickname, &k.Copies, &k.Points, &k.Level, &k.Shiny, &slot,
		&k.Hunger, &k.Happiness, &k.Pending, &settled, &pet, &obtained)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if slot.Valid {
		s := int(slot.Int64)
		k.NestSlot = &s
	}
	k.SettledAt, k.LastPet, k.ObtainedAt = fromUnix(settled), fromUnix(pet), fromUnix(obtained)
	return &k, nil
}

func (t *Tx) Kouak(userID int64, species string) (*Kouak, error) {
	return scanKouak(t.row(`SELECT `+kouakCols+` FROM kouaks WHERE user_id = ? AND species = ?`, userID, species))
}

// Kouaks returns all kouaks of a user. nestOnly restricts to the nest.
func (t *Tx) Kouaks(userID int64, nestOnly bool) ([]*Kouak, error) {
	q := `SELECT ` + kouakCols + ` FROM kouaks WHERE user_id = ?`
	if nestOnly {
		q += ` AND nest_slot IS NOT NULL ORDER BY nest_slot`
	} else {
		q += ` ORDER BY obtained_at`
	}
	rows, err := t.query(q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Kouak
	for rows.Next() {
		k, err := scanKouak(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, rows.Err()
}

// SaveKouak inserts or updates a kouak.
func (t *Tx) SaveKouak(k *Kouak) error {
	var slot any
	if k.NestSlot != nil {
		slot = *k.NestSlot
	}
	_, err := t.exec(`INSERT INTO kouaks (`+kouakCols+`) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(user_id, species) DO UPDATE SET nickname=excluded.nickname, copies=excluded.copies,
		points=excluded.points, level=excluded.level, shiny=excluded.shiny, nest_slot=excluded.nest_slot,
		hunger=excluded.hunger, happiness=excluded.happiness, pending=excluded.pending,
		settled_at=excluded.settled_at, last_pet=excluded.last_pet`,
		k.UserID, k.Species, k.Nickname, k.Copies, k.Points, k.Level, k.Shiny, slot, k.Hunger, k.Happiness,
		k.Pending, unix(k.SettledAt), unix(k.LastPet), unix(k.ObtainedAt))
	return err
}

// --- inventory ---

func (t *Tx) Inventory(userID int64) (map[string]int, error) {
	return t.kv(`SELECT item, qty FROM inventory WHERE user_id = ? AND qty > 0`, userID)
}

// AddItem changes the quantity of an item (delta may be negative).
func (t *Tx) AddItem(userID int64, item string, delta int) error {
	_, err := t.exec(`INSERT INTO inventory (user_id, item, qty) VALUES (?, ?, MAX(?, 0))
		ON CONFLICT(user_id, item) DO UPDATE SET qty = MAX(qty + ?, 0)`, userID, item, delta, delta)
	return err
}

func (t *Tx) ItemQty(userID int64, item string) (int, error) {
	var q int
	err := t.row(`SELECT qty FROM inventory WHERE user_id = ? AND item = ?`, userID, item).Scan(&q)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return q, err
}

// --- stats ---

func (t *Tx) Stats(userID int64) (map[string]int, error) {
	return t.kv(`SELECT key, value FROM stats WHERE user_id = ?`, userID)
}

func (t *Tx) IncStat(userID int64, key string, delta int) error {
	_, err := t.exec(`INSERT INTO stats (user_id, key, value) VALUES (?, ?, ?)
		ON CONFLICT(user_id, key) DO UPDATE SET value = value + ?`, userID, key, delta, delta)
	return err
}

// MaxStat raises a stat to v if it is lower.
func (t *Tx) MaxStat(userID int64, key string, v int) error {
	_, err := t.exec(`INSERT INTO stats (user_id, key, value) VALUES (?, ?, ?)
		ON CONFLICT(user_id, key) DO UPDATE SET value = MAX(value, ?)`, userID, key, v, v)
	return err
}

func (t *Tx) SetStat(userID int64, key string, v int) error {
	_, err := t.exec(`INSERT INTO stats (user_id, key, value) VALUES (?, ?, ?)
		ON CONFLICT(user_id, key) DO UPDATE SET value = ?`, userID, key, v, v)
	return err
}

func (t *Tx) kv(q string, args ...any) (map[string]int, error) {
	rows, err := t.query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	m := map[string]int{}
	for rows.Next() {
		var k string
		var v int
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		m[k] = v
	}
	return m, rows.Err()
}

// --- achievements ---

func (t *Tx) Achievements(userID int64) (map[string]bool, error) {
	rows, err := t.query(`SELECT id FROM achievements WHERE user_id = ?`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	m := map[string]bool{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		m[id] = true
	}
	return m, rows.Err()
}

func (t *Tx) UnlockAchievement(userID int64, id string, now time.Time) error {
	_, err := t.exec(`INSERT OR IGNORE INTO achievements (user_id, id, unlocked_at) VALUES (?, ?, ?)`, userID, id, unix(now))
	return err
}

// --- events ---

type Event struct {
	At       time.Time
	Kind     string
	Username string
	Message  string
}

func (t *Tx) AddEvent(userID int64, kind, msg string, now time.Time) error {
	_, err := t.exec(`INSERT INTO events (created_at, kind, user_id, message) VALUES (?, ?, ?, ?)`, unix(now), kind, userID, msg)
	return err
}

func (t *Tx) Events(limit int) ([]Event, error) {
	rows, err := t.query(`SELECT e.created_at, e.kind, u.username, e.message FROM events e
		JOIN users u ON u.id = e.user_id ORDER BY e.id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Event
	for rows.Next() {
		var e Event
		var at int64
		if err := rows.Scan(&at, &e.Kind, &e.Username, &e.Message); err != nil {
			return nil, err
		}
		e.At = fromUnix(at)
		out = append(out, e)
	}
	return out, rows.Err()
}

// --- leaderboard ---

type BoardRow struct {
	Username string
	Value    int
	Champion string
}

// Leaderboard returns the top players by a column. by must be validated by the caller.
func (t *Tx) Leaderboard(by string, limit int) ([]BoardRow, error) {
	col, ok := boardCols[by]
	if !ok {
		return nil, errors.New("unknown leaderboard")
	}
	rows, err := t.query(`SELECT username, `+col+`, champion FROM users ORDER BY `+col+` DESC, id ASC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []BoardRow
	for rows.Next() {
		var r BoardRow
		if err := rows.Scan(&r.Username, &r.Value, &r.Champion); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// Rank returns the 1-based rank of a user on a leaderboard.
func (t *Tx) Rank(by string, userID int64) (int, int, error) {
	col, ok := boardCols[by]
	if !ok {
		return 0, 0, errors.New("unknown leaderboard")
	}
	var v, rank int
	if err := t.row(`SELECT `+col+` FROM users WHERE id = ?`, userID).Scan(&v); err != nil {
		return 0, 0, err
	}
	err := t.row(`SELECT COUNT(*) + 1 FROM users WHERE `+col+` > ? OR (`+col+` = ? AND id < ?)`, v, v, userID).Scan(&rank)
	return rank, v, err
}

var boardCols = map[string]string{
	"score":      "score",
	"collection": "unique_cnt",
	"trophies":   "trophies",
	"streak":     "streak",
}

// --- duels ---

func (t *Tx) AddDuel(att, def int64, data string, now time.Time) (int64, error) {
	res, err := t.exec(`INSERT INTO duels (created_at, attacker_id, defender_id, data) VALUES (?, ?, ?, ?)`, unix(now), att, def, data)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// SetDuelData rewrites the JSON payload of a duel.
func (t *Tx) SetDuelData(id int64, data string) error {
	_, err := t.exec(`UPDATE duels SET data = ? WHERE id = ?`, data, id)
	return err
}

// DuelsSince counts duels a user started since a time.
func (t *Tx) DuelsSince(userID int64, since time.Time) (int, error) {
	var n int
	err := t.row(`SELECT COUNT(*) FROM duels WHERE attacker_id = ? AND created_at >= ?`, userID, unix(since)).Scan(&n)
	return n, err
}

// Duels returns the JSON payloads of the latest duels involving a user.
func (t *Tx) Duels(userID int64, limit int) ([]string, error) {
	rows, err := t.query(`SELECT data FROM duels WHERE attacker_id = ? OR defender_id = ? ORDER BY id DESC LIMIT ?`, userID, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var d string
		if err := rows.Scan(&d); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// --- coucous ---

// Coucou records a visit; ok is false if already done that day.
func (t *Tx) Coucou(visitor, target int64, day string) (bool, error) {
	res, err := t.exec(`INSERT OR IGNORE INTO coucous (visitor_id, target_id, day) VALUES (?, ?, ?)`, visitor, target, day)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

func (t *Tx) HasCoucou(visitor, target int64, day string) (bool, error) {
	var n int
	err := t.row(`SELECT COUNT(*) FROM coucous WHERE visitor_id = ? AND target_id = ? AND day = ?`, visitor, target, day).Scan(&n)
	return n > 0, err
}
