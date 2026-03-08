package handler

import (
	"net/http"

	dtoreq "github.com/faction-hub/api/internal/dto/request"
	dtoresp "github.com/faction-hub/api/internal/dto/response"
	"github.com/faction-hub/api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	apiresponse "github.com/faction-hub/api/pkg/response"
)

type FactionHandler struct {
	factionService service.FactionService
}

func NewFactionHandler(factionService service.FactionService) *FactionHandler {
	return &FactionHandler{factionService: factionService}
}

func (h *FactionHandler) RegisterRoutes(group *gin.RouterGroup) {
	group.GET("", h.ListUserFactions)
	group.POST("", h.CreateFaction)
	group.GET(":factionId", h.GetFaction)
	group.PATCH(":factionId", h.UpdateFaction)
	group.DELETE(":factionId", h.DeleteFaction)
}

// ListUserFactions godoc
// @Summary List authenticated user's factions
// @Tags factions
// @Produce json
// @Success 200 {object} response.Envelope
// @Router /api/v1/factions [get]
func (h *FactionHandler) ListUserFactions(c *gin.Context) {
	userID, err := userIDFromContext(c)
	if err != nil {
		writeServiceError(c, err, "AUTH_CONTEXT_INVALID", "invalid auth context")
		return
	}

	items, svcErr := h.factionService.ListUserFactions(c.Request.Context(), userID)
	if svcErr != nil {
		writeServiceError(c, svcErr, "FACTION_LIST_FAILED", "failed to list factions")
		return
	}

	apiresponse.Success(c, http.StatusOK, dtoresp.UserFactionsViewResponse{Items: items})
}

// CreateFaction godoc
// @Summary Create faction
// @Tags factions
// @Accept json
// @Produce json
// @Param body body request.CreateFactionRequest true "Create faction request"
// @Success 201 {object} response.Envelope
// @Router /api/v1/factions [post]
func (h *FactionHandler) CreateFaction(c *gin.Context) {
	var req dtoreq.CreateFactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "FACTION_BAD_REQUEST", "invalid request body")
		return
	}

	ownerID, err := userIDFromContext(c)
	if err != nil {
		writeServiceError(c, err, "AUTH_CONTEXT_INVALID", "invalid auth context")
		return
	}

	faction, svcErr := h.factionService.CreateFaction(c.Request.Context(), ownerID, req.Name, req.GuildID)
	if svcErr != nil {
		writeServiceError(c, svcErr, "FACTION_CREATE_FAILED", "failed to create faction")
		return
	}

	apiresponse.Success(c, http.StatusCreated, dtoresp.FactionResponse{Faction: faction})
}

// GetFaction godoc
// @Summary Get faction details
// @Tags factions
// @Produce json
// @Param factionId path string true "Faction ID"
// @Success 200 {object} response.Envelope
// @Router /api/v1/factions/{factionId} [get]
func (h *FactionHandler) GetFaction(c *gin.Context) {
	factionID, err := uuid.Parse(c.Param("factionId"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "FACTION_ID_INVALID", "invalid faction id")
		return
	}

	faction, svcErr := h.factionService.GetFaction(c.Request.Context(), factionID)
	if svcErr != nil {
		writeServiceError(c, svcErr, "FACTION_GET_FAILED", "failed to get faction")
		return
	}

	apiresponse.Success(c, http.StatusOK, dtoresp.FactionResponse{Faction: faction})
}

// UpdateFaction godoc
// @Summary Update faction
// @Tags factions
// @Accept json
// @Produce json
// @Param factionId path string true "Faction ID"
// @Param body body request.UpdateFactionRequest true "Update faction request"
// @Success 200 {object} response.Envelope
// @Router /api/v1/factions/{factionId} [patch]
func (h *FactionHandler) UpdateFaction(c *gin.Context) {
	factionID, err := uuid.Parse(c.Param("factionId"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "FACTION_ID_INVALID", "invalid faction id")
		return
	}

	requesterID, err := userIDFromContext(c)
	if err != nil {
		writeServiceError(c, err, "AUTH_CONTEXT_INVALID", "invalid auth context")
		return
	}

	var req dtoreq.UpdateFactionRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
		apiresponse.Error(c, http.StatusBadRequest, "FACTION_BAD_REQUEST", "invalid request body")
		return
	}

	updated, svcErr := h.factionService.UpdateFaction(c.Request.Context(), factionID, service.FactionUpdateInput{
		RequesterID: requesterID,
		Name:        req.Name,
		Description: req.Description,
		IconURL:     req.IconURL,
	})
	if svcErr != nil {
		writeServiceError(c, svcErr, "FACTION_UPDATE_FAILED", "failed to update faction")
		return
	}

	apiresponse.Success(c, http.StatusOK, dtoresp.FactionResponse{Faction: updated})
}

// DeleteFaction godoc
// @Summary Delete faction
// @Tags factions
// @Produce json
// @Param factionId path string true "Faction ID"
// @Success 200 {object} response.Envelope
// @Router /api/v1/factions/{factionId} [delete]
func (h *FactionHandler) DeleteFaction(c *gin.Context) {
	factionID, err := uuid.Parse(c.Param("factionId"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "FACTION_ID_INVALID", "invalid faction id")
		return
	}
	requesterID, err := userIDFromContext(c)
	if err != nil {
		writeServiceError(c, err, "AUTH_CONTEXT_INVALID", "invalid auth context")
		return
	}

	if svcErr := h.factionService.DeleteFaction(c.Request.Context(), factionID, requesterID); svcErr != nil {
		writeServiceError(c, svcErr, "FACTION_DELETE_FAILED", "failed to delete faction")
		return
	}
	apiresponse.Success(c, http.StatusOK, gin.H{"deleted": true})
}
