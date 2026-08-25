package sqlite

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

const historySyncKey = "last_history_sync"

type Store struct {
	db *sql.DB
}

func New(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite database: %w", err)
	}

	// This service is the only writer.
	// One DB connection keeps SQLite usage simple and predictable.
	db.SetMaxOpenConns(1)

	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS sync_state (
			key   TEXT PRIMARY KEY,
			value TEXT NOT NULL
		);
	`); err != nil {
		db.Close()
		return nil, fmt.Errorf("create sync_state table: %w", err)
	}

	return &Store{
		db: db,
	}, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) GetLastHistorySync() (time.Time, bool, error) {
	var value string

	err := s.db.QueryRow(
		`SELECT value FROM sync_state WHERE key = ?`,
		historySyncKey,
	).Scan(&value)

	if errors.Is(err, sql.ErrNoRows) {
		return time.Time{}, false, nil
	}

	if err != nil {
		return time.Time{}, false,
			fmt.Errorf("read last history sync: %w", err)
	}

	t, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return time.Time{}, false,
			fmt.Errorf("parse last history sync: %w", err)
	}

	return t, true, nil
}

func (s *Store) SetLastHistorySync(t time.Time) error {
	_, err := s.db.Exec(`
		INSERT INTO sync_state (key, value)
		VALUES (?, ?)
		ON CONFLICT(key)
		DO UPDATE SET value = excluded.value
	`,
		historySyncKey,
		t.UTC().Format(time.RFC3339),
	)

	if err != nil {
		return fmt.Errorf("save last history sync: %w", err)
	}

	return nil
}
