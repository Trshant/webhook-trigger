package store

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

const schema = `
CREATE TABLE IF NOT EXISTS groups (
  id          INTEGER PRIMARY KEY,
  name        TEXT    NOT NULL UNIQUE,
  webhook_url TEXT    NOT NULL DEFAULT '',
  threshold   REAL    NOT NULL DEFAULT 0.35,
  created_at  INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS group_words (
  group_id INTEGER NOT NULL REFERENCES groups(id) ON DELETE CASCADE,
  word     TEXT    NOT NULL,
  PRIMARY KEY (group_id, word)
);
CREATE INDEX IF NOT EXISTS idx_group_words_word ON group_words(word);
`

func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("opening sqlite: %w", err)
	}

	for _, pragma := range []string{
		"PRAGMA journal_mode=WAL;",
		"PRAGMA foreign_keys=ON;",
	} {
		if _, err := db.Exec(pragma); err != nil {
			return nil, fmt.Errorf("pragma %q: %w", pragma, err)
		}
	}

	if _, err := db.Exec(schema); err != nil {
		return nil, fmt.Errorf("creating schema: %w", err)
	}

	return &Store{db: db}, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}
