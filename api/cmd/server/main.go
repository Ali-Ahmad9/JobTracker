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

func (s *Server) Start(addr string) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/healthz", healthzHandler)
	mux.HandleFunc("/api/applications", getApplicationsHandler(s.api.store))
	mux.HandleFunc("/api/applications/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			getApplicationByIDHandler(s.api.store)(w, r)
		case http.MethodPost:
			createApplicationHandler(s.api.store)(w, r)
		case http.MethodPut:
			updateApplicationHandler(s.api.store)(w, r)
		case http.MethodDelete:
			deleteApplicationHandler(s.api.store)(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	log.Printf("Starting server on %s", addr)
	return http.ListenAndServe(addr, mux)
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
