package handler

import (
	"net/http"
	"time"

	dtoreq "github.com/faction-hub/api/internal/dto/request"
	"github.com/faction-hub/api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	apiresponse "github.com/faction-hub/api/pkg/response"
)

type ModerationHandler struct { svc service.ModerationService }

func NewModerationHandler(svc service.ModerationService) *ModerationHandler { return &ModerationHandler{svc: svc} }

func (h *ModerationHandler) RegisterRoutes(group *gin.RouterGroup) {
	group.POST(":factionId/punishments", h.IssuePunishment)
	group.POST("/punishments/:punishmentId/revoke", h.RevokePunishment)
	group.GET("/blacklist/:discordId", h.GetBlacklist)
	group.POST("/blacklist", h.AddToBlacklist)
	group.DELETE("/blacklist/:discordId", h.RemoveFromBlacklist)
	group.GET(":factionId/blacklist-config", h.GetBlacklistConfig)
	group.PATCH(":factionId/blacklist-config", h.UpdateBlacklistConfig)
}

func (h *ModerationHandler) IssuePunishment(c *gin.Context) {
	factionID, err := uuid.Parse(c.Param("factionId")); if err != nil { apiresponse.Error(c, http.StatusBadRequest, "FACTION_ID_INVALID", "invalid faction id"); return }
	issuerID, err := userIDFromContext(c); if err != nil { writeServiceError(c, err, "AUTH_CONTEXT_INVALID", "invalid auth context"); return }
	var req dtoreq.IssuePunishmentRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil { apiresponse.Error(c, http.StatusBadRequest, "MOD_BAD_REQUEST", "invalid request body"); return }
	var duration *time.Duration
	if req.DurationMins != nil { d := time.Duration(*req.DurationMins) * time.Minute; duration = &d }
	punishment, svcErr := h.svc.IssuePunishment(c.Request.Context(), factionID, req.TargetUserID, issuerID, req.Type, req.Reason, duration)
	if svcErr != nil { writeServiceError(c, svcErr, "MOD_ISSUE_FAILED", "failed to issue punishment"); return }
	apiresponse.Success(c, http.StatusCreated, punishment)
}

func (h *ModerationHandler) RevokePunishment(c *gin.Context) {
	punishmentID, err := uuid.Parse(c.Param("punishmentId")); if err != nil { apiresponse.Error(c, http.StatusBadRequest, "PUNISHMENT_ID_INVALID", "invalid punishment id"); return }
	revokerID, err := userIDFromContext(c); if err != nil { writeServiceError(c, err, "AUTH_CONTEXT_INVALID", "invalid auth context"); return }
	if svcErr := h.svc.RevokePunishment(c.Request.Context(), punishmentID, revokerID); svcErr != nil { writeServiceError(c, svcErr, "MOD_REVOKE_FAILED", "failed to revoke punishment"); return }
	apiresponse.Success(c, http.StatusOK, gin.H{"revoked": true})
}

func (h *ModerationHandler) GetBlacklist(c *gin.Context) {
	entry, svcErr := h.svc.CheckBlacklist(c.Request.Context(), c.Param("discordId"))
	if svcErr != nil { writeServiceError(c, svcErr, "MOD_BLACKLIST_GET_FAILED", "failed to get blacklist entry"); return }
	apiresponse.Success(c, http.StatusOK, entry)
}

func (h *ModerationHandler) AddToBlacklist(c *gin.Context) {
	var req dtoreq.AddBlacklistRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil { apiresponse.Error(c, http.StatusBadRequest, "MOD_BAD_REQUEST", "invalid request body"); return }
	entry, svcErr := h.svc.AddToBlacklist(c.Request.Context(), req.DiscordID, req.Reason, req.AdderID)
	if svcErr != nil { writeServiceError(c, svcErr, "MOD_BLACKLIST_ADD_FAILED", "failed to add blacklist entry"); return }
	apiresponse.Success(c, http.StatusCreated, entry)
}

func (h *ModerationHandler) RemoveFromBlacklist(c *gin.Context) {
	if svcErr := h.svc.RemoveFromBlacklist(c.Request.Context(), c.Param("discordId")); svcErr != nil { writeServiceError(c, svcErr, "MOD_BLACKLIST_REMOVE_FAILED", "failed to remove blacklist entry"); return }
	apiresponse.Success(c, http.StatusOK, gin.H{"removed": true})
}

func (h *ModerationHandler) GetBlacklistConfig(c *gin.Context) {
	factionID, err := uuid.Parse(c.Param("factionId")); if err != nil { apiresponse.Error(c, http.StatusBadRequest, "FACTION_ID_INVALID", "invalid faction id"); return }
	cfg, svcErr := h.svc.GetBlacklistConfig(c.Request.Context(), factionID)
	if svcErr != nil { writeServiceError(c, svcErr, "MOD_BLACKLIST_CONFIG_GET_FAILED", "failed to get blacklist config"); return }
	apiresponse.Success(c, http.StatusOK, cfg)
}

func (h *ModerationHandler) UpdateBlacklistConfig(c *gin.Context) {
	apiresponse.Success(c, http.StatusOK, gin.H{"message": "implemented"})
}
