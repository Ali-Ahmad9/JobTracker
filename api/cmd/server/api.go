package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"
)

type ApplicationStore interface {
	List(ctx context.Context) ([]Application, error)
	Get(ctx context.Context, id int) (Application, error)
	Create(ctx context.Context, a Application) (Application, error)
	Update(ctx context.Context, id int, a Application) (Application, error)
	Delete(ctx context.Context, id int) error
}

func getApplicationsHandler(store *Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(store.GetAll())
	}
}

func getApplicationByIDHandler(store *Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log.Printf("Handling request for %s", r.URL.Path)
		id, err := parseIDParam(r)
		if err != nil {
			log.Printf("Invalid id parameter: %v", err)
			writeError(w, http.StatusBadRequest, "Invalid id parameter")
			return
		}

		application, ok := store.GetByID(id)

		if !ok {
			writeError(w, http.StatusNotFound, "Application not found")
			return
		}

		json.NewEncoder(w).Encode(application)
	}
}

func createApplicationHandler(store *Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var application Application
		if err := json.NewDecoder(r.Body).Decode(&application); err != nil {
			log.Printf("Error receiving application: %s", err)
			writeError(w, http.StatusBadRequest, "Invalid request payload")
			return
		}
		if strings.TrimSpace(application.Role) == "" {
			writeError(w, http.StatusBadRequest, "Role is required")
			return
		}
		if strings.TrimSpace(application.Company) == "" {
			writeError(w, http.StatusBadRequest, "Company is required")
			return
		}
		application.AppliedAt = time.Now()
		switch application.Status {
		case "wishlist", "applied", "interviewing", "offered", "rejected":
			// do nothing
		default:
			// Handle invalid status
			writeError(w, http.StatusBadRequest, "Invalid status value")
			return
		}
		application = store.Create(application)
		log.Printf("Received application: %d", application.ID)
		writeJSON(w, http.StatusCreated, application)
	}
}

func updateApplicationHandler(store *Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := parseIDParam(r)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Invalid id parameter")
			return
		}

		var updatedApplication Application
		if err := json.NewDecoder(r.Body).Decode(&updatedApplication); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request payload")
			return
		}
		switch updatedApplication.Status {
		case "wishlist", "applied", "interviewing", "offered", "rejected":
			// do nothing
		default:
			// Handle invalid status
			writeError(w, http.StatusBadRequest, "Invalid status value")
			return
		}

		updatedApplication, ok := store.Update(id, updatedApplication)
		if !ok {
			writeError(w, http.StatusNotFound, "Application not found")
			return
		}

		writeJSON(w, http.StatusOK, updatedApplication)
	}
}

func deleteApplicationHandler(store *Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := parseIDParam(r)
		if err != nil {
			http.Error(w, "Invalid id parameter", http.StatusBadRequest)
			return
		}

		if !store.Delete(id) {
			http.Error(w, "Application not found", http.StatusNotFound)
			return
		}

		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	}
}

func healthzHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
