package main

import (
	"rest-api-in-gin/internal/database"
	"testing"
)

func TestServerConfig(t *testing.T) {
	app := &application{
		port:      9090,
		jwtSecret: "server-test-secret",
		models:    database.Models{},
	}

	// We can't easily test app.serve() because it blocks,
	// but we can verify the application struct is correctly populated
	// and the routes are generated without panic.

	if app.port != 9090 {
		t.Errorf("Expected port 9090, got %d", app.port)
	}

	routes := app.routes()
	if routes == nil {
		t.Fatal("Expected routes to be non-nil")
	}
}
