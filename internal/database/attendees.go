package database

import (
	"context"
	"database/sql"
	"time"
)

type AttendeeModel struct {
	DB *sql.DB
}

type Attendee struct {
	Id      int `json:"id"`
	UserId  int `json:"userId"`
	EventId int `json:"eventId"`
}

// Insert adds a new attendee record and returns it with the generated ID.
func (m *AttendeeModel) Insert(attendee *Attendee) (*Attendee, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `
		INSERT INTO attendees (user_id, event_id)
		VALUES (?, ?)
	`

	result, err := m.DB.ExecContext(ctx, query, attendee.UserId, attendee.EventId)
	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	attendee.Id = int(id)

	return attendee, nil
}

// GetByEventAndAttendee retrieves an attendee record by event and user ID.
// Returns ErrRecordNotFound if no match exists.
func (m *AttendeeModel) GetByEventAndAttendee(eventId, userId int) (*Attendee, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `
		SELECT id, user_id, event_id
		FROM attendees
		WHERE event_id = ? AND user_id = ?
	`

	var attendee Attendee

	err := m.DB.QueryRowContext(ctx, query, eventId, userId).
		Scan(&attendee.Id, &attendee.UserId, &attendee.EventId)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	return &attendee, nil
}

// GetAttendeesByEvent returns all users registered for a given event.
func (m *AttendeeModel) GetAttendeesByEvent(eventId int) ([]*User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `
		SELECT u.id, u.name, u.email
		FROM users u
		JOIN attendees a ON u.id = a.user_id
		WHERE a.event_id = ?
	`

	rows, err := m.DB.QueryContext(ctx, query, eventId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Initialize as empty slice so JSON serializes as [] instead of null
	users := make([]*User, 0)

	for rows.Next() {
		user := &User{}
		if err := rows.Scan(&user.Id, &user.Name, &user.Email); err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

// Delete removes an attendee from an event.
// Returns ErrRecordNotFound if no matching record exists.
func (m *AttendeeModel) Delete(userId, eventId int) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `
		DELETE FROM attendees
		WHERE user_id = ? AND event_id = ?
	`

	result, err := m.DB.ExecContext(ctx, query, userId, eventId)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return ErrRecordNotFound
	}

	return nil
}

// GetEventsByAttendee returns all events a user is registered for.
func (m *AttendeeModel) GetEventsByAttendee(attendeeId int) ([]*Event, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `
		SELECT e.id, e.owner_id, e.name, e.description, e.date, e.location
		FROM events e
		JOIN attendees a ON e.id = a.event_id
		WHERE a.user_id = ?
	`

	rows, err := m.DB.QueryContext(ctx, query, attendeeId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Initialize as empty slice so JSON serializes as [] instead of null
	events := make([]*Event, 0)

	for rows.Next() {
		event := &Event{}
		if err := rows.Scan(
			&event.Id,
			&event.OwnerId,
			&event.Name,
			&event.Description,
			&event.Date,
			&event.Location,
		); err != nil {
			return nil, err
		}
		events = append(events, event)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return events, nil
}
