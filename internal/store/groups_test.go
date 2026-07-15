package store

import (
	"context"
	"testing"
)

func openTest(t *testing.T) *Store {
	t.Helper()
	s, err := Open(":memory:")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestCreateAndListGroups(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()

	id, err := s.CreateGroup(ctx, Group{
		Name:       "complaints",
		WebhookURL: "http://example.com/hook",
		Threshold:  0.4,
		Words:      []string{"refund", "broken", "broken", "angry"},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if id == 0 {
		t.Fatal("expected non-zero id")
	}

	groups, err := s.ListGroups(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(groups) != 1 {
		t.Fatalf("want 1 group, got %d", len(groups))
	}
	g := groups[0]
	if g.Name != "complaints" || g.WebhookURL != "http://example.com/hook" || g.Threshold != 0.4 {
		t.Errorf("unexpected fields: %+v", g)
	}
	if len(g.Words) != 3 { // dedup
		t.Errorf("want 3 unique words, got %v", g.Words)
	}
}

func TestDeleteGroupCascadesWords(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()

	id, err := s.CreateGroup(ctx, Group{Name: "g1", Words: []string{"a", "b"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteGroup(ctx, id); err != nil {
		t.Fatal(err)
	}

	var n int
	if err := s.db.QueryRow(`SELECT count(*) FROM group_words`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Errorf("expected words cascade-deleted, got %d remaining", n)
	}
}

func TestDeleteMissingReturnsErr(t *testing.T) {
	s := openTest(t)
	if err := s.DeleteGroup(context.Background(), 999); err != ErrNotFound {
		t.Errorf("want ErrNotFound, got %v", err)
	}
}

func TestUpdateGroupReplacesWords(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()

	id, err := s.CreateGroup(ctx, Group{
		Name: "g", WebhookURL: "http://a", Threshold: 0.3,
		Words: []string{"old1", "old2"},
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := s.UpdateGroup(ctx, Group{
		ID: id, Name: "renamed", WebhookURL: "http://b", Threshold: 0.5,
		Words: []string{"new1", "new2", "new3"},
	}); err != nil {
		t.Fatalf("update: %v", err)
	}

	got, err := s.GetGroup(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "renamed" || got.WebhookURL != "http://b" || got.Threshold != 0.5 {
		t.Errorf("metadata not updated: %+v", got)
	}
	if len(got.Words) != 3 || got.Words[0] != "new1" {
		t.Errorf("words not replaced: %v", got.Words)
	}
}

func TestUpdateMissingReturnsErr(t *testing.T) {
	s := openTest(t)
	if err := s.UpdateGroup(context.Background(), Group{ID: 999, Name: "x"}); err != ErrNotFound {
		t.Errorf("want ErrNotFound, got %v", err)
	}
}

func TestUniqueNameConflict(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	if _, err := s.CreateGroup(ctx, Group{Name: "dup"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateGroup(ctx, Group{Name: "dup"}); err == nil {
		t.Error("expected unique constraint violation")
	}
}
