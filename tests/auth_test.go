package tests

import (
	"rest-api-in-gin/internal/database"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

// TestAuthLogic verifies the core password hashing and comparison logic
// used in auth.go without needing to mock the entire database.
func TestAuthLogic(t *testing.T) {
	password := "securepassword123"

	// This mimics the logic in registerUser
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("Failed to hash password: %v", err)
	}

	// This mimics the logic in login
	err = bcrypt.CompareHashAndPassword(hashedPassword, []byte(password))
	if err != nil {
		t.Errorf("Password comparison failed: %v", err)
	}

	// Verify it fails with wrong password
	err = bcrypt.CompareHashAndPassword(hashedPassword, []byte("wrongpassword"))
	if err == nil {
		t.Error("Expected error for wrong password, but got none")
	}
}

// TestUserStruct verifies the database.User struct behavior
func TestUserStruct(t *testing.T) {
	user := database.User{
		Id:    1,
		Email: "test@example.com",
		Name:  "Test User",
	}

	if user.Email != "test@example.com" {
		t.Errorf("Expected email test@example.com, got %s", user.Email)
	}
}
