package main

import (
	"context"
	"net/http"

	"github.com/barekit/golang-boilerplate/internal/config"
	"github.com/barekit/golang-boilerplate/internal/database"
	"github.com/barekit/golang-boilerplate/internal/handler"
	"github.com/barekit/golang-boilerplate/internal/middleware"
	"github.com/barekit/golang-boilerplate/internal/repository"
	"github.com/barekit/golang-boilerplate/internal/routes"
	"github.com/barekit/golang-boilerplate/internal/service"
	"github.com/barekit/golang-boilerplate/pkg/logger"
	"github.com/gin-gonic/gin"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

// @title           Go Boilerplate API
// @version         1.0
// @description     This is a sample server for Go Boilerplate.
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:8080
// @BasePath  /api/v1

// @securityDefinitions.apikey  ApiKeyAuth
// @in                          header
// @name                        Authorization
func main() {
	fx.New(
		fx.Provide(
			// Core Infrastructure
			config.LoadConfig,
			database.NewDatabase,
			logger.NewLogger,

			// Repositories
			repository.NewUserRepository,
			repository.NewRoleRepository,

			// Services
			service.NewJWTService,
			service.NewAuthService,
			service.NewUserService,

			// Middlewares
			middleware.NewMiddleware,

			// Handlers
			handler.NewAuthHandler,
			handler.NewUserHandler,

			// Gin Engine
			gin.Default,
		),
		fx.Invoke(
			// Register Routes
			routes.RegisterRoutes,
			// Start Server
			startServer,
			// Run Migrations
			database.Migrate,
		),
	).Run()
}

func startServer(lc fx.Lifecycle, r *gin.Engine, cfg *config.Config, log *zap.Logger) {
	srv := &http.Server{
		Addr:    ":" + cfg.Server.Port,
		Handler: r,
	}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			log.Info("Starting server", zap.String("port", cfg.Server.Port))
			go func() {
				if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
					log.Fatal("Server failed to start", zap.Error(err))
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			log.Info("Stopping server")
			return srv.Shutdown(ctx)
		},
	})
}
