package middleware

import (
	"net/http"
	"strings"

	"github.com/faction-hub/api/internal/service"
	"github.com/gin-gonic/gin"
	apiresponse "github.com/faction-hub/api/pkg/response"
)

// AuthMiddleware validates JWT and enriches request context with authenticated user data.
type AuthMiddleware struct {
	authService service.AuthService
}

func NewAuthMiddleware(authService service.AuthService) AuthMiddleware {
	return AuthMiddleware{authService: authService}
}

// Handler returns a Gin middleware function that validates JWT tokens.
// Expects "Bearer <token>" in the Authorization header.
// Sets context values for: user_id, discord_id, username, jwt_exp, jwt_iat.
// Returns 401 if token is missing, invalid, or user cannot be loaded.
func (m AuthMiddleware) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			apiresponse.Error(c, http.StatusUnauthorized, "AUTH_TOKEN_REQUIRED", "missing authorization header")
			c.Abort()
			return
		}

		// Extract Bearer token
		const bearerPrefix = "Bearer "
		if !strings.HasPrefix(authHeader, bearerPrefix) {
			apiresponse.Error(c, http.StatusUnauthorized, "AUTH_TOKEN_INVALID", "invalid authorization format")
			c.Abort()
			return
		}

		tokenString := strings.TrimSpace(authHeader[len(bearerPrefix):])
		if tokenString == "" {
			apiresponse.Error(c, http.StatusUnauthorized, "AUTH_TOKEN_REQUIRED", "missing bearer token")
			c.Abort()
			return
		}

		// Try validating as API token first (issued by our service)
		claims, err := m.authService.ValidateJWT(tokenString)
		if err != nil {
			apiresponse.Error(c, http.StatusUnauthorized, "AUTH_TOKEN_INVALID", "invalid or expired token")
			c.Abort()
			return
		}

		if claims.DiscordID == "" {
			apiresponse.Error(c, http.StatusUnauthorized, "AUTH_CLAIMS_INVALID", "token claims are invalid")
			c.Abort()
			return
		}

		// Ensure user exists in database
		user, err := m.authService.GetOrCreateUser(claims.DiscordID, claims.Username, claims.AvatarURL)
		if err != nil {
			apiresponse.Error(c, http.StatusUnauthorized, "AUTH_USER_LOAD_FAILED", "unable to resolve authenticated user")
			c.Abort()
			return
		}

		// Enrich context with authenticated user information
		c.Set("user_id", user.ID.String())
		c.Set("discord_id", user.DiscordID)
		c.Set("username", user.Username)
		c.Set("jwt_exp", claims.ExpiresAt)
		c.Set("jwt_iat", claims.IssuedAt)
		c.Next()
	}
}
