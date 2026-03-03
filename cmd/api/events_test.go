package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"rest-api-in-gin/internal/database"
	"testing"

	"github.com/gin-gonic/gin"
	_ "modernc.org/sqlite"
)

func TestEventsHandlers(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, models := setupTestDB(t)
	defer db.Close()

	app := &application{
		models: models,
	}

	// Create a test user
	testUser := &database.User{Email: "owner@example.com", Password: "hash", Name: "Owner"}
	err := models.Users.Insert(testUser)
	if err != nil {
		t.Fatalf("Failed to insert test user: %v", err)
	}

	t.Run("CreateEvent", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		eventBody := database.Event{
			Name:        "Test Event",
			Description: "This is a test event description",
			Date:        "2026-03-03",
			Location:    "Test Location",
		}
		jsonBody, _ := json.Marshal(eventBody)
		c.Request, _ = http.NewRequest(http.MethodPost, "/api/v1/events", bytes.NewBuffer(jsonBody))
		c.Request.Header.Set("Content-Type", "application/json")

		// Mock user in context
		c.Set("user", testUser)

		app.createEvent(c)

		if w.Code != http.StatusCreated {
			t.Errorf("Expected status 201, got %d. Body: %s", w.Code, w.Body.String())
		}

		var created database.Event
		json.Unmarshal(w.Body.Bytes(), &created)
		if created.Name != eventBody.Name || created.OwnerId != testUser.Id {
			t.Errorf("Expected event name %s and owner %d, got %s and %d", eventBody.Name, testUser.Id, created.Name, created.OwnerId)
		}
	})

	t.Run("GetEventByID", func(t *testing.T) {
		// First, ensure an event exists
		event := &database.Event{OwnerId: testUser.Id, Name: "Existing", Description: "Desc", Date: "2026-04-01", Location: "Loc"}
		models.Events.Insert(event)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Params = []gin.Param{{Key: "id", Value: "1"}}

		app.getEventByID(c)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}
	})

	t.Run("GetAllEvents", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		app.getAllEvents(c)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		var events []*database.Event
		json.Unmarshal(w.Body.Bytes(), &events)
		if len(events) < 1 {
			t.Errorf("Expected at least 1 event, got %d", len(events))
		}
	})
}
