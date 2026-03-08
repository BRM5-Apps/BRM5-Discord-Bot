package handler

import (
	"net/http"

	dtoreq "github.com/faction-hub/api/internal/dto/request"
	"github.com/faction-hub/api/internal/models"
	"github.com/faction-hub/api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	apiresponse "github.com/faction-hub/api/pkg/response"
)

type WelcomeHandler struct { svc service.WelcomeService }

func NewWelcomeHandler(svc service.WelcomeService) *WelcomeHandler { return &WelcomeHandler{svc: svc} }

func (h *WelcomeHandler) RegisterRoutes(group *gin.RouterGroup) {
	group.GET(":factionId/welcome-config", h.GetConfig)
	group.PATCH(":factionId/welcome-config", h.UpdateConfig)
}

func (h *WelcomeHandler) GetConfig(c *gin.Context) {
	factionID, err := uuid.Parse(c.Param("factionId")); if err != nil { apiresponse.Error(c, http.StatusBadRequest, "FACTION_ID_INVALID", "invalid faction id"); return }
	cfg, svcErr := h.svc.GetConfig(c.Request.Context(), factionID)
	if svcErr != nil { writeServiceError(c, svcErr, "WELCOME_GET_FAILED", "failed to get welcome config"); return }
	apiresponse.Success(c, http.StatusOK, cfg)
}

func (h *WelcomeHandler) UpdateConfig(c *gin.Context) {
	factionID, err := uuid.Parse(c.Param("factionId")); if err != nil { apiresponse.Error(c, http.StatusBadRequest, "FACTION_ID_INVALID", "invalid faction id"); return }
	var req dtoreq.UpdateWelcomeConfigRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil { apiresponse.Error(c, http.StatusBadRequest, "WELCOME_BAD_REQUEST", "invalid request body"); return }
	cfg := &models.WelcomeConfig{FactionID: factionID, Enabled: req.Enabled, ChannelID: req.ChannelID, MessageText: req.MessageText}
	updated, svcErr := h.svc.UpdateConfig(c.Request.Context(), cfg)
	if svcErr != nil { writeServiceError(c, svcErr, "WELCOME_UPDATE_FAILED", "failed to update welcome config"); return }
	apiresponse.Success(c, http.StatusOK, updated)
}
