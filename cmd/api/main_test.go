package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestApplicationRoutes(t *testing.T) {
	db, models := setupTestDB(t)
	defer db.Close()

	app := &application{
		port:      8080,
		jwtSecret: "test-secret",
		models:    models,
	}

	handler := app.routes()

	t.Run("RouterInitialization", func(t *testing.T) {
		if handler == nil {
			t.Fatal("Expected router handler to be non-nil")
		}
	})

	t.Run("EndpointAccessibility", func(t *testing.T) {
		// Test reaching an endpoint (even if it returns empty/error, we verify it's registered)
		req, _ := http.NewRequest(http.MethodGet, "/api/v1/events", nil)
		w := httptest.NewRecorder()

		handler.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200 for /api/v1/events, got %d", w.Code)
		}
	})

	t.Run("SwaggerAccessibility", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodGet, "/swagger/index.html", nil)
		w := httptest.NewRecorder()

		handler.ServeHTTP(w, req)

		// Swagger usually redirects or returns 200/404 depending on files.
		// We just verify it doesn't panic.
		if w.Code == http.StatusInternalServerError {
			t.Errorf("Swagger endpoint returned 500")
		}
	})
}

func TestApplicationInitialization(t *testing.T) {
	app := &application{
		port:      8080,
		jwtSecret: "test-secret",
	}

	if app.port != 8080 {
		t.Errorf("Expected port 8080, got %d", app.port)
	}

	if app.jwtSecret != "test-secret" {
		t.Errorf("Expected secret 'test-secret', got %s", app.jwtSecret)
	}
}
