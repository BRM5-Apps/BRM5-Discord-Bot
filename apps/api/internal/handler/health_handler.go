package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	apiresponse "github.com/faction-hub/api/pkg/response"
)

type HealthHandler struct {
	startedAt time.Time
	version   string
}

func NewHealthHandler(version string) *HealthHandler {
	return &HealthHandler{startedAt: time.Now(), version: version}
}

func (h *HealthHandler) RegisterRoutes(group *gin.RouterGroup) {
	group.GET("/health", h.Health)
}

// Health godoc
// @Summary Health check
// @Tags health
// @Produce json
// @Success 200 {object} response.Envelope
// @Router /api/v1/health [get]
func (h *HealthHandler) Health(c *gin.Context) {
	uptime := time.Since(h.startedAt).String()
	apiresponse.Success(c, http.StatusOK, gin.H{"status": "ok", "version": h.version, "uptime": uptime})
}
