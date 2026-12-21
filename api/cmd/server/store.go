package main

import (
	"sync"
	"time"
)

type Application struct {
	ID        int       `json:"id"`
	Role      string    `json:"role"`
	Company   string    `json:"company"`
	Status    string    `json:"status"`
	Notes     string    `json:"notes"`
	AppliedAt time.Time `json:"applied_at"`
}

type Store struct {
	mu             sync.Mutex
	nextID         int
	applicationMap map[int]Application
}

func (s *Store) Create(a Application) Application {
	s.mu.Lock()
	defer s.mu.Unlock()

	a.ID = s.nextID
	s.nextID++
	s.applicationMap[a.ID] = a

	return a
}

func (s *Store) GetAll() []Application {
	s.mu.Lock()
	defer s.mu.Unlock()

	applications := make([]Application, 0, len(s.applicationMap))
	for _, app := range s.applicationMap {
		applications = append(applications, app)
	}
	return applications
}

func (s *Store) GetByID(id int) (Application, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	app, ok := s.applicationMap[id]
	return app, ok
}

func (s *Store) Update(id int, updatedApplication Application) (Application, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.applicationMap[id]; !ok {
		return Application{}, false
	}

	updatedApplication.AppliedAt = s.applicationMap[id].AppliedAt // Preserve the original AppliedAt timestamp
	updatedApplication.ID = id
	s.applicationMap[id] = updatedApplication
	return updatedApplication, true
}

func (s *Store) Delete(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.applicationMap[id]; !ok {
		return false
	}

	delete(s.applicationMap, id)
	return true
}
