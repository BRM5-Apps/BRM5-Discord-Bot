package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/faction-hub/api/internal/dto/request"
	"github.com/faction-hub/api/internal/models"
	"github.com/faction-hub/api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockAuthService is a mock implementation of service.AuthService for testing.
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

func TestDiscordAuth_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockAuth := new(MockAuthService)
	handler := NewAuthHandler(mockAuth)

	// Setup mocks
	nextAuthClaims := &service.NextAuthClaims{
		Sub:     "123456789",
		Name:    "testuser",
		Picture: "https://example.com/avatar.jpg",
	}
	testUser := &models.User{
		ID:        uuid.New(),
		DiscordID: "123456789",
		Username:  "testuser",
		AvatarURL: "https://example.com/avatar.jpg",
	}

	mockAuth.On("ValidateNextAuthJWT", "valid_nextauth_token").Return(nextAuthClaims, nil)
	mockAuth.On("GetOrCreateUser", "123456789", "testuser", "https://example.com/avatar.jpg").Return(testUser, nil)
	mockAuth.On("IssueAPIToken", testUser).Return("valid_api_token", nil)

	// Create request
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	reqBody := request.DiscordAuthRequest{
		Code: "valid_nextauth_token",
	}
	jsonBody, _ := json.Marshal(reqBody)
	c.Request, _ = http.NewRequest("POST", "/auth/discord", bytes.NewBuffer(jsonBody))
	c.Request.Header.Set("Content-Type", "application/json")

	// Execute handler
	handler.DiscordAuth(c)

	// Verify response
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "valid_api_token")
	assert.Contains(t, w.Body.String(), "testuser")

	mockAuth.AssertExpectations(t)
}

func TestDiscordAuth_InvalidToken(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockAuth := new(MockAuthService)
	handler := NewAuthHandler(mockAuth)

	mockAuth.On("ValidateNextAuthJWT", "invalid_token").
		Return(nil, service.Unauthorized("AUTH_NEXTAUTH_INVALID", "invalid nextauth jwt"))

	// Create request
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	reqBody := request.DiscordAuthRequest{
		Code: "invalid_token",
	}
	jsonBody, _ := json.Marshal(reqBody)
	c.Request, _ = http.NewRequest("POST", "/auth/discord", bytes.NewBuffer(jsonBody))
	c.Request.Header.Set("Content-Type", "application/json")

	// Execute handler
	handler.DiscordAuth(c)

	// Verify response
	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "invalid")

	mockAuth.AssertExpectations(t)
}

func TestDiscordAuth_BadRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockAuth := new(MockAuthService)
	handler := NewAuthHandler(mockAuth)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	c.Request, _ = http.NewRequest("POST", "/auth/discord", bytes.NewBuffer([]byte("invalid json")))
	c.Request.Header.Set("Content-Type", "application/json")

	handler.DiscordAuth(c)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "invalid request body")
}

func TestRefreshToken_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockAuth := new(MockAuthService)
	handler := NewAuthHandler(mockAuth)

	claims := &service.Claims{
		UserID:    uuid.New().String(),
		DiscordID: "123456789",
		Username:  "testuser",
		AvatarURL: "https://example.com/avatar.jpg",
	}

	mockAuth.On("ValidateJWT", "old_token").Return(claims, nil)
	mockAuth.On("RefreshToken", claims).Return("new_token", nil)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	reqBody := request.RefreshTokenRequest{
		Token: "old_token",
	}
	jsonBody, _ := json.Marshal(reqBody)
	c.Request, _ = http.NewRequest("POST", "/auth/refresh", bytes.NewBuffer(jsonBody))
	c.Request.Header.Set("Content-Type", "application/json")

	handler.Refresh(c)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "new_token")

	mockAuth.AssertExpectations(t)
}

func TestRefreshToken_InvalidToken(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockAuth := new(MockAuthService)
	handler := NewAuthHandler(mockAuth)

	mockAuth.On("ValidateJWT", "invalid_token").
		Return(nil, service.Unauthorized("AUTH_TOKEN_INVALID", "invalid or expired token"))

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	reqBody := request.RefreshTokenRequest{
		Token: "invalid_token",
	}
	jsonBody, _ := json.Marshal(reqBody)
	c.Request, _ = http.NewRequest("POST", "/auth/refresh", bytes.NewBuffer(jsonBody))
	c.Request.Header.Set("Content-Type", "application/json")

	handler.Refresh(c)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "invalid")

	mockAuth.AssertExpectations(t)
}

func TestMe_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockAuth := new(MockAuthService)
	handler := NewAuthHandler(mockAuth)

	testUser := &models.User{
		ID:        uuid.New(),
		DiscordID: "123456789",
		Username:  "testuser",
		AvatarURL: "https://example.com/avatar.jpg",
	}

	claims := &service.Claims{
		UserID:    testUser.ID.String(),
		DiscordID: testUser.DiscordID,
		Username:  testUser.Username,
		AvatarURL: testUser.AvatarURL,
	}

	mockAuth.On("ValidateJWT", "valid_token").Return(claims, nil)
	mockAuth.On("GetOrCreateUser", "123456789", "testuser", "https://example.com/avatar.jpg").Return(testUser, nil)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	c.Request, _ = http.NewRequest("GET", "/auth/me", nil)
	c.Request.Header.Set("Authorization", "Bearer valid_token")

	handler.Me(c)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "testuser")
	assert.Contains(t, w.Body.String(), "123456789")

	mockAuth.AssertExpectations(t)
}

func TestMe_MissingToken(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockAuth := new(MockAuthService)
	handler := NewAuthHandler(mockAuth)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	c.Request, _ = http.NewRequest("GET", "/auth/me", nil)

	handler.Me(c)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "authorization")
}

func TestMe_InvalidToken(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockAuth := new(MockAuthService)
	handler := NewAuthHandler(mockAuth)

	mockAuth.On("ValidateJWT", "invalid_token").
		Return(nil, service.Unauthorized("AUTH_TOKEN_INVALID", "invalid or expired token"))

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	c.Request, _ = http.NewRequest("GET", "/auth/me", nil)
	c.Request.Header.Set("Authorization", "Bearer invalid_token")

	handler.Me(c)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "invalid")

	mockAuth.AssertExpectations(t)
}
