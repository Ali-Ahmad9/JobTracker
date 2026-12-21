package main

import (
	"cmp"
	"context"
	"slices"
	"sync"
	"time"
)

type Store struct {
	mu           sync.Mutex
	nextID       int
	applications map[int]Application
}

var _ ApplicationStore = (*Store)(nil)

func NewStore() *Store {
	return &Store{
		nextID:       1,
		applications: make(map[int]Application),
	}
}

func (s *Store) List(ctx context.Context) ([]Application, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	apps := make([]Application, 0, len(s.applications)) // non-nil: JSON is [] not null
	for _, a := range s.applications {
		apps = append(apps, a)
	}
	// Map iteration order is random, so sort for a stable response.
	slices.SortFunc(apps, func(a, b Application) int { return cmp.Compare(a.ID, b.ID) })
	return apps, nil
}

func (s *Store) Get(ctx context.Context, id int) (Application, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	a, ok := s.applications[id]
	if !ok {
		return Application{}, ErrNotFound
	}
	return a, nil
}

func (s *Store) Create(ctx context.Context, a Application) (Application, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	a.ID = s.nextID
	s.nextID++
	a.AppliedAt = time.Now()
	s.applications[a.ID] = a
	return a, nil
}

func (s *Store) Update(ctx context.Context, id int, a Application) (Application, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	existing, ok := s.applications[id]
	if !ok {
		return Application{}, ErrNotFound
	}
	a.ID = id
	a.AppliedAt = existing.AppliedAt // server-owned: the client can't change it
	s.applications[id] = a
	return a, nil
}

func (s *Store) Delete(ctx context.Context, id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.applications[id]; !ok {
		return ErrNotFound
	}
	delete(s.applications, id)
	return nil
}
