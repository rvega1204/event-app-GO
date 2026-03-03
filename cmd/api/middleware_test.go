package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"rest-api-in-gin/internal/database"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt"
)

func TestAuthMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, models := setupTestDB(t)
	defer db.Close()

	jwtSecret := "test-secret"
	app := &application{
		jwtSecret: jwtSecret,
		models:    models,
	}

	// Create a test user
	testUser := &database.User{Email: "test@example.com", Password: "hash", Name: "Test User"}
	models.Users.Insert(testUser)

	generateToken := func(userID int) string {
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"userId": userID,
			"exp":    time.Now().Add(time.Hour).Unix(),
		})
		s, _ := token.SignedString([]byte(jwtSecret))
		return s
	}

	t.Run("ValidToken", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		token := generateToken(testUser.Id)
		c.Request, _ = http.NewRequest(http.MethodGet, "/", nil)
		c.Request.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))

		handler := app.authMiddleware()
		handler(c)

		if c.IsAborted() {
			t.Errorf("Expected middleware not to abort for valid token")
		}

		userInCtx, exists := c.Get("user")
		if !exists {
			t.Errorf("Expected user to be set in context")
		}
		if userInCtx.(*database.User).Id != testUser.Id {
			t.Errorf("Expected user ID %d, got %d", testUser.Id, userInCtx.(*database.User).Id)
		}
	})

	t.Run("MissingHeader", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request, _ = http.NewRequest(http.MethodGet, "/", nil)

		handler := app.authMiddleware()
		handler(c)

		if !c.IsAborted() {
			t.Errorf("Expected middleware to abort for missing header")
		}
		if w.Code != http.StatusUnauthorized {
			t.Errorf("Expected status 401, got %d", w.Code)
		}
	})

	t.Run("InvalidFormat", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request, _ = http.NewRequest(http.MethodGet, "/", nil)
		c.Request.Header.Set("Authorization", "InvalidFormat token")

		handler := app.authMiddleware()
		handler(c)

		if !c.IsAborted() {
			t.Errorf("Expected middleware to abort for invalid format")
		}
	})

	t.Run("InvalidToken", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request, _ = http.NewRequest(http.MethodGet, "/", nil)
		c.Request.Header.Set("Authorization", "Bearer invalid-token")

		handler := app.authMiddleware()
		handler(c)

		if !c.IsAborted() {
			t.Errorf("Expected middleware to abort for invalid token")
		}
	})
}
