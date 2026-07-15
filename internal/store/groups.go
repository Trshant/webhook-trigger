package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type Group struct {
	ID         int64
	Name       string
	WebhookURL string
	Threshold  float64
	Words      []string
}

var ErrNotFound = errors.New("group not found")

func (s *Store) CreateGroup(ctx context.Context, g Group) (int64, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx,
		`INSERT INTO groups (name, webhook_url, threshold, created_at) VALUES (?, ?, ?, ?)`,
		g.Name, g.WebhookURL, g.Threshold, time.Now().Unix(),
	)
	if err != nil {
		return 0, fmt.Errorf("insert group: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	stmt, err := tx.PrepareContext(ctx, `INSERT INTO group_words (group_id, word) VALUES (?, ?)`)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()

	seen := make(map[string]struct{}, len(g.Words))
	for _, w := range g.Words {
		if w == "" {
			continue
		}
		if _, dup := seen[w]; dup {
			continue
		}
		seen[w] = struct{}{}
		if _, err := stmt.ExecContext(ctx, id, w); err != nil {
			return 0, fmt.Errorf("insert word %q: %w", w, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return id, nil
}

func (s *Store) UpdateGroup(ctx context.Context, g Group) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx,
		`UPDATE groups SET name = ?, webhook_url = ?, threshold = ? WHERE id = ?`,
		g.Name, g.WebhookURL, g.Threshold, g.ID,
	)
	if err != nil {
		return fmt.Errorf("update group: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM group_words WHERE group_id = ?`, g.ID); err != nil {
		return fmt.Errorf("clearing words: %w", err)
	}

	stmt, err := tx.PrepareContext(ctx, `INSERT INTO group_words (group_id, word) VALUES (?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	seen := make(map[string]struct{}, len(g.Words))
	for _, w := range g.Words {
		if w == "" {
			continue
		}
		if _, dup := seen[w]; dup {
			continue
		}
		seen[w] = struct{}{}
		if _, err := stmt.ExecContext(ctx, g.ID, w); err != nil {
			return fmt.Errorf("insert word %q: %w", w, err)
		}
	}

	return tx.Commit()
}

func (s *Store) DeleteGroup(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM groups WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) ListGroups(ctx context.Context) ([]Group, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, name, webhook_url, threshold FROM groups ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var groups []Group
	idx := make(map[int64]int)
	for rows.Next() {
		var g Group
		if err := rows.Scan(&g.ID, &g.Name, &g.WebhookURL, &g.Threshold); err != nil {
			return nil, err
		}
		idx[g.ID] = len(groups)
		groups = append(groups, g)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(groups) == 0 {
		return groups, nil
	}

	wordRows, err := s.db.QueryContext(ctx,
		`SELECT group_id, word FROM group_words ORDER BY group_id, word`)
	if err != nil {
		return nil, err
	}
	defer wordRows.Close()

	for wordRows.Next() {
		var gid int64
		var w string
		if err := wordRows.Scan(&gid, &w); err != nil {
			return nil, err
		}
		if i, ok := idx[gid]; ok {
			groups[i].Words = append(groups[i].Words, w)
		}
	}
	return groups, wordRows.Err()
}

func (s *Store) GetGroup(ctx context.Context, id int64) (Group, error) {
	var g Group
	err := s.db.QueryRowContext(ctx,
		`SELECT id, name, webhook_url, threshold FROM groups WHERE id = ?`, id,
	).Scan(&g.ID, &g.Name, &g.WebhookURL, &g.Threshold)
	if err == sql.ErrNoRows {
		return g, ErrNotFound
	}
	if err != nil {
		return g, err
	}

	rows, err := s.db.QueryContext(ctx,
		`SELECT word FROM group_words WHERE group_id = ? ORDER BY word`, id)
	if err != nil {
		return g, err
	}
	defer rows.Close()
	for rows.Next() {
		var w string
		if err := rows.Scan(&w); err != nil {
			return g, err
		}
		g.Words = append(g.Words, w)
	}
	return g, rows.Err()
}
