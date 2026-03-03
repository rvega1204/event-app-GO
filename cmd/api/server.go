package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

// serve starts the HTTP server with the configured routes and timeouts.
// It returns an error if the server fails to start.
func (app *application) serve() error {
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", app.port),
		Handler:      app.routes(),
		IdleTimeout:  time.Minute,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	log.Printf("Starting server on port %d", app.port)
	return server.ListenAndServe()
}
