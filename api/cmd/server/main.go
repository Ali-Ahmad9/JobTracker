package main

import (
	"log"
	"net/http"
)

type API struct {
	store *Store
}

type Server struct {
	api *API
}

func NewServer(store *Store) *Server {
	return &Server{
		api: &API{store: store},
	}
}

func (s *Server) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/healthz", healthzHandler)
	mux.HandleFunc("/api/applications", getApplicationsHandler(s.api.store))
	mux.HandleFunc("/api/applications/{id}", getApplicationByIDHandler(s.api.store))
	mux.HandleFunc("POST /api/applications", createApplicationHandler(s.api.store))
	mux.HandleFunc("PUT /api/applications/{id}", updateApplicationHandler(s.api.store))
	mux.HandleFunc("DELETE /api/applications/{id}", deleteApplicationHandler(s.api.store))
	return mux
}

func (s *Server) Start(addr string) error {
	log.Printf("Starting server on %s", addr)
	return http.ListenAndServe(addr, s.handler())
}

func main() {
	store := &Store{
		nextID:         1,
		applicationMap: make(map[int]Application),
	}

	server := NewServer(store)
	if err := server.Start(":8080"); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
