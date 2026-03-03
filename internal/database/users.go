package database

import (
	"context"
	"database/sql"
	"time"
)

type UserModel struct {
	DB *sql.DB
}

type User struct {
	Id       int    `json:"id"`
	Email    string `json:"email"`
	Name     string `json:"name"`
	Password string `json:"-"` // excluded from JSON responses
}

// Insert saves a new user and populates its generated ID via RETURNING.
func (m *UserModel) Insert(user *User) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `INSERT INTO users (email, password, name) VALUES (?, ?, ?) RETURNING id`
	return m.DB.QueryRowContext(ctx, query, user.Email, user.Password, user.Name).Scan(&user.Id)
}

// getUser is a shared helper to fetch a single user by any unique field.
// Returns ErrRecordNotFound if no user matches the query.
func (m *UserModel) getUser(query string, args ...interface{}) (*User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var user User
	err := m.DB.QueryRowContext(ctx, query, args...).
		Scan(&user.Id, &user.Email, &user.Name, &user.Password)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	return &user, nil
}

// Get retrieves a user by ID.
// Returns ErrRecordNotFound if no user exists with the given ID.
func (m *UserModel) Get(id int) (*User, error) {
	return m.getUser("SELECT id, email, name, password FROM users WHERE id = ?", id)
}

// GetByEmail retrieves a user by email address.
// Returns ErrRecordNotFound if no user exists with the given email.
func (m *UserModel) GetByEmail(email string) (*User, error) {
	return m.getUser("SELECT id, email, name, password FROM users WHERE email = ?", email)
}
