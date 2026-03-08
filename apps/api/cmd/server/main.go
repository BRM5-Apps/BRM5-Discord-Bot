package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/faction-hub/api/internal/config"
	"github.com/faction-hub/api/internal/models"
	"github.com/faction-hub/api/internal/routes"
	"github.com/faction-hub/api/pkg/logger"
	"github.com/faction-hub/api/pkg/validator"
	"github.com/gin-gonic/gin"
	"github.com/golang-migrate/migrate/v4"
	postgresmigrate "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	gozap "go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		panic(fmt.Errorf("load config: %w", err))
	}

	log, err := logger.New(cfg.Environment)
	if err != nil {
		panic(fmt.Errorf("init logger: %w", err))
	}
	defer func() { _ = log.Sync() }()

	if err := validator.Setup(); err != nil {
		log.Fatal("validator setup failed", gozap.Error(err))
	}

	db, err := newGormDB(cfg)
	if err != nil {
		log.Fatal("database connection failed", gozap.Error(err))
	}

	if err := runMigrations(db); err != nil {
		log.Fatal("migration run failed", gozap.Error(err))
	}

	r := gin.New()
	handlers, middleware := routes.InitDependencies(db, cfg)
	routes.RegisterRoutes(r, handlers, middleware)

	server := &http.Server{
		Addr:              ":" + cfg.ServerPort,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Info("server starting", gozap.String("port", cfg.ServerPort))
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal("server stopped unexpectedly", gozap.Error(err))
	}
}

func newGormDB(cfg *config.Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Name,
		cfg.Database.SSLMode,
	)

	return gorm.Open(postgres.Open(dsn), &gorm.Config{})
}

func runMigrations(db *gorm.DB) error {
	// First, apply automatic GORM migrations for all models
	if err := models.AutoMigrate(db); err != nil {
		return fmt.Errorf("auto migrate models: %w", err)
	}

	// Then, run any explicit SQL migrations from internal/database/migrations
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("resolve sql db: %w", err)
	}

	driver, err := postgresmigrate.WithInstance(sqlDB, &postgresmigrate.Config{})
	if err != nil {
		return fmt.Errorf("create migrate driver: %w", err)
	}

	m, err := migrate.NewWithDatabaseInstance("file://internal/database/migrations", "postgres", driver)
	if err != nil {
		return fmt.Errorf("create migrate instance: %w", err)
	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("apply migrations: %w", err)
	}

	return nil
}
