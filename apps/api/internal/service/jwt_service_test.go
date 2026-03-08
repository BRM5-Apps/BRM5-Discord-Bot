package service_test

import (
	"testing"
	"time"

	"github.com/barekit/golang-boilerplate/internal/config"
	"github.com/barekit/golang-boilerplate/internal/service"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
)

func TestJWTService(t *testing.T) {
	cfg := &config.Config{
		JWT: config.JWTConfig{
			Secret: "test_secret",
		},
	}

	jwtService := service.NewJWTService(cfg)

	t.Run("GenerateToken", func(t *testing.T) {
		token, err := jwtService.GenerateToken(1, "User")
		assert.NoError(t, err)
		assert.NotEmpty(t, token)
	})

	t.Run("ValidateToken", func(t *testing.T) {
		tokenString, _ := jwtService.GenerateToken(1, "User")
		token, err := jwtService.ValidateToken(tokenString)
		assert.NoError(t, err)
		assert.NotNil(t, token)
		assert.True(t, token.Valid)

		claims, ok := token.Claims.(jwt.MapClaims)
		assert.True(t, ok)
		assert.Equal(t, float64(1), claims["user_id"])
		assert.Equal(t, "User", claims["role"])
	})

	t.Run("ValidateToken_Invalid", func(t *testing.T) {
		_, err := jwtService.ValidateToken("invalid_token")
		assert.Error(t, err)
	})

	t.Run("ValidateToken_Expired", func(t *testing.T) {
		// Manually create an expired token
		claims := &service.CustomClaims{
			UserID: 1,
			Role:   "User",
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(-1 * time.Hour)),
				Issuer:    "golang-boilerplate",
			},
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		tokenString, _ := token.SignedString([]byte("test_secret"))

		_, err := jwtService.ValidateToken(tokenString)
		assert.Error(t, err)
	})
}
