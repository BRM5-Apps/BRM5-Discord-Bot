package routes

import (
	"context"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/faction-hub/api/internal/config"
	"github.com/faction-hub/api/internal/handler"
	"github.com/faction-hub/api/internal/middleware"
	"github.com/faction-hub/api/internal/models"
	"github.com/faction-hub/api/internal/repository"
	"github.com/faction-hub/api/internal/service"
	applogger "github.com/faction-hub/api/pkg/logger"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type Handlers struct {
    Health       *handler.HealthHandler
    Auth         *handler.AuthHandler
    Users        *handler.UserHandler
    Factions     *handler.FactionHandler
    Ranks        *handler.RankHandler
    Events       *handler.EventHandler
    EventRequest *handler.EventRequestHandler
    Templates    *handler.TemplateHandler
    Stats        *handler.StatsHandler
    Moderation   *handler.ModerationHandler
    Points       *handler.PointsHandler
    Welcome      *handler.WelcomeHandler
    Billing      *handler.BillingHandler
    Bot          *handler.BotHandler
}

type Middleware struct {
    RequestID            gin.HandlerFunc
    Logger               gin.HandlerFunc
    Recovery             gin.HandlerFunc
    CORS                 gin.HandlerFunc
    RateLimit            gin.HandlerFunc
    Auth                 gin.HandlerFunc
    BotAuth              gin.HandlerFunc
    RequireOwner         gin.HandlerFunc
    RequirePermission    func(permissionKey string) gin.HandlerFunc
    RequireAnyPermission func(permissionKeys ...string) gin.HandlerFunc
    RequireMinRank       func(level int) gin.HandlerFunc
    RequireHigherRank    func(targetUserIDParam string) gin.HandlerFunc
    RequireAdmin         gin.HandlerFunc
}

func RegisterRoutes(r *gin.Engine, h *Handlers, mw *Middleware) {
    if r == nil {
        return
    }

    if mw != nil {
        useIfNotNil(r, mw.RequestID, mw.Recovery, mw.Logger, mw.CORS, mw.RateLimit)
    }

    v1 := r.Group("/api/v1")

    if h != nil && h.Health != nil {
        v1.GET("/health", h.Health.Health)
    }

    if h != nil && h.Auth != nil {
        auth := v1.Group("/auth")
        if mw != nil {
            useIfNotNil(auth, mw.RateLimit)
        }
        auth.POST("/discord", h.Auth.DiscordAuth)
        auth.POST("/refresh", h.Auth.Refresh)
        auth.GET("/me", h.Auth.Me)
    }

    if h != nil && h.Billing != nil {
        billingPublic := v1.Group("/billing")
        if mw != nil {
            useIfNotNil(billingPublic, mw.RateLimit)
        }
        billingPublic.POST("/webhook", h.Billing.Webhook)
    }

    if h != nil && h.Bot != nil {
        bot := v1.Group("/bot")
        if mw != nil {
            useIfNotNil(bot, mw.BotAuth, mw.RateLimit)
        }
        // Event endpoints
        bot.POST("/events/:eventId/log", h.Bot.LogEvent)
        
        // Stats endpoints
        bot.POST("/stats/message", h.Bot.RecordMessage)
        bot.POST("/stats/voice", h.Bot.RecordVoice)
        
        // Member endpoints
        bot.POST("/members/sync", h.Bot.SyncMembers)
        bot.POST("/members/join", h.Bot.MemberJoin)
        bot.POST("/members/leave", h.Bot.MemberLeave)

        // Faction index endpoint
        bot.PUT("/factions/index", h.Bot.UpsertFactionIndex)
        
        // Config endpoints
        bot.GET("/factions/:factionId/config", h.Bot.GetFactionConfig)
        
        // Template endpoints
        bot.GET("/factions/:factionId/templates/embed/:templateId", h.Bot.GetEmbedTemplate)
        
        // Blacklist endpoints
        bot.POST("/blacklist/check", h.Bot.CheckBlacklist)
    }

    protected := v1.Group("")
    if mw != nil {
        useIfNotNil(protected, mw.Auth)
    }

    if h != nil && h.Users != nil {
        users := protected.Group("/users")
        users.GET("/:userId", h.Users.GetUser)
        users.PATCH("/:userId", h.Users.UpdateUser)
    }

    permission := func(key string) gin.HandlerFunc {
        if mw == nil || mw.RequirePermission == nil {
            return noOp()
        }
        return mw.RequirePermission(key)
    }

    owner := noOp()
    if mw != nil && mw.RequireOwner != nil {
        owner = mw.RequireOwner
    }

    if h != nil && h.Factions != nil {
        factions := protected.Group("/factions")
        factions.GET("", h.Factions.ListUserFactions)
        factions.POST("", h.Factions.CreateFaction)
        factions.GET("/:factionId", h.Factions.GetFaction)
        factions.PATCH("/:factionId", permission("settings.manage"), h.Factions.UpdateFaction)
        factions.DELETE("/:factionId", owner, h.Factions.DeleteFaction)

        if h.Ranks != nil {
            factions.GET("/:factionId/ranks", h.Ranks.ListRanks)
            factions.POST("/:factionId/ranks", permission("settings.manage"), h.Ranks.CreateRank)
            factions.PATCH("/:factionId/ranks/:rankId", permission("settings.manage"), h.Ranks.UpdateRank)
            factions.DELETE("/:factionId/ranks/:rankId", permission("settings.manage"), h.Ranks.DeleteRank)
            factions.POST("/:factionId/ranks/promote", permission("members.promote"), h.Ranks.Promote)
            factions.POST("/:factionId/ranks/demote", permission("members.demote"), h.Ranks.Demote)
        }

        if h.Events != nil {
            factions.POST("/:factionId/events", permission("events.create"), h.Events.Create)
            factions.PATCH("/:factionId/events/:eventId", permission("events.manage"), h.Events.UpdateEvent)
            factions.POST("/:factionId/events/:eventId/start", permission("events.manage"), h.Events.StartEvent)
            factions.POST("/:factionId/events/:eventId/cancel", permission("events.manage"), h.Events.CancelEvent)
            factions.GET("/:factionId/events/upcoming", h.Events.GetUpcomingEvents)
            factions.GET("/:factionId/events/active", h.Events.GetActiveEvents)
        }

        if h.EventRequest != nil {
            factions.GET("/:factionId/event-requests", permission("events.manage"), h.EventRequest.List)
            factions.POST("/:factionId/event-requests", permission("events.create"), h.EventRequest.Create)
            factions.POST("/:factionId/event-requests/:requestId/approve", permission("events.manage"), h.EventRequest.Approve)
            factions.POST("/:factionId/event-requests/:requestId/deny", permission("events.manage"), h.EventRequest.Deny)
        }

        if h.Templates != nil {
            factions.GET("/:factionId/embeds", h.Templates.ListEmbeds)
            factions.POST("/:factionId/embeds", permission("settings.manage"), h.Templates.CreateEmbed)
            factions.PATCH("/:factionId/embeds/:templateId", permission("settings.manage"), h.Templates.UpdateEmbed)
            factions.DELETE("/:factionId/embeds/:templateId", permission("settings.manage"), h.Templates.DeleteEmbed)

            factions.GET("/:factionId/containers", h.Templates.ListContainers)
            factions.POST("/:factionId/containers", permission("settings.manage"), h.Templates.CreateContainer)
            factions.PATCH("/:factionId/containers/:templateId", permission("settings.manage"), h.Templates.UpdateContainer)
            factions.DELETE("/:factionId/containers/:templateId", permission("settings.manage"), h.Templates.DeleteContainer)

            factions.GET("/:factionId/texts", h.Templates.ListTexts)
            factions.POST("/:factionId/texts", permission("settings.manage"), h.Templates.CreateText)
            factions.PATCH("/:factionId/texts/:templateId", permission("settings.manage"), h.Templates.UpdateText)
            factions.DELETE("/:factionId/texts/:templateId", permission("settings.manage"), h.Templates.DeleteText)
        }

        if h.Stats != nil {
            factions.GET("/:factionId/stats", h.Stats.Overview)
            factions.GET("/:factionId/stats/daily", h.Stats.Daily)
            factions.GET("/:factionId/stats/leaderboard", h.Stats.Leaderboard)
        }

        if h.Moderation != nil {
            factions.POST("/:factionId/punishments", permission("moderation.issue"), h.Moderation.IssuePunishment)
            factions.POST("/:factionId/punishments/:punishmentId/revoke", permission("moderation.issue"), h.Moderation.RevokePunishment)
            factions.POST("/:factionId/punishments/:punishmentId/appeal", h.Moderation.CreatePunishmentAppeal)
            factions.GET("/:factionId/blacklist-config", h.Moderation.GetBlacklistConfig)
            factions.PATCH("/:factionId/blacklist-config", permission("settings.manage"), h.Moderation.UpdateBlacklistConfig)

            // Punishment notifications (hub -> faction alerts)
            factions.GET("/:factionId/punishment-notifications", permission("moderation.issue"), h.Moderation.ListPunishmentNotifications)
            factions.POST("/:factionId/punishment-notifications/:notificationId/review", permission("moderation.issue"), h.Moderation.ReviewPunishmentNotification)
            factions.GET("/:factionId/punishment-notification-config", h.Moderation.GetPunishmentNotificationConfig)
            factions.PATCH("/:factionId/punishment-notification-config", permission("settings.manage"), h.Moderation.UpdatePunishmentNotificationConfig)

            // Auto moderation config (premium)
            factions.GET("/:factionId/auto-moderation-config", permission("settings.manage"), h.Moderation.GetAutoModerationConfig)
            factions.PATCH("/:factionId/auto-moderation-config", permission("settings.manage"), h.Moderation.UpdateAutoModerationConfig)

            // Cross-faction check audit log (premium)
            factions.GET("/:factionId/cross-faction-checks", permission("moderation.issue"), h.Moderation.ListCrossFactionChecks)

            // Punishment appeals
            factions.GET("/:factionId/punishment-appeals", permission("moderation.issue"), h.Moderation.ListPunishmentAppeals)
            factions.POST("/:factionId/punishment-appeals/:appealId/review", permission("moderation.issue"), h.Moderation.ReviewPunishmentAppeal)
        }

        if h.Points != nil {
            factions.GET("/:factionId/points/:factionUserId", h.Points.GetUserPoints)
            factions.POST("/:factionId/points/award", permission("members.promote"), h.Points.Award)
            factions.POST("/:factionId/points/deduct", permission("members.promote"), h.Points.Deduct)
            factions.GET("/:factionId/points/promotion-flags", permission("members.promote"), h.Points.ListFlags)
            factions.POST("/:factionId/points/promotion-flags/process", permission("members.promote"), h.Points.ProcessFlag)
        }

        if h.Welcome != nil {
            factions.GET("/:factionId/welcome-config", h.Welcome.GetConfig)
            factions.PATCH("/:factionId/welcome-config", permission("settings.manage"), h.Welcome.UpdateConfig)
        }
    }

    if h != nil && h.Billing != nil {
        billing := protected.Group("/billing")
        billing.GET("/subscription", h.Billing.GetSubscription)
        billing.POST("/checkout", h.Billing.CreateCheckout)
    }

    if h != nil && h.Stats != nil {
        // Hub group is reserved for hub-specific endpoints once hub handlers are added.
        protected.Group("/hubs")
    }

    if h != nil && h.Moderation != nil {
        blacklist := protected.Group("/blacklist")
        if mw != nil {
            useIfNotNil(blacklist, mw.RequireAdmin)
        }
        blacklist.GET("/:discordId", h.Moderation.GetBlacklist)
        blacklist.POST("", h.Moderation.AddToBlacklist)
        blacklist.DELETE("/:discordId", h.Moderation.RemoveFromBlacklist)
    }
}

func InitDependencies(db *gorm.DB, cfg *config.Config) (*Handlers, *Middleware) {
    if cfg.BotAPIKey != "" {
        _ = os.Setenv("BOT_API_KEY", cfg.BotAPIKey)
    }

    log, err := applogger.New(cfg.Environment)
    if err != nil {
        log = zap.NewNop()
    }

    userRepo := repository.NewUserRepository(db)
    factionRepo := repository.NewFactionRepository(db)
    factionHubRepo := repository.NewFactionHubRepository(db)
    rankRepo := repository.NewRankRepository(db)
    permissionRepo := repository.NewPermissionRepository(db)
    eventRepo := repository.NewEventRepository(db)
    eventRequestRepo := repository.NewEventRequestRepository(db)
    templateRepo := repository.NewTemplateRepository(db)
    statsRepo := repository.NewStatsRepository(db)
    moderationRepo := repository.NewModerationRepository(db)
    pointsRepo := repository.NewPointsRepository(db)
    billingRepo := repository.NewBillingRepository(db)

    members := &memberStore{db: db}
    factionConfigs := &factionConfigStore{db: db}
    welcomes := &welcomeStore{db: db}

    authService := service.NewAuthService(
        userRepo,
        log,
        cfg.JWTSecret,
        cfg.NextAuthSecret,
        cfg.BotAPIKey,
        cfg.APITokenExpiration,
    )
    userService := service.NewUserService(userRepo, factionRepo)
    permissionService := service.NewPermissionService(permissionRepo)
    factionService := service.NewFactionService(factionRepo, rankRepo, members, factionConfigs, permissionRepo)
    _ = service.NewFactionHubService(factionHubRepo)
    rankService := service.NewRankService(rankRepo, members, members)
    pointsService := service.NewPointsService(pointsRepo, members)
    eventService := service.NewEventService(eventRepo, factionRepo, rankRepo, permissionRepo, pointsRepo, statsRepo)
    eventRequestService := service.NewEventRequestService(eventRequestRepo, eventRepo)
    templateService := service.NewTemplateService(templateRepo)
    statsService := service.NewStatsService(statsRepo, members)
    moderationService := service.NewModerationService(moderationRepo)
    welcomeService := service.NewWelcomeService(welcomes, members, nil)
    
    // Billing services
    billingService := service.NewBillingService(billingRepo, factionRepo, cfg)
    _ = service.NewFeatureGate(billingRepo)

    // Seed default permissions on startup
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()
    if err := permissionService.SeedDefaultPermissions(ctx); err != nil {
        log.Warn("Failed to seed default permissions", zap.Error(err))
    }

    handlers := &Handlers{
        Health:       handler.NewHealthHandler(cfg.Environment),
        Auth:         handler.NewAuthHandler(authService),
        Users:        handler.NewUserHandler(userService),
        Factions:     handler.NewFactionHandler(factionService),
        Ranks:        handler.NewRankHandler(rankService),
        Events:       handler.NewEventHandler(eventService, eventRequestService, permissionService),
        EventRequest: handler.NewEventRequestHandler(eventRequestService),
        Templates:    handler.NewTemplateHandler(templateService),
        Stats:        handler.NewStatsHandler(statsService),
        Moderation:   handler.NewModerationHandler(moderationService),
        Points:       handler.NewPointsHandler(pointsService),
        Welcome:      handler.NewWelcomeHandler(welcomeService),
        Billing:      handler.NewBillingHandler(billingService, log),
        Bot: handler.NewBotHandler(
            eventService,
            statsService,
            factionService,
            userService,
            templateService,
            welcomeService,
            moderationService,
            log,
            userRepo,
            factionRepo,
            templateRepo,
            factionConfigs,
        ),
    }

    authMiddleware := middleware.NewAuthMiddleware(authService)
    rbacMiddleware := middleware.NewRBACMiddleware(db)

    middlewares := &Middleware{
        RequestID:            middleware.RequestIDMiddleware(),
        Logger:               middleware.LoggerMiddleware(log),
        Recovery:             middleware.RecoveryMiddleware(log, cfg.Environment),
        CORS:                 middleware.CORSMiddleware(cfg),
        RateLimit:            middleware.RateLimitMiddleware(),
        Auth:                 authMiddleware.Handler(),
        BotAuth:              middleware.BotAuthMiddleware(),
        RequireOwner:         rbacMiddleware.RequireOwner(),
        RequirePermission:    rbacMiddleware.RequirePermission,
        RequireAnyPermission: rbacMiddleware.RequireAnyPermission,
        RequireMinRank:       rbacMiddleware.RequireMinRankLevel,
        RequireHigherRank:    rbacMiddleware.RequireHigherRank,
        RequireAdmin:         requireAdminRole(db),
    }

    return handlers, middlewares
}

func useIfNotNil(group gin.IRoutes, handlers ...gin.HandlerFunc) {
    filtered := make([]gin.HandlerFunc, 0, len(handlers))
    for i := range handlers {
        if handlers[i] != nil {
            filtered = append(filtered, handlers[i])
        }
    }
    if len(filtered) > 0 {
        group.Use(filtered...)
    }
}

func noOp() gin.HandlerFunc {
    return func(c *gin.Context) {
        c.Next()
    }
}

func requireAdminRole(db *gorm.DB) gin.HandlerFunc {
    return func(c *gin.Context) {
        uid := c.GetString("user_id")
        userID, err := uuid.Parse(uid)
        if err != nil {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"success": false, "error": gin.H{"code": "AUTH_REQUIRED", "message": "authentication required"}})
            return
        }

        var user models.User
        if err := db.WithContext(c.Request.Context()).Select("global_role").Where("id = ?", userID).First(&user).Error; err != nil {
            c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"success": false, "error": gin.H{"code": "FORBIDDEN", "message": "Insufficient permissions"}})
            return
        }
        if strings.ToLower(user.GlobalRole) != "admin" {
            c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"success": false, "error": gin.H{"code": "FORBIDDEN", "message": "Insufficient permissions"}})
            return
        }

        c.Next()
    }
}

type memberStore struct {
    db *gorm.DB
}

func (s *memberStore) AddMember(ctx context.Context, member *models.FactionUser) error {
    return s.db.WithContext(ctx).Create(member).Error
}

func (s *memberStore) FindMember(ctx context.Context, factionID, userID uuid.UUID) (*models.FactionUser, error) {
    return s.FindFactionUser(ctx, factionID, userID)
}

func (s *memberStore) CountMembers(ctx context.Context, factionID uuid.UUID) (int64, error) {
    var total int64
    err := s.db.WithContext(ctx).Model(&models.FactionUser{}).Where("faction_id = ? AND is_active = true", factionID).Count(&total).Error
    return total, err
}

func (s *memberStore) FindFactionUser(ctx context.Context, factionID, userID uuid.UUID) (*models.FactionUser, error) {
    var member models.FactionUser
    err := s.db.WithContext(ctx).Preload("Rank").Where("faction_id = ? AND user_id = ? AND is_active = true", factionID, userID).First(&member).Error
    if err == gorm.ErrRecordNotFound {
        return nil, nil
    }
    if err != nil {
        return nil, err
    }
    return &member, nil
}

func (s *memberStore) UpdateFactionUser(ctx context.Context, member *models.FactionUser) error {
    return s.db.WithContext(ctx).Save(member).Error
}

func (s *memberStore) ListFactionUsersByRank(ctx context.Context, factionID, rankID uuid.UUID) ([]models.FactionUser, error) {
    var members []models.FactionUser
    err := s.db.WithContext(ctx).Where("faction_id = ? AND rank_id = ? AND is_active = true", factionID, rankID).Find(&members).Error
    return members, err
}

func (s *memberStore) CreateRankHistory(ctx context.Context, history *models.RankHistory) error {
    return s.db.WithContext(ctx).Create(history).Error
}

func (s *memberStore) GetPromoLock(ctx context.Context, factionUserID uuid.UUID) (*models.PromoLock, error) {
    var lock models.PromoLock
    err := s.db.WithContext(ctx).Where("faction_user_id = ?", factionUserID).Order("created_at DESC").First(&lock).Error
    if err == gorm.ErrRecordNotFound {
        return nil, nil
    }
    if err != nil {
        return nil, err
    }
    if lock.ExpiresAt != nil && lock.ExpiresAt.Before(time.Now()) {
        return nil, nil
    }
    return &lock, nil
}

func (s *memberStore) GetFactionUserByID(ctx context.Context, id uuid.UUID) (*models.FactionUser, error) {
    var member models.FactionUser
    err := s.db.WithContext(ctx).Where("id = ?", id).First(&member).Error
    if err == gorm.ErrRecordNotFound {
        return nil, nil
    }
    if err != nil {
        return nil, err
    }
    return &member, nil
}

func (s *memberStore) GetFactionUserByUserAndFaction(ctx context.Context, factionID, userID uuid.UUID) (*models.FactionUser, error) {
    return s.FindFactionUser(ctx, factionID, userID)
}

func (s *memberStore) ResolveFactionUserID(ctx context.Context, factionID, userID uuid.UUID) (*uuid.UUID, error) {
    member, err := s.FindFactionUser(ctx, factionID, userID)
    if err != nil || member == nil {
        return nil, err
    }
    id := member.ID
    return &id, nil
}

func (s *memberStore) ListFactionUserIDs(ctx context.Context, factionID uuid.UUID) ([]uuid.UUID, error) {
    var ids []uuid.UUID
    err := s.db.WithContext(ctx).Model(&models.FactionUser{}).Where("faction_id = ? AND is_active = true", factionID).Pluck("id", &ids).Error
    return ids, err
}

func (s *memberStore) GetDefaultRank(ctx context.Context, factionID uuid.UUID) (*models.Rank, error) {
    var rank models.Rank
    err := s.db.WithContext(ctx).Where("faction_id = ? AND is_default = true", factionID).First(&rank).Error
    if err == gorm.ErrRecordNotFound {
        return nil, nil
    }
    if err != nil {
        return nil, err
    }
    return &rank, nil
}

func (s *memberStore) AssignRank(ctx context.Context, factionID, userID, rankID uuid.UUID) error {
    return s.db.WithContext(ctx).Model(&models.FactionUser{}).Where("faction_id = ? AND user_id = ? AND is_active = true", factionID, userID).Update("rank_id", rankID).Error
}

type factionConfigStore struct {
    db *gorm.DB
}

func (s *factionConfigStore) CreateDefaultConfig(ctx context.Context, factionID uuid.UUID) error {
    cfg := models.FactionConfig{
        ID:        uuid.New(),
        FactionID: factionID,
        Timezone:  "UTC",
        Locale:    "en-US",
        Settings:  datatypes.NewJSONType(map[string]interface{}{}),
    }
    return s.db.WithContext(ctx).Create(&cfg).Error
}

func (s *factionConfigStore) GetConfigByFactionID(ctx context.Context, factionID uuid.UUID) (*models.FactionConfig, error) {
	var cfg models.FactionConfig
	err := s.db.WithContext(ctx).Where("faction_id = ?", factionID).First(&cfg).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &cfg, nil
}

type welcomeStore struct {
    db *gorm.DB
}

func (s *welcomeStore) GetConfig(ctx context.Context, factionID uuid.UUID) (*models.WelcomeConfig, error) {
    var cfg models.WelcomeConfig
    err := s.db.WithContext(ctx).Where("faction_id = ?", factionID).First(&cfg).Error
    if err == gorm.ErrRecordNotFound {
        return nil, nil
    }
    if err != nil {
        return nil, err
    }
    return &cfg, nil
}

func (s *welcomeStore) UpsertConfig(ctx context.Context, cfg *models.WelcomeConfig) (*models.WelcomeConfig, error) {
    if cfg.ID == uuid.Nil {
        cfg.ID = uuid.New()
    }
    if err := s.db.WithContext(ctx).Save(cfg).Error; err != nil {
        return nil, err
    }
    return cfg, nil
}
