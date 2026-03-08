package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/faction-hub/api/internal/middleware"
	"github.com/faction-hub/api/internal/models"
	"github.com/faction-hub/api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockAuthService implements service.AuthService for testing
type MockAuthService struct {
	mock.Mock
}

func (m *MockAuthService) ValidateNextAuthJWT(tokenString string) (*service.NextAuthClaims, error) {
	args := m.Called(tokenString)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*service.NextAuthClaims), args.Error(1)
}

func (m *MockAuthService) ValidateJWT(tokenString string) (*service.Claims, error) {
	args := m.Called(tokenString)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*service.Claims), args.Error(1)
}

func (m *MockAuthService) ValidateBotAPIKey(key string) error {
	args := m.Called(key)
	return args.Error(0)
}

func (m *MockAuthService) GetOrCreateUser(discordID, username, avatarURL string) (*models.User, error) {
	args := m.Called(discordID, username, avatarURL)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockAuthService) IssueAPIToken(user *models.User) (string, error) {
	args := m.Called(user)
	return args.String(0), args.Error(1)
}

func (m *MockAuthService) RefreshToken(claims *service.Claims) (string, error) {
	args := m.Called(claims)
	return args.String(0), args.Error(1)
}

func TestAuthMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Success", func(t *testing.T) {
		mockAuth := new(MockAuthService)
		authMw := middleware.NewAuthMiddleware(mockAuth)

		userID := uuid.New()
		claims := &service.Claims{
			UserID:    userID.String(),
			DiscordID: "123456789",
			Username:  "testuser",
			AvatarURL: "https://cdn.discordapp.com/avatars/test.png",
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
				IssuedAt:  jwt.NewNumericDate(time.Now()),
			},
		}

		user := &models.User{
			ID:        userID,
			DiscordID: "123456789",
			Username:  "testuser",
		}

		mockAuth.On("ValidateJWT", "valid_token").Return(claims, nil)
		mockAuth.On("GetOrCreateUser", "123456789", "testuser", "https://cdn.discordapp.com/avatars/test.png").Return(user, nil)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request, _ = http.NewRequest("GET", "/", nil)
		c.Request.Header.Set("Authorization", "Bearer valid_token")

		authMw.Handler()(c)

		assert.False(t, c.IsAborted())

		uid, _ := c.Get("user_id")
		assert.Equal(t, userID.String(), uid)

		discordID, _ := c.Get("discord_id")
		assert.Equal(t, "123456789", discordID)
	})

	t.Run("MissingToken", func(t *testing.T) {
		mockAuth := new(MockAuthService)
		authMw := middleware.NewAuthMiddleware(mockAuth)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request, _ = http.NewRequest("GET", "/", nil)

		authMw.Handler()(c)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
		assert.True(t, c.IsAborted())
	})

	t.Run("InvalidToken", func(t *testing.T) {
		mockAuth := new(MockAuthService)
		authMw := middleware.NewAuthMiddleware(mockAuth)

		mockAuth.On("ValidateJWT", "invalid_token").Return(nil, service.Unauthorized("AUTH_TOKEN_INVALID", "invalid"))

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request, _ = http.NewRequest("GET", "/", nil)
		c.Request.Header.Set("Authorization", "Bearer invalid_token")

		authMw.Handler()(c)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
		assert.True(t, c.IsAborted())
	})
}
