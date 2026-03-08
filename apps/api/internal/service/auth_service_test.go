package service

import (
	"context"
	"testing"
	"time"

	"github.com/faction-hub/api/internal/models"
	"github.com/faction-hub/api/internal/repository"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

const (
	testJWTSecret     = "test-jwt-secret-key-for-testing-only-not-secure"
	testNextAuthSecret = "test-nextauth-secret-key-for-testing-only"
	testBotAPIKey     = "test-bot-api-key"
)

// Mock user repository for testing
type mockUserRepository struct{}

func (m *mockUserRepository) Create(ctx context.Context, user *models.User) (*models.User, error) {
	return user, nil
}

func (m *mockUserRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	return nil, nil
}

func (m *mockUserRepository) FindByDiscordID(ctx context.Context, discordID string) (*models.User, error) {
	return nil, nil
}

func (m *mockUserRepository) Update(ctx context.Context, user *models.User) (*models.User, error) {
	return user, nil
}

func (m *mockUserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return nil
}

func (m *mockUserRepository) List(ctx context.Context, page, pageSize int, search string) ([]models.User, *repository.Pagination, error) {
	return nil, nil, nil
}

func (m *mockUserRepository) ListByFaction(ctx context.Context, factionID uuid.UUID) ([]*models.User, error) {
	return nil, nil
}

// Helper to convert mock user to model
type mockUser struct {
	ID        uuid.UUID
	DiscordID string
	Username  string
	AvatarURL string
}

func toModelUser(m *mockUser) *models.User {
	return &models.User{
		ID:        m.ID,
		DiscordID: m.DiscordID,
		Username:  m.Username,
		AvatarURL: m.AvatarURL,
	}
}

func TestValidateNextAuthJWT_Success(t *testing.T) {
	log := zap.NewNop()
	mockUserRepo := &mockUserRepository{}
	authService := NewAuthService(
		mockUserRepo,
		log,
		testJWTSecret,
		testNextAuthSecret,
		testBotAPIKey,
		15,
	)

	// Create a valid NextAuth JWT
	now := time.Now()
	claims := &NextAuthClaims{
		Sub:     "discord-user-123",
		Name:    "TestUser",
		Picture: "https://example.com/avatar.jpg",
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(24 * time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(testNextAuthSecret))
	require.NoError(t, err)

	// Validate the token
	validatedClaims, err := authService.ValidateNextAuthJWT(tokenString)
	require.NoError(t, err)
	assert.Equal(t, "discord-user-123", validatedClaims.Sub)
	assert.Equal(t, "TestUser", validatedClaims.Name)
	assert.Equal(t, "https://example.com/avatar.jpg", validatedClaims.Picture)
}

func TestValidateNextAuthJWT_ExpiredToken(t *testing.T) {
	log := zap.NewNop()
	mockUserRepo := &mockUserRepository{}
	authService := NewAuthService(
		mockUserRepo,
		log,
		testJWTSecret,
		testNextAuthSecret,
		testBotAPIKey,
		15,
	)

	// Create an expired NextAuth JWT
	now := time.Now()
	claims := &NextAuthClaims{
		Sub:     "discord-user-123",
		Name:    "TestUser",
		Picture: "https://example.com/avatar.jpg",
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now.Add(-48 * time.Hour)),
			ExpiresAt: jwt.NewNumericDate(now.Add(-24 * time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(testNextAuthSecret))
	require.NoError(t, err)

	// Try to validate the expired token
	_, err = authService.ValidateNextAuthJWT(tokenString)
	require.Error(t, err)
	appErr, ok := err.(*AppError)
	require.True(t, ok)
	assert.Equal(t, "AUTH_NEXTAUTH_INVALID", appErr.Code)
	assert.Equal(t, 401, appErr.HTTPStatus)
}

func TestValidateNextAuthJWT_InvalidSignature(t *testing.T) {
	log := zap.NewNop()
	mockUserRepo := &mockUserRepository{}
	authService := NewAuthService(
		mockUserRepo,
		log,
		testJWTSecret,
		testNextAuthSecret,
		testBotAPIKey,
		15,
	)

	// Create a JWT signed with a different secret
	now := time.Now()
	claims := &NextAuthClaims{
		Sub:     "discord-user-123",
		Name:    "TestUser",
		Picture: "https://example.com/avatar.jpg",
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(24 * time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte("wrong-secret"))
	require.NoError(t, err)

	// Try to validate with the wrong secret
	_, err = authService.ValidateNextAuthJWT(tokenString)
	require.Error(t, err)
	appErr, ok := err.(*AppError)
	require.True(t, ok)
	assert.Equal(t, "AUTH_NEXTAUTH_INVALID", appErr.Code)
}

func TestIssueAPIToken_Success(t *testing.T) {
	log := zap.NewNop()
	mockUserRepo := &mockUserRepository{}
	authService := NewAuthService(
		mockUserRepo,
		log,
		testJWTSecret,
		testNextAuthSecret,
		testBotAPIKey,
		15,
	)

	userID := uuid.New()
	mockUser := &mockUser{
		ID:        userID,
		DiscordID: "discord-user-123",
		Username:  "testuser",
		AvatarURL: "https://example.com/avatar.jpg",
	}

	// Issue an API token
	tokenString, err := authService.IssueAPIToken(toModelUser(mockUser))
	require.NoError(t, err)
	assert.NotEmpty(t, tokenString)

	// Parse and validate the token
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(testJWTSecret), nil
	})
	require.NoError(t, err)
	assert.True(t, token.Valid)

	claimsData, ok := token.Claims.(*Claims)
	require.True(t, ok)
	assert.Equal(t, userID.String(), claimsData.UserID)
	assert.Equal(t, "discord-user-123", claimsData.DiscordID)
	assert.Equal(t, "testuser", claimsData.Username)
}

func TestValidateJWT_Success(t *testing.T) {
	log := zap.NewNop()
	mockUserRepo := &mockUserRepository{}
	authService := NewAuthService(
		mockUserRepo,
		log,
		testJWTSecret,
		testNextAuthSecret,
		testBotAPIKey,
		15,
	)

	userID := uuid.New()
	now := time.Now()
	claims := &Claims{
		UserID:    userID.String(),
		DiscordID: "discord-user-123",
		Username:  "testuser",
		AvatarURL: "https://example.com/avatar.jpg",
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(15 * time.Minute)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(testJWTSecret))
	require.NoError(t, err)

	// Validate the token
	validatedClaims, err := authService.ValidateJWT(tokenString)
	require.NoError(t, err)
	assert.Equal(t, userID.String(), validatedClaims.UserID)
	assert.Equal(t, "discord-user-123", validatedClaims.DiscordID)
	assert.Equal(t, "testuser", validatedClaims.Username)
}

func TestRefreshToken_Success(t *testing.T) {
	log := zap.NewNop()
	mockUserRepo := &mockUserRepository{}
	authService := NewAuthService(
		mockUserRepo,
		log,
		testJWTSecret,
		testNextAuthSecret,
		testBotAPIKey,
		15,
	)

	userID := uuid.New()
	oldClaims := &Claims{
		UserID:    userID.String(),
		DiscordID: "discord-user-123",
		Username:  "testuser",
		AvatarURL: "https://example.com/avatar.jpg",
	}

	// Refresh the token
	newTokenString, err := authService.RefreshToken(oldClaims)
	require.NoError(t, err)
	assert.NotEmpty(t, newTokenString)

	// Parse and validate the new token
	newClaims := &Claims{}
	token, err := jwt.ParseWithClaims(newTokenString, newClaims, func(token *jwt.Token) (interface{}, error) {
		return []byte(testJWTSecret), nil
	})
	require.NoError(t, err)
	assert.True(t, token.Valid)

	claimsData, ok := token.Claims.(*Claims)
	require.True(t, ok)
	assert.Equal(t, userID.String(), claimsData.UserID)
	assert.Equal(t, "discord-user-123", claimsData.DiscordID)
	// Check expiration is in the future
	assert.True(t, claimsData.ExpiresAt.After(time.Now()))
}

func TestValidateBotAPIKey_Success(t *testing.T) {
	log := zap.NewNop()
	mockUserRepo := &mockUserRepository{}
	authService := NewAuthService(
		mockUserRepo,
		log,
		testJWTSecret,
		testNextAuthSecret,
		testBotAPIKey,
		15,
	)

	err := authService.ValidateBotAPIKey(testBotAPIKey)
	assert.NoError(t, err)
}

func TestValidateBotAPIKey_InvalidKey(t *testing.T) {
	log := zap.NewNop()
	mockUserRepo := &mockUserRepository{}
	authService := NewAuthService(
		mockUserRepo,
		log,
		testJWTSecret,
		testNextAuthSecret,
		testBotAPIKey,
		15,
	)

	err := authService.ValidateBotAPIKey("wrong-key")
	require.Error(t, err)
	appErr, ok := err.(*AppError)
	require.True(t, ok)
	assert.Equal(t, 401, appErr.HTTPStatus)
}

func TestValidateBotAPIKey_EmptyKey(t *testing.T) {
	log := zap.NewNop()
	mockUserRepo := &mockUserRepository{}
	authService := NewAuthService(
		mockUserRepo,
		log,
		testJWTSecret,
		testNextAuthSecret,
		testBotAPIKey,
		15,
	)

	err := authService.ValidateBotAPIKey("")
	require.Error(t, err)
}
