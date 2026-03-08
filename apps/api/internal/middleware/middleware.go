package middleware

import (
	"github.com/faction-hub/api/internal/config"
	"github.com/faction-hub/api/internal/service"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// Middleware wires middleware constructors with required dependencies.
type Middleware struct {
	Auth AuthMiddleware
	RBAC *RBACMiddleware
}

func New(cfg *config.Config, db *gorm.DB, log *zap.Logger, authService service.AuthService) *Middleware {
	return &Middleware{
		Auth: NewAuthMiddleware(authService),
		RBAC: NewRBACMiddleware(db),
	}
}
