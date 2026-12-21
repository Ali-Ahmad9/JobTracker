package main

import (
	"context"
	"errors"
	"testing"
)

func TestStoreCreateAndList(t *testing.T) {
	ctx := context.Background()
	store := NewStore()

	empty, err := store.List(ctx)
	if err != nil {
		t.Fatalf("list empty store: %v", err)
	}
	if empty == nil || len(empty) != 0 {
		t.Fatalf("empty list = %#v, want non-nil empty slice", empty)
	}

	first, err := store.Create(ctx, Application{Role: "Engineer", Company: "Example"})
	if err != nil {
		t.Fatalf("create first application: %v", err)
	}
	second, err := store.Create(ctx, Application{Role: "Designer", Company: "Acme"})
	if err != nil {
		t.Fatalf("create second application: %v", err)
	}
	if first.ID != 1 || second.ID != 2 {
		t.Fatalf("created IDs = %d and %d, want 1 and 2", first.ID, second.ID)
	}
	if first.AppliedAt.IsZero() || second.AppliedAt.IsZero() {
		t.Error("Create did not set AppliedAt")
	}

	applications, err := store.List(ctx)
	if err != nil {
		t.Fatalf("list applications: %v", err)
	}
	if len(applications) != 2 {
		t.Fatalf("List returned %d applications, want 2", len(applications))
	}
	if applications[0].ID != first.ID || applications[1].ID != second.ID {
		t.Errorf("List IDs = %d, %d; want sorted IDs %d, %d",
			applications[0].ID, applications[1].ID, first.ID, second.ID)
	}
}

func TestStoreGet(t *testing.T) {
	ctx := context.Background()
	store := NewStore()
	created, err := store.Create(ctx, Application{Role: "Engineer"})
	if err != nil {
		t.Fatalf("create application: %v", err)
	}

	got, err := store.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("get application: %v", err)
	}
	if got.ID != created.ID || got.Role != created.Role {
		t.Errorf("Get = %+v, want %+v", got, created)
	}

	if _, err := store.Get(ctx, 99); !errors.Is(err, ErrNotFound) {
		t.Errorf("Get missing error = %v, want ErrNotFound", err)
	}
}

func TestStoreUpdate(t *testing.T) {
	ctx := context.Background()
	store := NewStore()
	created, err := store.Create(ctx, Application{Role: "Engineer"})
	if err != nil {
		t.Fatalf("create application: %v", err)
	}

	updated, err := store.Update(ctx, created.ID, Application{
		ID:        99,
		Role:      "Senior Engineer",
		AppliedAt: created.AppliedAt.AddDate(1, 0, 0),
	})
	if err != nil {
		t.Fatalf("update application: %v", err)
	}
	if updated.ID != created.ID || updated.Role != "Senior Engineer" {
		t.Errorf("Update = %+v, want updated role and original ID", updated)
	}
	if !updated.AppliedAt.Equal(created.AppliedAt) {
		t.Errorf("AppliedAt = %v, want server-owned timestamp %v", updated.AppliedAt, created.AppliedAt)
	}

	if _, err := store.Update(ctx, 99, Application{}); !errors.Is(err, ErrNotFound) {
		t.Errorf("Update missing error = %v, want ErrNotFound", err)
	}
}

func TestStoreDelete(t *testing.T) {
	ctx := context.Background()
	store := NewStore()
	created, err := store.Create(ctx, Application{Role: "Engineer"})
	if err != nil {
		t.Fatalf("create application: %v", err)
	}

	if err := store.Delete(ctx, created.ID); err != nil {
		t.Fatalf("delete application: %v", err)
	}
	if _, err := store.Get(ctx, created.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("Get after delete error = %v, want ErrNotFound", err)
	}
	if err := store.Delete(ctx, created.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("Delete missing error = %v, want ErrNotFound", err)
	}
}
