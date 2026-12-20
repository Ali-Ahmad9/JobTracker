package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
)

func parseIDParam(r *http.Request) (int, error) {
	idStr := r.URL.Query().Get("id")
	return strconv.Atoi(idStr)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
