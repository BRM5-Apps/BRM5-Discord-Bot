package middleware

import (
	"net/http"
	"strconv"

	"github.com/faction-hub/api/internal/models"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	apiresponse "github.com/faction-hub/api/pkg/response"
	"gorm.io/gorm"
)

type RBACMiddleware struct {
	db *gorm.DB
}

func NewRBACMiddleware(db *gorm.DB) *RBACMiddleware {
	return &RBACMiddleware{db: db}
}

// RequirePermission checks if the authenticated user has a specific permission in the faction
func (m *RBACMiddleware) RequirePermission(permissionKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if isBot(c) {
			c.Next()
			return
		}

		userID, factionID, ok := parseUserAndFaction(c)
		if !ok {
			return
		}

		var member models.FactionUser
		err := m.db.WithContext(c.Request.Context()).Preload("Rank.Permissions").Where("faction_id = ? AND user_id = ? AND is_active = true", factionID, userID).First(&member).Error
		if err != nil || member.Rank == nil {
			apiresponse.Error(c, http.StatusForbidden, "RBAC_PERMISSION_DENIED", "Insufficient permissions")
			c.Abort()
			return
		}

		for _, perm := range member.Rank.Permissions {
			if perm.Key == permissionKey {
				c.Next()
				return
			}
		}

		apiresponse.Error(c, http.StatusForbidden, "RBAC_PERMISSION_DENIED", "Insufficient permissions")
		c.Abort()
	}
}

// RequireAnyPermission checks if the authenticated user has any of the specified permissions
func (m *RBACMiddleware) RequireAnyPermission(permissionKeys ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if isBot(c) {
			c.Next()
			return
		}

		if len(permissionKeys) == 0 {
			apiresponse.Error(c, http.StatusInternalServerError, "RBAC_CONFIG_ERROR", "No permissions specified")
			c.Abort()
			return
		}

		userID, factionID, ok := parseUserAndFaction(c)
		if !ok {
			return
		}

		var member models.FactionUser
		err := m.db.WithContext(c.Request.Context()).Preload("Rank.Permissions").Where("faction_id = ? AND user_id = ? AND is_active = true", factionID, userID).First(&member).Error
		if err != nil || member.Rank == nil {
			apiresponse.Error(c, http.StatusForbidden, "RBAC_PERMISSION_DENIED", "Insufficient permissions")
			c.Abort()
			return
		}

		// Build map of user's permissions for O(1) lookup
		userPerms := make(map[string]bool, len(member.Rank.Permissions))
		for _, perm := range member.Rank.Permissions {
			userPerms[perm.Key] = true
		}

		// Check if user has any of the required permissions
		for _, key := range permissionKeys {
			if userPerms[key] {
				c.Next()
				return
			}
		}

		apiresponse.Error(c, http.StatusForbidden, "RBAC_PERMISSION_DENIED", "Insufficient permissions")
		c.Abort()
	}
}

// RequireMinRankLevel checks if the authenticated user has at least the specified rank level
func (m *RBACMiddleware) RequireMinRankLevel(level int) gin.HandlerFunc {
	return func(c *gin.Context) {
		if isBot(c) {
			c.Next()
			return
		}

		userID, factionID, ok := parseUserAndFaction(c)
		if !ok {
			return
		}

		var member models.FactionUser
		err := m.db.WithContext(c.Request.Context()).Preload("Rank").Where("faction_id = ? AND user_id = ? AND is_active = true", factionID, userID).First(&member).Error
		if err != nil || member.Rank == nil || member.Rank.Level < level {
			apiresponse.Error(c, http.StatusForbidden, "RBAC_RANK_INSUFFICIENT", "Insufficient rank level")
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequireOwner checks if the authenticated user is the owner of the faction
func (m *RBACMiddleware) RequireOwner() gin.HandlerFunc {
	return func(c *gin.Context) {
		if isBot(c) {
			c.Next()
			return
		}

		userID, factionID, ok := parseUserAndFaction(c)
		if !ok {
			return
		}

		var faction models.Faction
		err := m.db.WithContext(c.Request.Context()).Where("id = ?", factionID).First(&faction).Error
		if err != nil || faction.OwnerID != userID {
			apiresponse.Error(c, http.StatusForbidden, "RBAC_NOT_OWNER", "Only faction owner can perform this action")
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequireHigherRank ensures the authenticated user has a higher rank than the target user
// targetUserIDParam is the name of the URL param or body field containing the target user ID
func (m *RBACMiddleware) RequireHigherRank(targetUserIDParam string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if isBot(c) {
			c.Next()
			return
		}

		actorID, factionID, ok := parseUserAndFaction(c)
		if !ok {
			return
		}

		// Try to get target user ID from URL param first
		targetIDStr := c.Param(targetUserIDParam)
		if targetIDStr == "" {
			// Try to get from request body
			var body map[string]interface{}
			if err := c.ShouldBindJSON(&body); err == nil {
				if val, exists := body[targetUserIDParam]; exists {
					if strVal, ok := val.(string); ok {
						targetIDStr = strVal
					}
				}
			}
		}

		if targetIDStr == "" {
			apiresponse.Error(c, http.StatusBadRequest, "TARGET_USER_REQUIRED", "target user ID is required")
			c.Abort()
			return
		}

		targetID, err := uuid.Parse(targetIDStr)
		if err != nil {
			apiresponse.Error(c, http.StatusBadRequest, "TARGET_USER_INVALID", "invalid target user ID")
			c.Abort()
			return
		}

		// Prevent acting on self (optional - comment out if self-demotion is allowed)
		if actorID == targetID {
			apiresponse.Error(c, http.StatusForbidden, "RBAC_CANNOT_ACT_ON_SELF", "Cannot perform this action on yourself")
			c.Abort()
			return
		}

		// Get actor's rank level
		var actorMember models.FactionUser
		err = m.db.WithContext(c.Request.Context()).Preload("Rank").Where("faction_id = ? AND user_id = ? AND is_active = true", factionID, actorID).First(&actorMember).Error
		if err != nil || actorMember.Rank == nil {
			apiresponse.Error(c, http.StatusForbidden, "RBAC_NO_RANK", "Actor has no rank in this faction")
			c.Abort()
			return
		}

		// Get target's rank level
		var targetMember models.FactionUser
		err = m.db.WithContext(c.Request.Context()).Preload("Rank").Where("faction_id = ? AND user_id = ? AND is_active = true", factionID, targetID).First(&targetMember).Error
		if err != nil || targetMember.Rank == nil {
			apiresponse.Error(c, http.StatusForbidden, "RBAC_TARGET_NO_RANK", "Target has no rank in this faction")
			c.Abort()
			return
		}

		// Actor must have strictly higher rank level than target
		if actorMember.Rank.Level <= targetMember.Rank.Level {
			apiresponse.Error(c, http.StatusForbidden, "RBAC_RANK_INSUFFICIENT", "Cannot act on users with equal or higher rank")
			c.Abort()
			return
		}

		// Store target user ID in context for handler use
		c.Set("target_user_id", targetID.String())
		c.Next()
	}
}

func isBot(c *gin.Context) bool {
	val, exists := c.Get("is_bot")
	if !exists {
		return false
	}
	isBot, _ := val.(bool)
	return isBot
}

func parseUserAndFaction(c *gin.Context) (uuid.UUID, uuid.UUID, bool) {
	uidAny, exists := c.Get("user_id")
	if !exists {
		apiresponse.Error(c, http.StatusUnauthorized, "AUTH_REQUIRED", "authentication required")
		c.Abort()
		return uuid.Nil, uuid.Nil, false
	}

	uidStr, ok := uidAny.(string)
	if !ok || uidStr == "" {
		apiresponse.Error(c, http.StatusUnauthorized, "AUTH_REQUIRED", "authentication required")
		c.Abort()
		return uuid.Nil, uuid.Nil, false
	}

	userID, err := uuid.Parse(uidStr)
	if err != nil {
		apiresponse.Error(c, http.StatusUnauthorized, "AUTH_REQUIRED", "authentication required")
		c.Abort()
		return uuid.Nil, uuid.Nil, false
	}

	factionParam := c.Param("factionId")
	factionID, err := uuid.Parse(factionParam)
	if err != nil {
		// Allow numeric faction ids only when malformed routes are used.
		if _, convErr := strconv.Atoi(factionParam); convErr != nil {
			apiresponse.Error(c, http.StatusBadRequest, "FACTION_ID_INVALID", "invalid faction id")
			c.Abort()
			return uuid.Nil, uuid.Nil, false
		}
		apiresponse.Error(c, http.StatusBadRequest, "FACTION_ID_INVALID", "invalid faction id")
		c.Abort()
		return uuid.Nil, uuid.Nil, false
	}

	return userID, factionID, true
}
