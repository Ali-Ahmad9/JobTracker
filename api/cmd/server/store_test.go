package main

import (
	"testing"
	"time"
)

func TestStoreCreateAndGet(t *testing.T) {
	store := newTestStore()
	if applications := store.GetAll(); len(applications) != 0 {
		t.Fatalf("empty store has %d applications, want 0", len(applications))
	}

	first := store.Create(Application{Role: "Engineer", Company: "Example"})
	second := store.Create(Application{Role: "Designer", Company: "Acme"})
	if first.ID != 1 || second.ID != 2 {
		t.Fatalf("created IDs = %d and %d, want 1 and 2", first.ID, second.ID)
	}

	got, ok := store.GetByID(first.ID)
	if !ok {
		t.Fatal("GetByID did not find created application")
	}
	if got.Role != first.Role || got.Company != first.Company {
		t.Errorf("GetByID = %+v, want %+v", got, first)
	}

	if _, ok := store.GetByID(99); ok {
		t.Error("GetByID found a nonexistent application")
	}
	if applications := store.GetAll(); len(applications) != 2 {
		t.Errorf("GetAll returned %d applications, want 2", len(applications))
	}
}

func TestStoreUpdate(t *testing.T) {
	store := newTestStore()
	appliedAt := time.Date(2025, time.March, 4, 5, 6, 7, 0, time.UTC)
	created := store.Create(Application{Role: "Engineer", AppliedAt: appliedAt})

	updated, ok := store.Update(created.ID, Application{
		ID:        99,
		Role:      "Senior Engineer",
		AppliedAt: time.Time{},
	})
	if !ok {
		t.Fatal("Update did not find existing application")
	}
	if updated.ID != created.ID {
		t.Errorf("updated ID = %d, want %d", updated.ID, created.ID)
	}
	if updated.Role != "Senior Engineer" {
		t.Errorf("updated role = %q, want Senior Engineer", updated.Role)
	}
	if !updated.AppliedAt.Equal(appliedAt) {
		t.Errorf("AppliedAt = %v, want preserved timestamp %v", updated.AppliedAt, appliedAt)
	}

	if _, ok := store.Update(99, Application{}); ok {
		t.Error("Update succeeded for a nonexistent application")
	}
}

func TestStoreDelete(t *testing.T) {
	store := newTestStore()
	created := store.Create(Application{Role: "Engineer"})

	if !store.Delete(created.ID) {
		t.Fatal("Delete failed for existing application")
	}
	if _, ok := store.GetByID(created.ID); ok {
		t.Error("deleted application is still present")
	}
	if store.Delete(created.ID) {
		t.Error("Delete succeeded for an already deleted application")
	}
}
