package handler_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/barekit/golang-boilerplate/internal/handler"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockAuthService is a mock implementation of service.AuthService
type MockAuthService struct {
	mock.Mock
}

func (m *MockAuthService) Login(email, password string) (string, error) {
	args := m.Called(email, password)
	return args.String(0), args.Error(1)
}

func (m *MockAuthService) Register(email, password string) error {
	args := m.Called(email, password)
	return args.Error(0)
}

func TestAuthHandler_Login(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Success", func(t *testing.T) {
		mockAuth := new(MockAuthService)
		h := handler.NewAuthHandler(mockAuth)

		mockAuth.On("Login", "test@example.com", "password").Return("valid_token", nil)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		reqBody := handler.LoginRequest{
			Email:    "test@example.com",
			Password: "password",
		}
		jsonBody, _ := json.Marshal(reqBody)
		c.Request, _ = http.NewRequest("POST", "/auth/login", bytes.NewBuffer(jsonBody))

		h.Login(c)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "valid_token")
	})

	t.Run("InvalidCredentials", func(t *testing.T) {
		mockAuth := new(MockAuthService)
		h := handler.NewAuthHandler(mockAuth)

		mockAuth.On("Login", "test@example.com", "wrong_password").Return("", errors.New("invalid credentials"))

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		reqBody := handler.LoginRequest{
			Email:    "test@example.com",
			Password: "wrong_password",
		}
		jsonBody, _ := json.Marshal(reqBody)
		c.Request, _ = http.NewRequest("POST", "/auth/login", bytes.NewBuffer(jsonBody))

		h.Login(c)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("BadRequest", func(t *testing.T) {
		mockAuth := new(MockAuthService)
		h := handler.NewAuthHandler(mockAuth)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		c.Request, _ = http.NewRequest("POST", "/auth/login", bytes.NewBuffer([]byte("invalid json")))

		h.Login(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestAuthHandler_Register(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Success", func(t *testing.T) {
		mockAuth := new(MockAuthService)
		h := handler.NewAuthHandler(mockAuth)

		mockAuth.On("Register", "test@example.com", "password").Return(nil)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		reqBody := handler.RegisterRequest{
			Email:    "test@example.com",
			Password: "password",
		}
		jsonBody, _ := json.Marshal(reqBody)
		c.Request, _ = http.NewRequest("POST", "/auth/register", bytes.NewBuffer(jsonBody))

		h.Register(c)

		assert.Equal(t, http.StatusCreated, w.Code)
	})

	t.Run("EmailAlreadyExists", func(t *testing.T) {
		mockAuth := new(MockAuthService)
		h := handler.NewAuthHandler(mockAuth)

		mockAuth.On("Register", "test@example.com", "password").Return(errors.New("email already exists"))

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		reqBody := handler.RegisterRequest{
			Email:    "test@example.com",
			Password: "password",
		}
		jsonBody, _ := json.Marshal(reqBody)
		c.Request, _ = http.NewRequest("POST", "/auth/register", bytes.NewBuffer(jsonBody))

		h.Register(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}
