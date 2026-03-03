package main

import (
	"net/http/httptest"
	"rest-api-in-gin/internal/database"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestGetUserFromContext(t *testing.T) {
	gin.SetMode(gin.TestMode)
	app := &application{}

	t.Run("UserExists", func(t *testing.T) {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		expectedUser := &database.User{Id: 1, Email: "test@example.com"}
		c.Set("user", expectedUser)

		user := app.getUserFromContext(c)

		if user.Id != expectedUser.Id || user.Email != expectedUser.Email {
			t.Errorf("Expected user %v, got %v", expectedUser, user)
		}
	})

	t.Run("UserDoesNotExist", func(t *testing.T) {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())

		user := app.getUserFromContext(c)

		if user == nil {
			t.Fatal("Expected non-nil empty user, got nil")
		}
		if user.Id != 0 || user.Email != "" {
			t.Errorf("Expected empty user, got %v", user)
		}
	})

	t.Run("WrongTypeInContext", func(t *testing.T) {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Set("user", "not-a-user-struct")

		user := app.getUserFromContext(c)

		if user == nil {
			t.Fatal("Expected non-nil empty user, got nil")
		}
		if user.Id != 0 || user.Email != "" {
			t.Errorf("Expected empty user, got %v", user)
		}
	})
}
