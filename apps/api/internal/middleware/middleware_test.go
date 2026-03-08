package middleware_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/barekit/golang-boilerplate/internal/middleware"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockJWTService is a mock implementation of service.JWTService
type MockJWTService struct {
	mock.Mock
}

func (m *MockJWTService) GenerateToken(userID uint, role string) (string, error) {
	args := m.Called(userID, role)
	return args.String(0), args.Error(1)
}

func (m *MockJWTService) ValidateToken(tokenString string) (*jwt.Token, error) {
	args := m.Called(tokenString)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*jwt.Token), args.Error(1)
}

func TestAuthMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Success", func(t *testing.T) {
		mockJWT := new(MockJWTService)
		mw := middleware.NewMiddleware(mockJWT)

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"user_id": float64(1),
			"role":    "User",
		})
		token.Valid = true
		mockJWT.On("ValidateToken", "valid_token").Return(token, nil)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request, _ = http.NewRequest("GET", "/", nil)
		c.Request.Header.Set("Authorization", "Bearer valid_token")

		mw.AuthMiddleware()(c)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.False(t, c.IsAborted())

		userID, _ := c.Get("user_id")
		assert.Equal(t, float64(1), userID)

		role, _ := c.Get("role")
		assert.Equal(t, "User", role)
	})

	t.Run("MissingToken", func(t *testing.T) {
		mockJWT := new(MockJWTService)
		mw := middleware.NewMiddleware(mockJWT)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request, _ = http.NewRequest("GET", "/", nil)

		mw.AuthMiddleware()(c)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
		assert.True(t, c.IsAborted())
	})

	t.Run("InvalidToken", func(t *testing.T) {
		mockJWT := new(MockJWTService)
		mw := middleware.NewMiddleware(mockJWT)

		mockJWT.On("ValidateToken", "invalid_token").Return(nil, errors.New("invalid token"))

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request, _ = http.NewRequest("GET", "/", nil)
		c.Request.Header.Set("Authorization", "Bearer invalid_token")

		mw.AuthMiddleware()(c)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
		assert.True(t, c.IsAborted())
	})
}

func TestRBACMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mw := middleware.NewMiddleware(nil) // JWTService not needed for RBAC part directly if context is set

	t.Run("Authorized", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Set("role", "Admin")

		mw.RBACMiddleware("User")(c)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.False(t, c.IsAborted())
	})

	t.Run("Unauthorized", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Set("role", "User")

		mw.RBACMiddleware("Admin")(c)

		assert.Equal(t, http.StatusForbidden, w.Code)
		assert.True(t, c.IsAborted())
	})

	t.Run("NoRole", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		mw.RBACMiddleware("User")(c)

		assert.Equal(t, http.StatusForbidden, w.Code)
		assert.True(t, c.IsAborted())
	})
}
