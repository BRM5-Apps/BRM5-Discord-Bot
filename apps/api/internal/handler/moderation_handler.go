package handler

import (
	"net/http"
	"strconv"
	"time"

	dtoreq "github.com/faction-hub/api/internal/dto/request"
	"github.com/faction-hub/api/internal/models"
	"github.com/faction-hub/api/internal/service"
	apiresponse "github.com/faction-hub/api/pkg/response"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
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

// --- Punishment Notification Handlers ---

func (h *ModerationHandler) ListPunishmentNotifications(c *gin.Context) {
	factionID, err := uuid.Parse(c.Param("factionId"))
	if err != nil { apiresponse.Error(c, http.StatusBadRequest, "FACTION_ID_INVALID", "invalid faction id"); return }

	status := c.DefaultQuery("status", "")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	notifications, pagination, svcErr := h.svc.ListPunishmentNotifications(c.Request.Context(), factionID, status, page, pageSize)
	if svcErr != nil { writeServiceError(c, svcErr, "NOTIFICATION_LIST_FAILED", "failed to list notifications"); return }
	apiresponse.SuccessWithPagination(c, http.StatusOK, notifications, pagination)
}

func (h *ModerationHandler) ReviewPunishmentNotification(c *gin.Context) {
	notificationID, err := uuid.Parse(c.Param("notificationId"))
	if err != nil { apiresponse.Error(c, http.StatusBadRequest, "NOTIFICATION_ID_INVALID", "invalid notification id"); return }
	reviewerID, err := userIDFromContext(c)
	if err != nil { writeServiceError(c, err, "AUTH_CONTEXT_INVALID", "invalid auth context"); return }

	var req dtoreq.ReviewPunishmentNotificationRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil { apiresponse.Error(c, http.StatusBadRequest, "MOD_BAD_REQUEST", "invalid request body"); return }

	notification, svcErr := h.svc.ReviewPunishmentNotification(c.Request.Context(), notificationID, reviewerID, req.Status, req.ReviewNote)
	if svcErr != nil { writeServiceError(c, svcErr, "NOTIFICATION_REVIEW_FAILED", "failed to review notification"); return }
	apiresponse.Success(c, http.StatusOK, notification)
}

// --- Punishment Notification Config Handlers ---

func (h *ModerationHandler) GetPunishmentNotificationConfig(c *gin.Context) {
	factionID, err := uuid.Parse(c.Param("factionId"))
	if err != nil { apiresponse.Error(c, http.StatusBadRequest, "FACTION_ID_INVALID", "invalid faction id"); return }

	cfg, svcErr := h.svc.GetPunishmentNotificationConfig(c.Request.Context(), factionID)
	if svcErr != nil { writeServiceError(c, svcErr, "NOTIFICATION_CONFIG_GET_FAILED", "failed to get notification config"); return }
	apiresponse.Success(c, http.StatusOK, cfg)
}

func (h *ModerationHandler) UpdatePunishmentNotificationConfig(c *gin.Context) {
	factionID, err := uuid.Parse(c.Param("factionId"))
	if err != nil { apiresponse.Error(c, http.StatusBadRequest, "FACTION_ID_INVALID", "invalid faction id"); return }

	var req dtoreq.UpdatePunishmentNotificationConfigRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil { apiresponse.Error(c, http.StatusBadRequest, "MOD_BAD_REQUEST", "invalid request body"); return }

	existing, svcErr := h.svc.GetPunishmentNotificationConfig(c.Request.Context(), factionID)
	if svcErr != nil { writeServiceError(c, svcErr, "NOTIFICATION_CONFIG_GET_FAILED", "failed to get notification config"); return }

	cfg := existing
	if cfg == nil {
		cfg = &models.PunishmentNotificationConfig{ID: uuid.New(), FactionID: &factionID}
	}
	if req.NotifyOnBan != nil { cfg.NotifyOnBan = *req.NotifyOnBan }
	if req.NotifyOnKick != nil { cfg.NotifyOnKick = *req.NotifyOnKick }
	if req.NotifyOnWarn != nil { cfg.NotifyOnWarn = *req.NotifyOnWarn }
	if req.NotifyOnTimeout != nil { cfg.NotifyOnTimeout = *req.NotifyOnTimeout }
	if req.NotifyOnMute != nil { cfg.NotifyOnMute = *req.NotifyOnMute }
	if req.NotifyOnEventlock != nil { cfg.NotifyOnEventlock = *req.NotifyOnEventlock }
	if req.NotificationChannelID != nil { cfg.NotificationChannelID = req.NotificationChannelID }
	if req.AutoExpireDays != nil { cfg.AutoExpireDays = *req.AutoExpireDays }
	if req.MinReviewRankLevel != nil { cfg.MinReviewRankLevel = *req.MinReviewRankLevel }

	updated, svcErr := h.svc.UpdatePunishmentNotificationConfig(c.Request.Context(), cfg)
	if svcErr != nil { writeServiceError(c, svcErr, "NOTIFICATION_CONFIG_UPDATE_FAILED", "failed to update notification config"); return }
	apiresponse.Success(c, http.StatusOK, updated)
}

// --- Auto Moderation Config Handlers ---

func (h *ModerationHandler) GetAutoModerationConfig(c *gin.Context) {
	factionID, err := uuid.Parse(c.Param("factionId"))
	if err != nil { apiresponse.Error(c, http.StatusBadRequest, "FACTION_ID_INVALID", "invalid faction id"); return }

	cfg, svcErr := h.svc.GetAutoModerationConfig(c.Request.Context(), factionID)
	if svcErr != nil { writeServiceError(c, svcErr, "AUTOMOD_CONFIG_GET_FAILED", "failed to get auto moderation config"); return }
	apiresponse.Success(c, http.StatusOK, cfg)
}

func (h *ModerationHandler) UpdateAutoModerationConfig(c *gin.Context) {
	factionID, err := uuid.Parse(c.Param("factionId"))
	if err != nil { apiresponse.Error(c, http.StatusBadRequest, "FACTION_ID_INVALID", "invalid faction id"); return }

	var req dtoreq.UpdateAutoModerationConfigRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil { apiresponse.Error(c, http.StatusBadRequest, "MOD_BAD_REQUEST", "invalid request body"); return }

	existing, svcErr := h.svc.GetAutoModerationConfig(c.Request.Context(), factionID)
	if svcErr != nil { writeServiceError(c, svcErr, "AUTOMOD_CONFIG_GET_FAILED", "failed to get auto moderation config"); return }

	cfg := existing
	if cfg == nil {
		cfg = &models.AutoModerationConfig{ID: uuid.New(), FactionID: &factionID}
	}
	if req.IsEnabled != nil { cfg.IsEnabled = *req.IsEnabled }
	if req.Action != "" { cfg.Action = req.Action }
	if req.MinBanCount != nil { cfg.MinBanCount = *req.MinBanCount }
	if req.MinWarnCount != nil { cfg.MinWarnCount = *req.MinWarnCount }
	if req.MinKickCount != nil { cfg.MinKickCount = *req.MinKickCount }
	if req.CheckPl5Blacklist != nil { cfg.CheckPl5Blacklist = *req.CheckPl5Blacklist }
	if req.CheckPl5Warning != nil { cfg.CheckPl5Warning = *req.CheckPl5Warning }
	if req.LookbackDays != nil { cfg.LookbackDays = *req.LookbackDays }
	if req.TriggerOnJoin != nil { cfg.TriggerOnJoin = *req.TriggerOnJoin }
	if req.TriggerOnCommand != nil { cfg.TriggerOnCommand = *req.TriggerOnCommand }
	if req.LogChannelID != nil { cfg.LogChannelID = req.LogChannelID }
	if req.ReasonTemplate != "" { cfg.ReasonTemplate = req.ReasonTemplate }

	updated, svcErr := h.svc.UpdateAutoModerationConfig(c.Request.Context(), cfg)
	if svcErr != nil { writeServiceError(c, svcErr, "AUTOMOD_CONFIG_UPDATE_FAILED", "failed to update auto moderation config"); return }
	apiresponse.Success(c, http.StatusOK, updated)
}

// --- Cross Faction Check Handlers ---

func (h *ModerationHandler) ListCrossFactionChecks(c *gin.Context) {
	factionID, err := uuid.Parse(c.Param("factionId"))
	if err != nil { apiresponse.Error(c, http.StatusBadRequest, "FACTION_ID_INVALID", "invalid faction id"); return }

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	checks, pagination, svcErr := h.svc.ListCrossFactionChecks(c.Request.Context(), factionID, page, pageSize)
	if svcErr != nil { writeServiceError(c, svcErr, "CROSS_FACTION_LIST_FAILED", "failed to list cross faction checks"); return }
	apiresponse.SuccessWithPagination(c, http.StatusOK, checks, pagination)
}

// --- Punishment Appeal Handlers ---

func (h *ModerationHandler) CreatePunishmentAppeal(c *gin.Context) {
	punishmentID, err := uuid.Parse(c.Param("punishmentId"))
	if err != nil { apiresponse.Error(c, http.StatusBadRequest, "PUNISHMENT_ID_INVALID", "invalid punishment id"); return }
	userID, err := userIDFromContext(c)
	if err != nil { writeServiceError(c, err, "AUTH_CONTEXT_INVALID", "invalid auth context"); return }

	var req dtoreq.CreatePunishmentAppealRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil { apiresponse.Error(c, http.StatusBadRequest, "MOD_BAD_REQUEST", "invalid request body"); return }

	appeal, svcErr := h.svc.CreatePunishmentAppeal(c.Request.Context(), punishmentID, userID, req.AppealText)
	if svcErr != nil { writeServiceError(c, svcErr, "APPEAL_CREATE_FAILED", "failed to create appeal"); return }
	apiresponse.Success(c, http.StatusCreated, appeal)
}

func (h *ModerationHandler) ListPunishmentAppeals(c *gin.Context) {
	factionID, err := uuid.Parse(c.Param("factionId"))
	if err != nil { apiresponse.Error(c, http.StatusBadRequest, "FACTION_ID_INVALID", "invalid faction id"); return }

	status := c.DefaultQuery("status", "")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	appeals, pagination, svcErr := h.svc.ListPunishmentAppeals(c.Request.Context(), &factionID, status, page, pageSize)
	if svcErr != nil { writeServiceError(c, svcErr, "APPEAL_LIST_FAILED", "failed to list appeals"); return }
	apiresponse.SuccessWithPagination(c, http.StatusOK, appeals, pagination)
}

func (h *ModerationHandler) ReviewPunishmentAppeal(c *gin.Context) {
	appealID, err := uuid.Parse(c.Param("appealId"))
	if err != nil { apiresponse.Error(c, http.StatusBadRequest, "APPEAL_ID_INVALID", "invalid appeal id"); return }
	reviewerID, err := userIDFromContext(c)
	if err != nil { writeServiceError(c, err, "AUTH_CONTEXT_INVALID", "invalid auth context"); return }

	var req dtoreq.ReviewPunishmentAppealRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil { apiresponse.Error(c, http.StatusBadRequest, "MOD_BAD_REQUEST", "invalid request body"); return }

	appeal, svcErr := h.svc.ReviewPunishmentAppeal(c.Request.Context(), appealID, reviewerID, req.Status, req.ReviewNote)
	if svcErr != nil { writeServiceError(c, svcErr, "APPEAL_REVIEW_FAILED", "failed to review appeal"); return }
	apiresponse.Success(c, http.StatusOK, appeal)
}
