package database

import (
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

func setupTestDB(t *testing.T) (*sql.DB, Models) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("Failed to open in-memory database: %v", err)
	}

	// Create tables
	_, err = db.Exec(`
		CREATE TABLE users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			email TEXT UNIQUE NOT NULL,
			password TEXT NOT NULL,
			name TEXT NOT NULL
		);
		CREATE TABLE events (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			owner_id INTEGER NOT NULL,
			name TEXT NOT NULL,
			description TEXT NOT NULL,
			date TEXT NOT NULL,
			location TEXT NOT NULL,
			FOREIGN KEY (owner_id) REFERENCES users(id)
		);
		CREATE TABLE attendees (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			event_id INTEGER NOT NULL,
			FOREIGN KEY (user_id) REFERENCES users(id),
			FOREIGN KEY (event_id) REFERENCES events(id)
		);
	`)
	if err != nil {
		t.Fatalf("Failed to create tables: %v", err)
	}

	return db, NewModels(db)
}

func TestUserModel(t *testing.T) {
	db, models := setupTestDB(t)
	defer db.Close()

	user := &User{Email: "test@example.com", Password: "hash", Name: "Test User"}

	t.Run("Insert", func(t *testing.T) {
		err := models.Users.Insert(user)
		if err != nil {
			t.Fatalf("Failed to insert user: %v", err)
		}
		if user.Id == 0 {
			t.Error("Expected user ID to be set")
		}
	})

	t.Run("GetByEmail", func(t *testing.T) {
		got, err := models.Users.GetByEmail(user.Email)
		if err != nil {
			t.Fatalf("Failed to get user by email: %v", err)
		}
		if got.Id != user.Id {
			t.Errorf("Expected ID %d, got %d", user.Id, got.Id)
		}
	})

	t.Run("GetByID", func(t *testing.T) {
		got, err := models.Users.Get(user.Id)
		if err != nil {
			t.Fatalf("Failed to get user by ID: %v", err)
		}
		if got.Email != user.Email {
			t.Errorf("Expected email %s, got %s", user.Email, got.Email)
		}
	})

	t.Run("GetNonExistent", func(t *testing.T) {
		_, err := models.Users.Get(999)
		if err != ErrRecordNotFound {
			t.Errorf("Expected ErrRecordNotFound, got %v", err)
		}
	})
}

func TestEventModel(t *testing.T) {
	db, models := setupTestDB(t)
	defer db.Close()

	user := &User{Email: "owner@example.com", Password: "hash", Name: "Owner"}
	models.Users.Insert(user)

	event := &Event{
		OwnerId:     user.Id,
		Name:        "Test Event",
		Description: "A description",
		Date:        "2026-03-03",
		Location:    "Home",
	}

	t.Run("Insert", func(t *testing.T) {
		err := models.Events.Insert(event)
		if err != nil {
			t.Fatalf("Failed to insert event: %v", err)
		}
		if event.Id == 0 {
			t.Error("Expected event ID to be set")
		}
	})

	t.Run("GetAll", func(t *testing.T) {
		events, err := models.Events.GetAll()
		if err != nil {
			t.Fatalf("Failed to get all events: %v", err)
		}
		if len(events) != 1 {
			t.Errorf("Expected 1 event, got %d", len(events))
		}
	})

	t.Run("Update", func(t *testing.T) {
		event.Name = "Updated Name"
		err := models.Events.Update(event)
		if err != nil {
			t.Fatalf("Failed to update event: %v", err)
		}

		got, _ := models.Events.Get(event.Id)
		if got.Name != "Updated Name" {
			t.Errorf("Expected name Updated Name, got %s", got.Name)
		}
	})

	t.Run("Delete", func(t *testing.T) {
		err := models.Events.Delete(event.Id)
		if err != nil {
			t.Fatalf("Failed to delete event: %v", err)
		}

		_, err = models.Events.Get(event.Id)
		if err != ErrRecordNotFound {
			t.Errorf("Expected ErrRecordNotFound after delete, got %v", err)
		}
	})
}

func TestAttendeeModel(t *testing.T) {
	db, models := setupTestDB(t)
	defer db.Close()

	userA := &User{Email: "a@example.com", Password: "h", Name: "A"}
	userB := &User{Email: "b@example.com", Password: "h", Name: "B"}
	models.Users.Insert(userA)
	models.Users.Insert(userB)

	event := &Event{OwnerId: userA.Id, Name: "E", Description: "D", Date: "2026-01-01", Location: "L"}
	models.Events.Insert(event)

	t.Run("Insert", func(t *testing.T) {
		attendee := &Attendee{UserId: userB.Id, EventId: event.Id}
		_, err := models.Attendees.Insert(attendee)
		if err != nil {
			t.Fatalf("Failed to insert attendee: %v", err)
		}
		if attendee.Id == 0 {
			t.Error("Expected attendee ID to be set")
		}
	})

	t.Run("GetAttendeesByEvent", func(t *testing.T) {
		users, err := models.Attendees.GetAttendeesByEvent(event.Id)
		if err != nil {
			t.Fatalf("Failed to get attendees: %v", err)
		}
		if len(users) != 1 || users[0].Id != userB.Id {
			t.Errorf("Expected 1 attendee with ID %d, got %v", userB.Id, users)
		}
	})

	t.Run("GetEventsByAttendee", func(t *testing.T) {
		events, err := models.Attendees.GetEventsByAttendee(userB.Id)
		if err != nil {
			t.Fatalf("Failed to get events for attendee: %v", err)
		}
		if len(events) != 1 || events[0].Id != event.Id {
			t.Errorf("Expected 1 event with ID %d, got %v", event.Id, events)
		}
	})

	t.Run("Delete", func(t *testing.T) {
		err := models.Attendees.Delete(userB.Id, event.Id)
		if err != nil {
			t.Fatalf("Failed to delete attendee: %v", err)
		}

		_, err = models.Attendees.GetByEventAndAttendee(event.Id, userB.Id)
		if err != ErrRecordNotFound {
			t.Errorf("Expected ErrRecordNotFound after delete, got %v", err)
		}
	})
}
