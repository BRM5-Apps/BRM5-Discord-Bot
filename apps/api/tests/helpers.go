package tests

import (
	"fmt"
	"time"

	"github.com/faction-hub/api/internal/config"
	"github.com/faction-hub/api/internal/handler"
	"github.com/faction-hub/api/internal/middleware"
	"github.com/faction-hub/api/internal/models"
	"github.com/faction-hub/api/internal/repository"
	"github.com/faction-hub/api/internal/routes"
	"github.com/faction-hub/api/internal/service"
	applogger "github.com/faction-hub/api/pkg/logger"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const (
	TestJWTSecret     = "test-jwt-secret-for-testing-only"
	TestBotAPIKey     = "test-bot-api-key"
	TestNextAuthSecret = "test-nextauth-secret"
)

// SetupTestDB creates a test database connection
// Uses TEST_DB_URL environment variable if set, otherwise creates in-memory SQLite
func SetupTestDB(t interface{ Helper(); Cleanup(func()); Logf(string, ...interface{}) }) *gorm.DB {
	t.Helper()

	var db *gorm.DB
	var err error

	testDBURL := "" // os.Getenv("TEST_DB_URL") - disabled for now
	
	if testDBURL != "" {
		// Use PostgreSQL for integration tests
		db, err = gorm.Open(postgres.Open(testDBURL), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Silent),
		})
	} else {
		// Use SQLite for unit tests
		db, err = gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Silent),
		})
	}

	if err != nil {
		t.Logf("Failed to connect to test database: %v", err)
		panic(err)
	}

	// Run migrations
	if err := models.AutoMigrate(db); err != nil {
		t.Logf("Failed to run migrations: %v", err)
		panic(err)
	}

	// Cleanup function - close DB and drop tables
	t.Cleanup(func() {
		sqlDB, _ := db.DB()
		if sqlDB != nil {
			sqlDB.Close()
		}
	})

	return db
}

// SetupTestRouter creates a Gin router with all middleware and routes
func SetupTestRouter(db *gorm.DB, cfg *config.Config) *gin.Engine {
	gin.SetMode(gin.TestMode)

	log, _ := applogger.New(cfg.Environment)
	r := gin.New()

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	factionRepo := repository.NewFactionRepository(db)
	rankRepo := repository.NewRankRepository(db)
	permissionRepo := repository.NewPermissionRepository(db)
	eventRepo := repository.NewEventRepository(db)
	eventRequestRepo := repository.NewEventRequestRepository(db)
	templateRepo := repository.NewTemplateRepository(db)
	statsRepo := repository.NewStatsRepository(db)
	moderationRepo := repository.NewModerationRepository(db)
	pointsRepo := repository.NewPointsRepository(db)
	billingRepo := repository.NewBillingRepository(db)

	// Initialize services
	authService := service.NewAuthService(userRepo, log, cfg.JWTSecret, cfg.NextAuthSecret, cfg.BotAPIKey, cfg.APITokenExpiration)
	factionService := service.NewFactionService(factionRepo, rankRepo, nil, nil, permissionRepo)
	userService := service.NewUserService(userRepo, factionRepo)
	rankService := service.NewRankService(rankRepo, nil, nil)
	eventService := service.NewEventService(eventRepo, factionRepo, rankRepo, permissionRepo, pointsRepo, statsRepo)
	eventRequestService := service.NewEventRequestService(eventRequestRepo, eventRepo)
	templateService := service.NewTemplateService(templateRepo)
	statsService := service.NewStatsService(statsRepo, nil)
	moderationService := service.NewModerationService(moderationRepo)
	pointsService := service.NewPointsService(pointsRepo, nil)
	welcomeService := service.NewWelcomeService(nil, nil, nil)
	billingService := service.NewBillingService(billingRepo, factionRepo, cfg)
	featureGate := service.NewFeatureGate(billingRepo)
	permissionService := service.NewPermissionService(permissionRepo)

	// Initialize RBAC middleware
	rbac := middleware.NewRBACMiddleware(db)

	// Initialize handlers
	h := &routes.Handlers{
		Health:       handler.NewHealthHandler("test"),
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
		Bot:          handler.NewBotHandler(eventService, statsService, factionService, userService, templateService, welcomeService, moderationService, log, userRepo, factionRepo, templateRepo, nil),
	}

	// Suppress unused variable warnings for services used only above
	_ = featureGate
	_ = permissionService

	// Initialize middleware
	authMw := middleware.NewAuthMiddleware(authService)
	mw := &routes.Middleware{
		RequestID:            middleware.RequestIDMiddleware(),
		Logger:               middleware.LoggerMiddleware(log),
		Recovery:             gin.Recovery(),
		CORS:                 middleware.CORSMiddleware(cfg),
		RateLimit:            middleware.RateLimitMiddleware(),
		Auth:                 authMw.Handler(),
		BotAuth:              middleware.BotAuthMiddleware(),
		RequireOwner:         rbac.RequireOwner(),
		RequirePermission:    rbac.RequirePermission,
		RequireAnyPermission: rbac.RequireAnyPermission,
		RequireMinRank:       rbac.RequireMinRankLevel,
		RequireHigherRank:    rbac.RequireHigherRank,
		RequireAdmin:         rbac.RequireOwner(), // placeholder: use owner check as admin
	}

	// Register routes
	routes.RegisterRoutes(r, h, mw)

	return r
}

// CreateTestUser creates a test user in the database
func CreateTestUser(db *gorm.DB, discordID, username string) *models.User {
	user := &models.User{
		ID:        uuid.New(),
		DiscordID: discordID,
		Username:  username,
		AvatarURL: "https://cdn.discordapp.com/avatars/" + discordID + "/test.png",
		GlobalRole: "user",
	}

	if err := db.Create(user).Error; err != nil {
		panic(fmt.Sprintf("failed to create test user: %v", err))
	}

	return user
}

// CreateTestAdmin creates a test admin user
func CreateTestAdmin(db *gorm.DB, discordID, username string) *models.User {
	user := &models.User{
		ID:        uuid.New(),
		DiscordID: discordID,
		Username:  username,
		AvatarURL: "https://cdn.discordapp.com/avatars/" + discordID + "/test.png",
		GlobalRole: "admin",
	}

	if err := db.Create(user).Error; err != nil {
		panic(fmt.Sprintf("failed to create test admin: %v", err))
	}

	return user
}

// CreateTestFaction creates a test faction with default ranks
func CreateTestFaction(db *gorm.DB, ownerID uuid.UUID, guildID string) *models.Faction {
	faction := &models.Faction{
		ID:             uuid.New(),
		Name:           "Test Faction",
		DiscordGuildID: guildID,
		OwnerID:        ownerID,
		Description:    "A test faction for unit testing",
		SubscriptionTier: "free",
	}

	if err := db.Create(faction).Error; err != nil {
		panic(fmt.Sprintf("failed to create test faction: %v", err))
	}

	// Create default ranks
	ranks := []models.Rank{
		{ID: uuid.New(), FactionID: &faction.ID, Name: "Recruit", Level: 0, IsDefault: true},
		{ID: uuid.New(), FactionID: &faction.ID, Name: "Member", Level: 1, IsDefault: false},
		{ID: uuid.New(), FactionID: &faction.ID, Name: "Officer", Level: 2, IsDefault: false},
		{ID: uuid.New(), FactionID: &faction.ID, Name: "Leader", Level: 3, IsDefault: false},
	}

	for _, rank := range ranks {
		if err := db.Create(&rank).Error; err != nil {
			panic(fmt.Sprintf("failed to create test rank: %v", err))
		}
	}

	return faction
}

// CreateTestFactionUser creates a faction membership record with rank
func CreateTestFactionUser(db *gorm.DB, factionID, userID, rankID uuid.UUID) *models.FactionUser {
	factionUser := &models.FactionUser{
		ID:        uuid.New(),
		FactionID: factionID,
		UserID:    userID,
		RankID:    &rankID,
		IsActive:  true,
	}

	if err := db.Create(factionUser).Error; err != nil {
		panic(fmt.Sprintf("failed to create test faction user: %v", err))
	}

	return factionUser
}

// CreateTestEvent creates a test event
func CreateTestEvent(db *gorm.DB, factionID uuid.UUID, hostID uuid.UUID, eventTypeID *uuid.UUID) *models.Event {
	event := &models.Event{
		ID:             uuid.New(),
		FactionID:      &factionID,
		Title:          "Test Event",
		Description:    "A test event for unit testing",
		ScheduledStart: time.Now().Add(24 * time.Hour),
		HostUserID:     &hostID,
		EventTypeID:    eventTypeID,
		Status:         "scheduled",
	}

	if err := db.Create(event).Error; err != nil {
		panic(fmt.Sprintf("failed to create test event: %v", err))
	}

	return event
}

// CreateTestPermission creates a test permission
func CreateTestPermission(db *gorm.DB, key, name, category string) *models.Permission {
	permission := &models.Permission{
		ID:          uuid.New(),
		Key:         key,
		Description: "Test permission: " + name,
		Category:    category,
	}

	if err := db.Create(permission).Error; err != nil {
		panic(fmt.Sprintf("failed to create test permission: %v", err))
	}

	return permission
}

// AssignPermissionToRank assigns a permission to a rank via join table
func AssignPermissionToRank(db *gorm.DB, rankID, permissionID uuid.UUID) {
	rankPerm := &models.RankPermission{
		RankID:       rankID,
		PermissionID: permissionID,
	}

	if err := db.Create(rankPerm).Error; err != nil {
		panic(fmt.Sprintf("failed to assign permission to rank: %v", err))
	}
}

// AuthHeader generates a valid JWT Authorization header for testing
func AuthHeader(userID uuid.UUID, discordID, username string) string {
	claims := &service.Claims{
		UserID:    userID.String(),
		DiscordID: discordID,
		Username:  username,
		AvatarURL: "https://cdn.discordapp.com/avatars/test.png",
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			Issuer:    "faction-hub",
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(TestJWTSecret))
	if err != nil {
		panic(fmt.Sprintf("failed to generate test JWT: %v", err))
	}

	return "Bearer " + tokenString
}

// BotAuthHeader generates bot API key header for testing
func BotAuthHeader() map[string]string {
	return map[string]string{
		"X-API-Key": TestBotAPIKey,
	}
}

// TestConfig returns a test configuration
func TestConfig() *config.Config {
	return &config.Config{
		Database: config.DatabaseConfig{
			Host:     "localhost",
			Port:     "5432",
			User:     "test",
			Password: "test",
			Name:     "test_db",
			SSLMode:  "disable",
		},
		JWTSecret:      TestJWTSecret,
		NextAuthSecret: TestNextAuthSecret,
		BotAPIKey:      TestBotAPIKey,
		ServerPort:     "8080",
		AllowedOrigins: []string{"http://localhost:3000"},
		Environment:    "test",
	}
}

// CleanupDB truncates all tables for clean test state
func CleanupDB(db *gorm.DB) {
	tables := []string{
		"event_attendance", "event_logs", "event_rsvps", "event_buttons", "events",
		"event_types", "rank_permissions", "rank_promotions", "rank_histories",
		"promo_locks", "point_transactions", "user_points", "promotion_flags",
		"promotion_thresholds", "faction_users", "faction_hub_users",
		"faction_hub_factions", "ranks", "permissions", "punishments",
		"pl5_blacklist", "pl5_blacklist_configs", "embed_templates",
		"container_templates", "text_templates", "welcome_configs",
		"faction_configs", "faction_hub_configs", "user_stats", "user_daily_stats",
		"faction_stats", "faction_hub_stats", "guild_daily_stats",
		"faction_hub_daily_stats", "scheduled_messages", "reaction_roles",
		"subscriptions", "factions", "faction_hubs", "users",
	}

	for _, table := range tables {
		db.Exec("DELETE FROM " + table)
	}
}

// GetDefaultRank returns the default rank for a faction
func GetDefaultRank(db *gorm.DB, factionID uuid.UUID) *models.Rank {
	var rank models.Rank
	if err := db.Where("faction_id = ? AND is_default = true", factionID).First(&rank).Error; err != nil {
		return nil
	}
	return &rank
}

// CreateTestEventType creates a test event type
func CreateTestEventType(db *gorm.DB, factionID uuid.UUID, name string, defaultPoints int) *models.EventType {
	eventType := &models.EventType{
		ID:            uuid.New(),
		FactionID:     &factionID,
		Name:          name,
		DefaultPoints: defaultPoints,
	}

	if err := db.Create(eventType).Error; err != nil {
		panic(fmt.Sprintf("failed to create test event type: %v", err))
	}

	return eventType
}

// CreateTestUserPoints creates user points record
func CreateTestUserPoints(db *gorm.DB, factionUserID uuid.UUID, monthly, weekly, allTime int) *models.UserPoints {
	points := &models.UserPoints{
		ID:              uuid.New(),
		FactionUserID:   factionUserID,
		MonthlyPoints:   monthly,
		WeeklyPoints:    weekly,
		TotalPoints:     allTime,
	}

	if err := db.Create(points).Error; err != nil {
		panic(fmt.Sprintf("failed to create test user points: %v", err))
	}

	return points
}
