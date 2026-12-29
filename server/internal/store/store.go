// Package store persists bespoke requests in a local SQLite database.
package store

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

// Request is one bespoke order enquiry.
type Request struct {
	ID        string    `json:"id"`
	Style     string    `json:"style"`
	Local     bool      `json:"local"`
	Qty       int       `json:"qty"`
	Client    string    `json:"client"`
	City      string    `json:"city"`
	Contact   string    `json:"contact"`
	Notes     string    `json:"notes"`
	TotalCNY  int64     `json:"totalCNY"`
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"-"`
}

// Store owns the database handle.
type Store struct{ db *sql.DB }

// Open creates the database file and schema if needed.
func Open(path string) (*Store, error) {
	if dir := filepath.Dir(path); dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("create data dir: %w", err)
		}
	}
	dsn := path + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	// SQLite serialises writes anyway; one connection keeps it simple and safe.
	db.SetMaxOpenConns(1)

	const schema = `
CREATE TABLE IF NOT EXISTS requests (
	id         TEXT PRIMARY KEY,
	style      TEXT NOT NULL DEFAULT 'wrap',
	local_se   INTEGER NOT NULL DEFAULT 0,
	qty        INTEGER NOT NULL,
	client     TEXT NOT NULL DEFAULT '',
	city       TEXT NOT NULL DEFAULT '',
	contact    TEXT NOT NULL DEFAULT '',
	notes      TEXT NOT NULL DEFAULT '',
	total_cny  INTEGER NOT NULL,
	text       TEXT NOT NULL,
	created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS requests_created_at ON requests (created_at DESC);`
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}

	if _, err := db.Exec(`ALTER TABLE requests ADD COLUMN local_se INTEGER NOT NULL DEFAULT 0`); err != nil &&
		!strings.Contains(err.Error(), "duplicate column name") {
		db.Close()
		return nil, fmt.Errorf("migrate local column: %w", err)
	}

	// Databases created before the two styles existed have no `style` column.
	// SQLite has no "ADD COLUMN IF NOT EXISTS", so add it and ignore the error
	// that means it is already there.
	if _, err := db.Exec(`ALTER TABLE requests ADD COLUMN style TEXT NOT NULL DEFAULT 'wrap'`); err != nil &&
		!strings.Contains(err.Error(), "duplicate column name") {
		db.Close()
		return nil, fmt.Errorf("migrate style column: %w", err)
	}

	if err := migrateMembers(db); err != nil {
		db.Close()
		return nil, err
	}

	return &Store{db: db}, nil
}

// Close releases the database handle.
func (s *Store) Close() error { return s.db.Close() }

// NewID returns a random 32-character hexadecimal identifier.
func NewID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

// Insert stores one request.
func (s *Store) Insert(r Request) error {
	_, err := s.db.Exec(
		`INSERT INTO requests (id, style, local_se, qty, client, city, contact, notes, total_cny, text, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		r.ID, r.Style, r.Local, r.Qty, r.Client, r.City, r.Contact, r.Notes, r.TotalCNY, r.Text,
		r.CreatedAt.UTC().Format(time.RFC3339),
	)
	if err != nil {
		return fmt.Errorf("insert request: %w", err)
	}
	return nil
}

// Count reports how many requests have been stored.
func (s *Store) Count() (int, error) {
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM requests`).Scan(&n); err != nil {
		return 0, fmt.Errorf("count requests: %w", err)
	}
	return n, nil
}
