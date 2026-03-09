package handler

import (
	"context"
	"net/http"
	"strings"
	"time"

	dtoreq "github.com/faction-hub/api/internal/dto/request"
	dtores "github.com/faction-hub/api/internal/dto/response"
	"github.com/faction-hub/api/internal/models"
	"github.com/faction-hub/api/internal/service"
	apiresponse "github.com/faction-hub/api/pkg/response"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type BotHandler struct {
	eventService      service.EventService
	statsService      service.StatsService
	factionService    service.FactionService
	userService       service.UserService
	templateService   service.TemplateService
	welcomeService    service.WelcomeService
	moderationService service.ModerationService
	logger            *zap.Logger
	userRepo          UserRepository
	factionRepo       FactionRepository
	templateRepo      TemplateRepository
	factionConfigRepo FactionConfigRepository
}

// Repository interfaces for direct access where service doesn't provide needed method
type UserRepository interface {
	FindByDiscordID(ctx context.Context, discordID string) (*models.User, error)
	Create(ctx context.Context, user *models.User) (*models.User, error)
	Update(ctx context.Context, user *models.User) (*models.User, error)
}

type FactionRepository interface {
	FindByID(ctx context.Context, id uuid.UUID) (*models.Faction, error)
	FindByGuildID(ctx context.Context, guildID string) (*models.Faction, error)
}

type TemplateRepository interface {
	FindEmbedTemplateByID(ctx context.Context, id uuid.UUID) (*models.EmbedTemplate, error)
}

type FactionConfigRepository interface {
	GetConfigByFactionID(ctx context.Context, factionID uuid.UUID) (*models.FactionConfig, error)
}

func NewBotHandler(
	eventService service.EventService,
	statsService service.StatsService,
	factionService service.FactionService,
	userService service.UserService,
	templateService service.TemplateService,
	welcomeService service.WelcomeService,
	moderationService service.ModerationService,
	logger *zap.Logger,
	userRepo UserRepository,
	factionRepo FactionRepository,
	templateRepo TemplateRepository,
	factionConfigRepo FactionConfigRepository,
) *BotHandler {
	return &BotHandler{
		eventService:      eventService,
		statsService:      statsService,
		factionService:    factionService,
		userService:       userService,
		templateService:   templateService,
		welcomeService:    welcomeService,
		moderationService: moderationService,
		logger:            logger,
		userRepo:          userRepo,
		factionRepo:       factionRepo,
		templateRepo:      templateRepo,
		factionConfigRepo: factionConfigRepo,
	}
}

// RegisterRoutes registers all bot handler routes
func (h *BotHandler) RegisterRoutes(group *gin.RouterGroup) {
	// Event endpoints
	group.POST("/events/:eventId/log", h.LogEvent)

	// Stats endpoints
	group.POST("/stats/message", h.RecordMessage)
	group.POST("/stats/voice", h.RecordVoice)

	// Member endpoints
	group.POST("/members/sync", h.SyncMembers)
	group.POST("/members/join", h.MemberJoin)
	group.POST("/members/leave", h.MemberLeave)

	// Config endpoints
	group.PUT("/factions/index", h.UpsertFactionIndex)
	group.GET("/factions/:factionId/config", h.GetFactionConfig)

	// Template endpoints
	group.GET("/factions/:factionId/templates/embed/:templateId", h.GetEmbedTemplate)

	// Blacklist endpoints
	group.POST("/blacklist/check", h.CheckBlacklist)
}

// UpsertFactionIndex handles PUT /api/v1/bot/factions/index
// @Summary Upsert faction by Discord guild id (bot reporting)
// @Tags bot
// @Accept json
// @Produce json
// @Param body body dtoreq.BotUpsertFactionIndexRequest true "Faction index upsert request"
// @Success 200 {object} dtores.BotFactionIndexUpsertResponse
// @Failure 400 {object} map[string]interface{} "Invalid request"
// @Failure 500 {object} map[string]interface{} "Server error"
// @Router /bot/factions/index [put]
func (h *BotHandler) UpsertFactionIndex(c *gin.Context) {
	var req dtoreq.BotUpsertFactionIndexRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "BOT_BAD_REQUEST", "invalid request body")
		return
	}

	ctx := c.Request.Context()
	guildID := strings.TrimSpace(req.GuildID)
	factionName := strings.TrimSpace(req.FactionName)
	if guildID == "" || factionName == "" {
		apiresponse.Error(c, http.StatusBadRequest, "BOT_BAD_REQUEST", "guildId and factionName are required")
		return
	}

	existingFaction, err := h.factionRepo.FindByGuildID(ctx, guildID)
	if err != nil {
		writeServiceError(c, err, "BOT_FACTION_LOOKUP_FAILED", "failed to lookup faction by guild id")
		return
	}
	if existingFaction != nil {
		apiresponse.Success(c, http.StatusOK, dtores.BotFactionIndexUpsertResponse{
			Upserted: true,
			Created:  false,
			FactionID: existingFaction.ID,
		})
		return
	}

	ownerDiscordID := ""
	if req.OwnerUserID != nil {
		ownerDiscordID = strings.TrimSpace(*req.OwnerUserID)
	}
	if ownerDiscordID == "" {
		apiresponse.Error(c, http.StatusBadRequest, "BOT_OWNER_REQUIRED", "ownerUserId is required for new factions")
		return
	}

	ownerUser, err := h.userRepo.FindByDiscordID(ctx, ownerDiscordID)
	if err != nil {
		writeServiceError(c, err, "BOT_USER_LOOKUP_FAILED", "failed to lookup owner user")
		return
	}
	if ownerUser == nil {
		ownerUser, err = h.userRepo.Create(ctx, &models.User{
			ID:         uuid.New(),
			DiscordID:  ownerDiscordID,
			Username:   "discord-owner-" + ownerDiscordID,
			GlobalRole: "user",
		})
		if err != nil {
			writeServiceError(c, err, "BOT_OWNER_CREATE_FAILED", "failed to create owner user")
			return
		}
	}

	createdFaction, svcErr := h.factionService.CreateFaction(ctx, ownerUser.ID, factionName, guildID)
	if svcErr != nil {
		if appErr, ok := svcErr.(*service.AppError); ok && appErr.Code == "FACTION_GUILD_EXISTS" {
			faction, findErr := h.factionRepo.FindByGuildID(ctx, guildID)
			if findErr != nil {
				writeServiceError(c, findErr, "BOT_FACTION_LOOKUP_FAILED", "failed to lookup faction by guild id")
				return
			}
			if faction != nil {
				apiresponse.Success(c, http.StatusOK, dtores.BotFactionIndexUpsertResponse{
					Upserted: true,
					Created:  false,
					FactionID: faction.ID,
				})
				return
			}
		}
		writeServiceError(c, svcErr, "BOT_FACTION_UPSERT_FAILED", "failed to upsert faction")
		return
	}

	apiresponse.Success(c, http.StatusOK, dtores.BotFactionIndexUpsertResponse{
		Upserted: true,
		Created:  true,
		FactionID: createdFaction.ID,
	})
}

// LogEvent handles POST /api/v1/bot/events/:eventId/log
// @Summary Log event completion (bot reporting)
// @Tags bot
// @Accept json
// @Produce json
// @Param eventId path string true "Event ID"
// @Param body body dtoreq.BotLogEventRequest true "Event log request"
// @Success 200 {object} dtores.BotEventLogResponse
// @Failure 400 {object} map[string]interface{} "Invalid request"
// @Failure 500 {object} map[string]interface{} "Server error"
// @Router /bot/events/{eventId}/log [post]
func (h *BotHandler) LogEvent(c *gin.Context) {
	eventID, err := uuid.Parse(c.Param("eventId"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "INVALID_EVENT_ID", "invalid event id")
		return
	}

	var req dtoreq.BotLogEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "BOT_BAD_REQUEST", "invalid request body")
		return
	}

	// Determine which handler to call based on action
	switch req.Action {
	case "start":
		// Bot is starting the event
		if _, svcErr := h.eventService.StartEvent(c.Request.Context(), eventID, uuid.Nil); svcErr != nil {
			writeServiceError(c, svcErr, "BOT_EVENT_START_FAILED", "failed to start event")
			return
		}

	case "end":
		// Bot is completing the event with attendance data
		attendees := make([]service.AttendeeLog, 0, len(req.Attendees))
		for _, att := range req.Attendees {
			attendees = append(attendees, service.AttendeeLog{
				UserID:          uuid.Nil, // Will be resolved in service based on discord_id if needed
				JoinedAt:        att.JoinedAt,
				LeftAt:          att.LeftAt,
				DurationMinutes: att.DurationMinutes,
			})
		}

		startedAt := time.Now()
		endedAt := time.Now()
		if req.StartedAt != nil {
			startedAt = *req.StartedAt
		}
		if req.EndedAt != nil {
			endedAt = *req.EndedAt
		}

		threshold := 80 // default
		if req.Threshold > 0 {
			threshold = req.Threshold
		}

		_, svcErr := h.eventService.LogEventCompletion(
			c.Request.Context(),
			eventID,
			uuid.Nil, // bot is system actor
			req.ChannelID,
			startedAt,
			endedAt,
			threshold,
			attendees,
		)
		if svcErr != nil {
			writeServiceError(c, svcErr, "BOT_EVENT_LOG_FAILED", "failed to log event completion")
			return
		}

	case "cancel":
		// Bot is canceling the event
		if _, svcErr := h.eventService.CancelEvent(c.Request.Context(), eventID, uuid.Nil, req.Reason); svcErr != nil {
			writeServiceError(c, svcErr, "BOT_EVENT_CANCEL_FAILED", "failed to cancel event")
			return
		}

	default:
		apiresponse.Error(c, http.StatusBadRequest, "INVALID_ACTION", "action must be start, end, or cancel")
		return
	}

	apiresponse.Success(c, http.StatusOK, dtores.BotEventLogResponse{Logged: true})
}

// RecordMessage handles POST /api/v1/bot/stats/message
// @Summary Record message statistics (bot reporting)
// @Tags bot
// @Accept json
// @Produce json
// @Param body body dtoreq.BotMessageStatsRequest true "Message stats request"
// @Success 200 {object} dtores.BotStatsRecordedResponse
// @Failure 400 {object} map[string]interface{} "Invalid request"
// @Failure 500 {object} map[string]interface{} "Server error"
// @Router /bot/stats/message [post]
func (h *BotHandler) RecordMessage(c *gin.Context) {
	var req dtoreq.BotMessageStatsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "BOT_BAD_REQUEST", "invalid request body")
		return
	}

	if svcErr := h.statsService.RecordMessage(c.Request.Context(), req.FactionID, req.UserID); svcErr != nil {
		writeServiceError(c, svcErr, "BOT_STATS_MESSAGE_FAILED", "failed to record message stats")
		return
	}

	apiresponse.Success(c, http.StatusOK, dtores.BotStatsRecordedResponse{Recorded: true})
}

// RecordVoice handles POST /api/v1/bot/stats/voice
// @Summary Record voice statistics (bot reporting)
// @Tags bot
// @Accept json
// @Produce json
// @Param body body dtoreq.BotVoiceStatsRequest true "Voice stats request"
// @Success 200 {object} dtores.BotStatsRecordedResponse
// @Failure 400 {object} map[string]interface{} "Invalid request"
// @Failure 500 {object} map[string]interface{} "Server error"
// @Router /bot/stats/voice [post]
func (h *BotHandler) RecordVoice(c *gin.Context) {
	var req dtoreq.BotVoiceStatsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "BOT_BAD_REQUEST", "invalid request body")
		return
	}

	if svcErr := h.statsService.RecordVoiceMinutes(c.Request.Context(), req.FactionID, req.UserID, req.Minutes); svcErr != nil {
		writeServiceError(c, svcErr, "BOT_STATS_VOICE_FAILED", "failed to record voice stats")
		return
	}

	apiresponse.Success(c, http.StatusOK, dtores.BotStatsRecordedResponse{Recorded: true})
}

// SyncMembers handles POST /api/v1/bot/members/sync
// @Summary Sync guild members with database (bot reporting)
// @Tags bot
// @Accept json
// @Produce json
// @Param body body dtoreq.BotSyncMembersRequest true "Member sync request"
// @Success 200 {object} dtores.BotSyncResultResponse
// @Failure 400 {object} map[string]interface{} "Invalid request"
// @Failure 500 {object} map[string]interface{} "Server error"
// @Router /bot/members/sync [post]
func (h *BotHandler) SyncMembers(c *gin.Context) {
	var req dtoreq.BotSyncMembersRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "BOT_BAD_REQUEST", "invalid request body")
		return
	}

	ctx := c.Request.Context()
	result := dtores.BotSyncResultResponse{
		Processed:   len(req.Members),
		Created:     0,
		Updated:     0,
		Deactivated: 0,
	}

	// Sync each member
	for _, member := range req.Members {
		user, err := h.userRepo.FindByDiscordID(ctx, member.DiscordID)
		if err != nil {
			h.logger.Error("failed to find user", zap.String("discord_id", member.DiscordID), zap.Error(err))
			continue
		}

		// Create user if doesn't exist
		if user == nil {
			newUser := &models.User{
				ID:         uuid.New(),
				DiscordID:  member.DiscordID,
				Username:   member.Username,
				AvatarURL:  member.AvatarURL,
				GlobalRole: "user",
			}
			user, err = h.userRepo.Create(ctx, newUser)
			if err != nil {
				h.logger.Error("failed to create user", zap.String("discord_id", member.DiscordID), zap.Error(err))
				continue
			}
			result.Created++
		} else {
			// Update existing user
			if member.Username != "" && user.Username != member.Username {
				user.Username = member.Username
			}
			if member.AvatarURL != "" && user.AvatarURL != member.AvatarURL {
				user.AvatarURL = member.AvatarURL
			}
			_, err = h.userRepo.Update(ctx, user)
			if err != nil {
				h.logger.Error("failed to update user", zap.String("discord_id", member.DiscordID), zap.Error(err))
				continue
			}
			result.Updated++
		}

		// TODO: Sync faction membership, roles, deactivations as needed
	}

	apiresponse.Success(c, http.StatusOK, result)
}

// MemberJoin handles POST /api/v1/bot/members/join
// @Summary Report new member joining (bot reporting)
// @Tags bot
// @Accept json
// @Produce json
// @Param body body dtoreq.BotMemberJoinRequest true "Member join request"
// @Success 200 {object} dtores.BotMemberJoinResponse
// @Failure 400 {object} map[string]interface{} "Invalid request"
// @Failure 500 {object} map[string]interface{} "Server error"
// @Router /bot/members/join [post]
func (h *BotHandler) MemberJoin(c *gin.Context) {
	var req dtoreq.BotMemberJoinRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "BOT_BAD_REQUEST", "invalid request body")
		return
	}

	ctx := c.Request.Context()

	// Get or create user
	user, err := h.userRepo.FindByDiscordID(ctx, req.DiscordID)
	if err != nil {
		writeServiceError(c, err, "BOT_USER_LOOKUP_FAILED", "failed to lookup user")
		return
	}

	if user == nil {
		user = &models.User{
			ID:         uuid.New(),
			DiscordID:  req.DiscordID,
			Username:   req.Username,
			AvatarURL:  req.AvatarURL,
			GlobalRole: "user",
		}
		user, err = h.userRepo.Create(ctx, user)
		if err != nil {
			writeServiceError(c, err, "BOT_USER_CREATE_FAILED", "failed to create user")
			return
		}
	}

	// Trigger welcome flow through welcome service
	if h.welcomeService != nil {
		// Welcome service will handle sending welcome message if configured
		// This is a non-critical operation, so we don't fail the endpoint if it errors
		if svcErr := h.welcomeService.ProcessNewMember(ctx, req.FactionID, user.ID); svcErr != nil {
			h.logger.Warn("failed to process new member welcome", zap.Error(svcErr))
		}
	}

	apiresponse.Success(c, http.StatusOK, dtores.BotMemberJoinResponse{Joined: true})
}

// MemberLeave handles POST /api/v1/bot/members/leave
// @Summary Report member leaving (bot reporting)
// @Tags bot
// @Accept json
// @Produce json
// @Param body body dtoreq.BotMemberLeaveRequest true "Member leave request"
// @Success 200 {object} dtores.BotMemberLeaveResponse
// @Failure 400 {object} map[string]interface{} "Invalid request"
// @Failure 500 {object} map[string]interface{} "Server error"
// @Router /bot/members/leave [post]
func (h *BotHandler) MemberLeave(c *gin.Context) {
	var req dtoreq.BotMemberLeaveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "BOT_BAD_REQUEST", "invalid request body")
		return
	}

	ctx := c.Request.Context()

	// Get user
	user, err := h.userRepo.FindByDiscordID(ctx, req.DiscordID)
	if err != nil {
		writeServiceError(c, err, "BOT_USER_LOOKUP_FAILED", "failed to lookup user")
		return
	}

	if user == nil {
		apiresponse.Error(c, http.StatusNotFound, "USER_NOT_FOUND", "user not found")
		return
	}

	// TODO: Deactivate faction_user record for this faction
	// For now, log the leave event
	h.logger.Info("member left faction", 
		zap.String("user_id", user.ID.String()),
		zap.String("faction_id", req.FactionID.String()),
	)

	apiresponse.Success(c, http.StatusOK, dtores.BotMemberLeaveResponse{Left: true})
}

// GetFactionConfig handles GET /api/v1/bot/factions/:factionId/config
// @Summary Get faction configuration (bot fetching)
// @Tags bot
// @Produce json
// @Param factionId path string true "Faction ID"
// @Success 200 {object} dtores.BotFactionConfigResponse
// @Failure 404 {object} map[string]interface{} "Not found"
// @Failure 500 {object} map[string]interface{} "Server error"
// @Router /bot/factions/{factionId}/config [get]
func (h *BotHandler) GetFactionConfig(c *gin.Context) {
	factionID, err := uuid.Parse(c.Param("factionId"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "INVALID_FACTION_ID", "invalid faction id")
		return
	}

	ctx := c.Request.Context()

	// Get faction
	faction, err := h.factionRepo.FindByID(ctx, factionID)
	if err != nil {
		writeServiceError(c, err, "BOT_FACTION_LOOKUP_FAILED", "failed to lookup faction")
		return
	}

	if faction == nil {
		apiresponse.Error(c, http.StatusNotFound, "FACTION_NOT_FOUND", "faction not found")
		return
	}

	// Get faction config
	config := &dtores.BotFactionConfigResponse{
		FactionID:   faction.ID,
		GuildID:     faction.DiscordGuildID,
		Name:        faction.Name,
		Description: &faction.Description,
		Timezone:    "UTC",
		Locale:      "en-US",
	}

	// Fetch extended config from repository if available
	if h.factionConfigRepo != nil {
		factionConfig, err := h.factionConfigRepo.GetConfigByFactionID(ctx, factionID)
		if err != nil {
			h.logger.Warn("failed to fetch faction config", zap.Error(err))
		} else if factionConfig != nil {
			config.LogChannelID = factionConfig.LogChannelID
			config.ModChannelID = factionConfig.ModChannelID
			config.EventChannelID = factionConfig.EventChannelID
			config.Timezone = factionConfig.Timezone
			config.Locale = factionConfig.Locale
		}
	}

	apiresponse.Success(c, http.StatusOK, config)
}

// GetEmbedTemplate handles GET /api/v1/bot/factions/:factionId/templates/embed/:templateId
// @Summary Get embed template (bot fetching)
// @Tags bot
// @Produce json
// @Param factionId path string true "Faction ID"
// @Param templateId path string true "Template ID"
// @Success 200 {object} dtores.BotEmbedTemplateResponse
// @Failure 404 {object} map[string]interface{} "Not found"
// @Failure 500 {object} map[string]interface{} "Server error"
// @Router /bot/factions/{factionId}/templates/embed/{templateId} [get]
func (h *BotHandler) GetEmbedTemplate(c *gin.Context) {
	factionID, err := uuid.Parse(c.Param("factionId"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "INVALID_FACTION_ID", "invalid faction id")
		return
	}

	templateID, err := uuid.Parse(c.Param("templateId"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "INVALID_TEMPLATE_ID", "invalid template id")
		return
	}

	ctx := c.Request.Context()

	// Get template
	template, err := h.templateRepo.FindEmbedTemplateByID(ctx, templateID)
	if err != nil {
		writeServiceError(c, err, "BOT_TEMPLATE_LOOKUP_FAILED", "failed to lookup template")
		return
	}

	if template == nil || template.FactionID != factionID {
		apiresponse.Error(c, http.StatusNotFound, "TEMPLATE_NOT_FOUND", "template not found")
		return
	}

	// Build response
	response := dtores.BotEmbedTemplateResponse{
		ID:           template.ID,
		FactionID:    template.FactionID,
		Name:         template.Name,
		Description:  nil,
		TemplateData: make(map[string]interface{}),
		CreatedAt:    template.CreatedAt.Format(time.RFC3339),
	}

	// Copy template data
	if data := template.TemplateData.Data(); data != nil {
		response.TemplateData = data
	}

	apiresponse.Success(c, http.StatusOK, response)
}

// CheckBlacklist handles POST /api/v1/bot/blacklist/check
// @Summary Check if user is blacklisted (bot checking)
// @Tags bot
// @Accept json
// @Produce json
// @Param body body dtoreq.BotBlacklistCheckRequest true "Blacklist check request"
// @Success 200 {object} dtores.BotBlacklistCheckResponse
// @Failure 400 {object} map[string]interface{} "Invalid request"
// @Failure 500 {object} map[string]interface{} "Server error"
// @Router /bot/blacklist/check [post]
func (h *BotHandler) CheckBlacklist(c *gin.Context) {
	var req dtoreq.BotBlacklistCheckRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "BOT_BAD_REQUEST", "invalid request body")
		return
	}

	ctx := c.Request.Context()

	// Check blacklist
	blacklistEntry, err := h.moderationService.CheckBlacklist(ctx, req.DiscordID)
	if err != nil {
		writeServiceError(c, err, "BOT_BLACKLIST_CHECK_FAILED", "failed to check blacklist")
		return
	}

	response := dtores.BotBlacklistCheckResponse{
		IsBlacklisted: blacklistEntry != nil,
	}

	if blacklistEntry != nil {
		response.Reason = &blacklistEntry.Reason
		addedAt := blacklistEntry.CreatedAt.Format(time.RFC3339)
		response.AddedAt = &addedAt
	}

	apiresponse.Success(c, http.StatusOK, response)
}
