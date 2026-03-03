package database

import (
	"database/sql"
	"errors"

	_ "modernc.org/sqlite"
)

var ErrRecordNotFound = errors.New("record not found")
var ErrUserNotFound = errors.New("user not found")

type Models struct {
	Users     UserModel
	Events    EventModel
	Attendees AttendeeModel
}

// NewModels returns a new Models struct with the given database connection.
func NewModels(db *sql.DB) Models {
	return Models{
		Users:     UserModel{DB: db},
		Events:    EventModel{DB: db},
		Attendees: AttendeeModel{DB: db},
	}
}
