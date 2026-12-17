// Package store persists Kouak data in SQLite (pure Go driver, no cgo).
// All mutations go through Store.Tx so that every game action is atomic.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

// ErrNotFound is returned when a row does not exist.
var ErrNotFound = errors.New("not found")

// Store wraps the database handle.
type Store struct {
	db *sql.DB
}

// Open opens (and migrates) the database at path. Use ":memory:" in tests.
func Open(path string) (*Store, error) {
	dsn := "file:" + path + "?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	// SQLite has a single writer: one connection keeps transactions simple
	// and is plenty for a hobby server.
	db.SetMaxOpenConns(1)
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return s, nil
}

// Close closes the database.
func (s *Store) Close() error { return s.db.Close() }

// Tx runs fn in a transaction, committing if it returns nil.
func (s *Store) Tx(ctx context.Context, fn func(*Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := fn(&Tx{tx: tx, ctx: ctx}); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

// Tx is a transaction with typed helpers.
type Tx struct {
	tx  *sql.Tx
	ctx context.Context
}

func (t *Tx) exec(q string, args ...any) (sql.Result, error) {
	return t.tx.ExecContext(t.ctx, q, args...)
}

func (t *Tx) query(q string, args ...any) (*sql.Rows, error) {
	return t.tx.QueryContext(t.ctx, q, args...)
}

func (t *Tx) row(q string, args ...any) *sql.Row {
	return t.tx.QueryRowContext(t.ctx, q, args...)
}

func unix(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.Unix()
}

func fromUnix(v int64) time.Time {
	if v == 0 {
		return time.Time{}
	}
	return time.Unix(v, 0).UTC()
}

var migrations = []string{
	`CREATE TABLE users (
		id          INTEGER PRIMARY KEY,
		username    TEXT NOT NULL UNIQUE COLLATE NOCASE,
		pass_hash   BLOB NOT NULL,
		pass_salt   BLOB NOT NULL,
		plumes      INTEGER NOT NULL DEFAULT 0,
		streak      INTEGER NOT NULL DEFAULT 0,
		last_daily  INTEGER NOT NULL DEFAULT 0,
		pity        INTEGER NOT NULL DEFAULT 0,
		nest_slots  INTEGER NOT NULL DEFAULT 3,
		trophies    INTEGER NOT NULL DEFAULT 1000,
		score       INTEGER NOT NULL DEFAULT 0,
		unique_cnt  INTEGER NOT NULL DEFAULT 0,
		champion    TEXT NOT NULL DEFAULT '',
		created_at  INTEGER NOT NULL
	);
	CREATE TABLE sessions (
		token_hash TEXT PRIMARY KEY,
		user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		created_at INTEGER NOT NULL,
		last_seen  INTEGER NOT NULL
	);
	CREATE TABLE kouaks (
		user_id     INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		species     TEXT NOT NULL,
		nickname    TEXT NOT NULL DEFAULT '',
		copies      INTEGER NOT NULL DEFAULT 1,
		points      INTEGER NOT NULL DEFAULT 0,
		level       INTEGER NOT NULL DEFAULT 1,
		shiny       INTEGER NOT NULL DEFAULT 0,
		nest_slot   INTEGER,
		hunger      REAL NOT NULL,
		happiness   REAL NOT NULL,
		pending     REAL NOT NULL DEFAULT 0,
		settled_at  INTEGER NOT NULL,
		last_pet    INTEGER NOT NULL DEFAULT 0,
		obtained_at INTEGER NOT NULL,
		PRIMARY KEY (user_id, species)
	);
	CREATE UNIQUE INDEX kouaks_nest ON kouaks(user_id, nest_slot) WHERE nest_slot IS NOT NULL;
	CREATE TABLE inventory (
		user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		item    TEXT NOT NULL,
		qty     INTEGER NOT NULL,
		PRIMARY KEY (user_id, item)
	);
	CREATE TABLE stats (
		user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		key     TEXT NOT NULL,
		value   INTEGER NOT NULL,
		PRIMARY KEY (user_id, key)
	);
	CREATE TABLE achievements (
		user_id     INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		id          TEXT NOT NULL,
		unlocked_at INTEGER NOT NULL,
		PRIMARY KEY (user_id, id)
	);
	CREATE TABLE events (
		id         INTEGER PRIMARY KEY,
		created_at INTEGER NOT NULL,
		kind       TEXT NOT NULL,
		user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		message    TEXT NOT NULL
	);
	CREATE TABLE duels (
		id          INTEGER PRIMARY KEY,
		created_at  INTEGER NOT NULL,
		attacker_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		defender_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		data        TEXT NOT NULL
	);
	CREATE INDEX duels_attacker ON duels(attacker_id, created_at);
	CREATE INDEX duels_defender ON duels(defender_id, created_at);
	CREATE TABLE coucous (
		visitor_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		target_id  INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		day        TEXT NOT NULL,
		PRIMARY KEY (visitor_id, target_id, day)
	);`,
}

// migrate applies pending migrations, tracked with PRAGMA user_version.
// Never edit a released migration: append a new one.
func (s *Store) migrate() error {
	var v int
	if err := s.db.QueryRow(`PRAGMA user_version`).Scan(&v); err != nil {
		return err
	}
	for i := v; i < len(migrations); i++ {
		tx, err := s.db.Begin()
		if err != nil {
			return err
		}
		if _, err := tx.Exec(migrations[i]); err != nil {
			tx.Rollback()
			return fmt.Errorf("migration %d: %w", i+1, err)
		}
		if _, err := tx.Exec(fmt.Sprintf(`PRAGMA user_version = %d`, i+1)); err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}
