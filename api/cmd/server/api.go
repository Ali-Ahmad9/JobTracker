package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
)

func decodeApplication(w http.ResponseWriter, r *http.Request) (Application, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1 MiB cap

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields() // catches typos like "compnay"

	var app Application
	if err := dec.Decode(&app); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request payload")
		return Application{}, false
	}
	if err := app.validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return Application{}, false
	}
	return app, true
}

type API struct {
	store ApplicationStore // the interface, not *Store
}

func (a *API) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/healthz", healthzHandler)
	mux.HandleFunc("GET /api/applications", a.listApplications)
	mux.HandleFunc("POST /api/applications", a.createApplication)
	mux.HandleFunc("GET /api/applications/{id}", a.getApplication)
	mux.HandleFunc("PUT /api/applications/{id}", a.updateApplication)
	mux.HandleFunc("DELETE /api/applications/{id}", a.deleteApplication)
	return mux
}

type ApplicationStore interface {
	List(ctx context.Context) ([]Application, error)
	Get(ctx context.Context, id int) (Application, error)
	Create(ctx context.Context, a Application) (Application, error)
	Update(ctx context.Context, id int, a Application) (Application, error)
	Delete(ctx context.Context, id int) error
}

func writeStoreError(w http.ResponseWriter, err error) {
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "application not found")
		return
	}
	log.Printf("store error: %v", err)
	writeError(w, http.StatusInternalServerError, "internal error")
}

func (a *API) getApplication(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	app, err := a.store.Get(r.Context(), id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, app)
}

func (a *API) listApplications(w http.ResponseWriter, r *http.Request) {
	apps, err := a.store.List(r.Context())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, apps)
}

func (a *API) createApplication(w http.ResponseWriter, r *http.Request) {
	var app Application
	app, ok := decodeApplication(w, r)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid request payload")
		return
	}
	if err := app.validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	createdApp, err := a.store.Create(r.Context(), app)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, createdApp)
}

func (a *API) updateApplication(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	var app Application
	app, ok := decodeApplication(w, r)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid request payload")
		return
	}
	if err := app.validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	updatedApp, err := a.store.Update(r.Context(), id, app)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updatedApp)
}

func (a *API) deleteApplication(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := a.store.Delete(r.Context(), id); err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func healthzHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
