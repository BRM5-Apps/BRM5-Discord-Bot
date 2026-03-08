package handler

import (
	"net/http"
	"strings"

	dtoreq "github.com/faction-hub/api/internal/dto/request"
	dtoresp "github.com/faction-hub/api/internal/dto/response"
	"github.com/faction-hub/api/internal/service"
	"github.com/gin-gonic/gin"
	apiresponse "github.com/faction-hub/api/pkg/response"
)

type AuthHandler struct {
	authService service.AuthService
}

func NewAuthHandler(authService service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

func (h *AuthHandler) RegisterRoutes(group *gin.RouterGroup) {
	group.POST("/discord", h.DiscordAuth)
	group.POST("/refresh", h.Refresh)
	group.GET("/me", h.Me)
}

// DiscordAuth godoc
// @Summary Authenticate with NextAuth JWT from Discord OAuth
// @Tags auth
// @Accept json
// @Produce json
// @Param body body request.DiscordAuthRequest true "NextAuth JWT"
// @Success 200 {object} response.Envelope
// @Failure 400 {object} response.Envelope "Invalid request"
// @Failure 401 {object} response.Envelope "Invalid or expired token"
// @Router /api/v1/auth/discord [post]
func (h *AuthHandler) DiscordAuth(c *gin.Context) {
	var req dtoreq.DiscordAuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "AUTH_BAD_REQUEST", "invalid request body")
		return
	}

	// Validate NextAuth JWT from frontend
	nextAuthClaims, err := h.authService.ValidateNextAuthJWT(req.Code)
	if err != nil {
		writeServiceError(c, err, "AUTH_NEXTAUTH_INVALID", "invalid nextauth token")
		return
	}

	// Ensure user exists in database
	user, err := h.authService.GetOrCreateUser(
		nextAuthClaims.Sub,
		nextAuthClaims.Name,
		nextAuthClaims.Picture,
	)
	if err != nil {
		writeServiceError(c, err, "AUTH_USER_SYNC_FAILED", "failed to sync user")
		return
	}

	// Issue our own short-lived API token
	apiToken, err := h.authService.IssueAPIToken(user)
	if err != nil {
		writeServiceError(c, err, "AUTH_TOKEN_ISSUE_FAILED", "failed to issue api token")
		return
	}

	apiresponse.Success(c, http.StatusOK, gin.H{
		"token": apiToken,
		"user": dtoresp.CurrentUserResponse{
			User: user,
		},
	})
}

// Refresh godoc
// @Summary Refresh API JWT
// @Tags auth
// @Accept json
// @Produce json
// @Param body body request.RefreshTokenRequest true "Current API token"
// @Success 200 {object} response.Envelope
// @Failure 400 {object} response.Envelope "Invalid request"
// @Failure 401 {object} response.Envelope "Invalid or expired token"
// @Router /api/v1/auth/refresh [post]
func (h *AuthHandler) Refresh(c *gin.Context) {
	var req dtoreq.RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "AUTH_BAD_REQUEST", "invalid request body")
		return
	}

	// Validate existing API token
	claims, err := h.authService.ValidateJWT(req.Token)
	if err != nil {
		writeServiceError(c, err, "AUTH_TOKEN_INVALID", "invalid or expired token")
		return
	}

	// Issue new API token with refreshed expiration
	newToken, err := h.authService.RefreshToken(claims)
	if err != nil {
		writeServiceError(c, err, "AUTH_TOKEN_REFRESH_FAILED", "failed to refresh token")
		return
	}

	apiresponse.Success(c, http.StatusOK, dtoresp.AuthTokenResponse{Token: newToken})
}

// Me godoc
// @Summary Get current authenticated user
// @Tags auth
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Envelope
// @Failure 401 {object} response.Envelope "Missing or invalid token"
// @Router /api/v1/auth/me [get]
func (h *AuthHandler) Me(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		apiresponse.Error(c, http.StatusUnauthorized, "AUTH_TOKEN_REQUIRED", "missing authorization header")
		return
	}

	const bearerPrefix = "Bearer "
	if !strings.HasPrefix(authHeader, bearerPrefix) {
		apiresponse.Error(c, http.StatusUnauthorized, "AUTH_TOKEN_INVALID", "invalid authorization format")
		return
	}

	tokenString := strings.TrimSpace(authHeader[len(bearerPrefix):])
	if tokenString == "" {
		apiresponse.Error(c, http.StatusUnauthorized, "AUTH_TOKEN_REQUIRED", "missing bearer token")
		return
	}

	// Validate API token
	claims, err := h.authService.ValidateJWT(tokenString)
	if err != nil {
		writeServiceError(c, err, "AUTH_TOKEN_INVALID", "invalid or expired token")
		return
	}

	// Load user from database
	user, err := h.authService.GetOrCreateUser(claims.DiscordID, claims.Username, claims.AvatarURL)
	if err != nil {
		writeServiceError(c, err, "AUTH_USER_LOAD_FAILED", "failed to load current user")
		return
	}

	apiresponse.Success(c, http.StatusOK, dtoresp.CurrentUserResponse{User: user})
}
