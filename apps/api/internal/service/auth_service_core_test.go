package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/faction-hub/api/internal/config"
	"github.com/faction-hub/api/internal/models"
	"github.com/faction-hub/api/internal/service"
	"github.com/faction-hub/api/tests/mocks"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap/zaptest"
)

func TestAuthService_ValidateNextAuthJWT(t *testing.T) {
	cfg := &config.Config{
		NextAuthSecret: "test-nextauth-secret",
	}
	mockUserRepo := new(mocks.MockUserRepository)
	logger := zaptest.NewLogger(t)
	authService := service.NewAuthService(mockUserRepo, logger, cfg.JWTSecret, cfg.NextAuthSecret, cfg.BotAPIKey, cfg.APITokenExpiration)

	t.Run("Valid NextAuth JWT", func(t *testing.T) {
		// Create a valid NextAuth token
		claims := &service.NextAuthClaims{
			Sub:     "123456789",
			Name:    "testuser",
			Picture: "https://cdn.discordapp.com/avatars/123456789/test.png",
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
				IssuedAt:  jwt.NewNumericDate(time.Now()),
			},
		}

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		tokenString, err := token.SignedString([]byte(cfg.NextAuthSecret))
		assert.NoError(t, err)

		// Validate token
		parsedClaims, err := authService.ValidateNextAuthJWT(tokenString)
		assert.NoError(t, err)
		assert.NotNil(t, parsedClaims)
		assert.Equal(t, "123456789", parsedClaims.Sub)
		assert.Equal(t, "testuser", parsedClaims.Name)
	})

	t.Run("Invalid Signature", func(t *testing.T) {
		claims := &service.NextAuthClaims{
			Sub:  "123456789",
			Name: "testuser",
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			},
		}

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		tokenString, _ := token.SignedString([]byte("wrong-secret"))

		_, err := authService.ValidateNextAuthJWT(tokenString)
		assert.Error(t, err)
	})

	t.Run("Expired Token", func(t *testing.T) {
		claims := &service.NextAuthClaims{
			Sub:  "123456789",
			Name: "testuser",
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(-1 * time.Hour)), // Expired
				IssuedAt:  jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
			},
		}

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		tokenString, _ := token.SignedString([]byte(cfg.NextAuthSecret))

		_, err := authService.ValidateNextAuthJWT(tokenString)
		assert.Error(t, err)
	})

	t.Run("Malformed Token", func(t *testing.T) {
		_, err := authService.ValidateNextAuthJWT("not-a-valid-jwt")
		assert.Error(t, err)
	})
}

func TestAuthService_ValidateJWT(t *testing.T) {
	cfg := &config.Config{
		JWTSecret: "test-jwt-secret",
	}
	mockUserRepo := new(mocks.MockUserRepository)
	logger := zaptest.NewLogger(t)
	authService := service.NewAuthService(mockUserRepo, logger, cfg.JWTSecret, cfg.NextAuthSecret, cfg.BotAPIKey, cfg.APITokenExpiration)

	t.Run("Valid API JWT", func(t *testing.T) {
		userID := uuid.New()
		claims := &service.Claims{
			UserID:    userID.String(),
			DiscordID: "123456789",
			Username:  "testuser",
			AvatarURL: "https://cdn.discordapp.com/avatars/123456789/test.png",
			RegisteredClaims: jwt.RegisteredClaims{
				Subject:   userID.String(),
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
				Issuer:    "faction-hub",
				IssuedAt:  jwt.NewNumericDate(time.Now()),
			},
		}

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		tokenString, err := token.SignedString([]byte(cfg.JWTSecret))
		assert.NoError(t, err)

		parsedClaims, err := authService.ValidateJWT(tokenString)
		assert.NoError(t, err)
		assert.NotNil(t, parsedClaims)
		assert.Equal(t, userID.String(), parsedClaims.UserID)
		assert.Equal(t, "testuser", parsedClaims.Username)
	})

	t.Run("Wrong Secret", func(t *testing.T) {
		claims := &service.Claims{
			UserID:    uuid.New().String(),
			DiscordID: "123456789",
			Username:  "testuser",
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			},
		}

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		tokenString, _ := token.SignedString([]byte("wrong-secret"))

		_, err := authService.ValidateJWT(tokenString)
		assert.Error(t, err)
	})
}

func TestAuthService_ValidateBotAPIKey(t *testing.T) {
	cfg := &config.Config{
		BotAPIKey: "valid-bot-key",
	}
	mockUserRepo := new(mocks.MockUserRepository)
	logger := zaptest.NewLogger(t)
	authService := service.NewAuthService(mockUserRepo, logger, cfg.JWTSecret, cfg.NextAuthSecret, cfg.BotAPIKey, cfg.APITokenExpiration)

	t.Run("Valid Bot API Key", func(t *testing.T) {
		err := authService.ValidateBotAPIKey("valid-bot-key")
		assert.NoError(t, err)
	})

	t.Run("Invalid Bot API Key", func(t *testing.T) {
		err := authService.ValidateBotAPIKey("wrong-bot-key")
		assert.Error(t, err)
	})

	t.Run("Empty Bot API Key", func(t *testing.T) {
		err := authService.ValidateBotAPIKey("")
		assert.Error(t, err)
	})
}

func TestAuthService_GetOrCreateUser(t *testing.T) {
	cfg := &config.Config{
		JWTSecret: "test-jwt-secret",
	}
	mockUserRepo := new(mocks.MockUserRepository)
	logger := zaptest.NewLogger(t)
	authService := service.NewAuthService(mockUserRepo, logger, cfg.JWTSecret, cfg.NextAuthSecret, cfg.BotAPIKey, cfg.APITokenExpiration)

	t.Run("User Exists - Update", func(t *testing.T) {
		ctx := context.Background()
		existingUser := &models.User{
			ID:        uuid.New(),
			DiscordID: "123456789",
			Username:  "oldusername",
			AvatarURL: "https://old-avatar.png",
		}

		mockUserRepo.On("FindByDiscordID", ctx, "123456789").Return(existingUser, nil).Once()
		mockUserRepo.On("Update", ctx, mock.MatchedBy(func(u *models.User) bool {
			return u.ID == existingUser.ID && u.Username == "newusername"
		})).Return(existingUser, nil).Once()

		user, err := authService.GetOrCreateUser("123456789", "newusername", "https://new-avatar.png")
		assert.NoError(t, err)
		assert.NotNil(t, user)
		assert.Equal(t, existingUser.ID, user.ID)

		mockUserRepo.AssertExpectations(t)
	})

	t.Run("User Does Not Exist - Create", func(t *testing.T) {
		ctx := context.Background()
		newUser := &models.User{
			ID:        uuid.New(),
			DiscordID: "987654321",
			Username:  "newuser",
			AvatarURL: "https://avatar.png",
			GlobalRole: "user",
		}

		mockUserRepo.On("FindByDiscordID", ctx, "987654321").Return(nil, nil).Once()
		mockUserRepo.On("Create", ctx, mock.MatchedBy(func(u *models.User) bool {
			return u.DiscordID == "987654321" && u.Username == "newuser"
		})).Return(newUser, nil).Once()

		user, err := authService.GetOrCreateUser("987654321", "newuser", "https://avatar.png")
		assert.NoError(t, err)
		assert.NotNil(t, user)
		assert.Equal(t, "987654321", user.DiscordID)

		mockUserRepo.AssertExpectations(t)
	})
}

func TestAuthService_IssueAPIToken(t *testing.T) {
	cfg := &config.Config{
		JWTSecret:          "test-jwt-secret",
		APITokenExpiration: 15, // 15 minutes
	}
	mockUserRepo := new(mocks.MockUserRepository)
	logger := zaptest.NewLogger(t)
	authService := service.NewAuthService(mockUserRepo, logger, cfg.JWTSecret, cfg.NextAuthSecret, cfg.BotAPIKey, cfg.APITokenExpiration)

	t.Run("Issue Token for User", func(t *testing.T) {
		user := &models.User{
			ID:        uuid.New(),
			DiscordID: "123456789",
			Username:  "testuser",
			AvatarURL: "https://avatar.png",
		}

		tokenString, err := authService.IssueAPIToken(user)
		assert.NoError(t, err)
		assert.NotEmpty(t, tokenString)

		// Validate the token
		token, err := jwt.ParseWithClaims(tokenString, &service.Claims{}, func(token *jwt.Token) (interface{}, error) {
			return []byte(cfg.JWTSecret), nil
		})
		assert.NoError(t, err)
		assert.True(t, token.Valid)

		claims, ok := token.Claims.(*service.Claims)
		assert.True(t, ok)
		assert.Equal(t, user.ID.String(), claims.UserID)
		assert.Equal(t, user.Username, claims.Username)
	})
}
