package main

import (
	"log"
	"net/http"
	"time"
)

func main() {
	api := &API{store: NewStore()}

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           api.routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("listening on %s", srv.Addr)
	log.Fatal(srv.ListenAndServe())
}
