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

type RankHandler struct {
	rankService service.RankService
}

func NewRankHandler(rankService service.RankService) *RankHandler {
	return &RankHandler{rankService: rankService}
}

func (h *RankHandler) RegisterRoutes(group *gin.RouterGroup) {
	group.GET(":factionId/ranks", h.ListRanks)
	group.POST(":factionId/ranks", h.CreateRank)
	group.PATCH(":factionId/ranks/:rankId", h.UpdateRank)
	group.DELETE(":factionId/ranks/:rankId", h.DeleteRank)
	group.POST(":factionId/ranks/promote", h.Promote)
	group.POST(":factionId/ranks/demote", h.Demote)
}

func (h *RankHandler) ListRanks(c *gin.Context) {
	factionID, err := uuid.Parse(c.Param("factionId"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "FACTION_ID_INVALID", "invalid faction id")
		return
	}
	ranks, svcErr := h.rankService.ListRanks(c.Request.Context(), factionID)
	if svcErr != nil {
		writeServiceError(c, svcErr, "RANK_LIST_FAILED", "failed to list ranks")
		return
	}
	apiresponse.Success(c, http.StatusOK, dtoresp.RanksResponse{Ranks: ranks})
}

func (h *RankHandler) CreateRank(c *gin.Context) {
	factionID, err := uuid.Parse(c.Param("factionId"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "FACTION_ID_INVALID", "invalid faction id")
		return
	}
	var req dtoreq.CreateRankRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
		apiresponse.Error(c, http.StatusBadRequest, "RANK_BAD_REQUEST", "invalid request body")
		return
	}
	rank, svcErr := h.rankService.CreateRank(c.Request.Context(), factionID, req.Name, req.Level, req.PermissionIDs)
	if svcErr != nil {
		writeServiceError(c, svcErr, "RANK_CREATE_FAILED", "failed to create rank")
		return
	}
	apiresponse.Success(c, http.StatusCreated, rank)
}

func (h *RankHandler) UpdateRank(c *gin.Context) {
	rankID, err := uuid.Parse(c.Param("rankId"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "RANK_ID_INVALID", "invalid rank id")
		return
	}
	var req dtoreq.UpdateRankRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
		apiresponse.Error(c, http.StatusBadRequest, "RANK_BAD_REQUEST", "invalid request body")
		return
	}
	updated, svcErr := h.rankService.UpdateRank(c.Request.Context(), rankID, service.RankUpdateInput{Name: req.Name, Level: req.Level, Color: req.Color, IconURL: req.IconURL, IsDefault: req.IsDefault})
	if svcErr != nil {
		writeServiceError(c, svcErr, "RANK_UPDATE_FAILED", "failed to update rank")
		return
	}
	apiresponse.Success(c, http.StatusOK, updated)
}

func (h *RankHandler) DeleteRank(c *gin.Context) {
	rankID, err := uuid.Parse(c.Param("rankId"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "RANK_ID_INVALID", "invalid rank id")
		return
	}
	if svcErr := h.rankService.DeleteRank(c.Request.Context(), rankID); svcErr != nil {
		writeServiceError(c, svcErr, "RANK_DELETE_FAILED", "failed to delete rank")
		return
	}
	apiresponse.Success(c, http.StatusOK, gin.H{"deleted": true})
}

func (h *RankHandler) Promote(c *gin.Context) {
	factionID, err := uuid.Parse(c.Param("factionId"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "FACTION_ID_INVALID", "invalid faction id")
		return
	}
	promoterID, err := userIDFromContext(c)
	if err != nil {
		writeServiceError(c, err, "AUTH_CONTEXT_INVALID", "invalid auth context")
		return
	}
	var req dtoreq.PromoteDemoteRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
		apiresponse.Error(c, http.StatusBadRequest, "RANK_BAD_REQUEST", "invalid request body")
		return
	}
	if svcErr := h.rankService.PromoteUser(c.Request.Context(), factionID, req.UserID, promoterID); svcErr != nil {
		writeServiceError(c, svcErr, "RANK_PROMOTE_FAILED", "failed to promote user")
		return
	}
	apiresponse.Success(c, http.StatusOK, gin.H{"promoted": true})
}

func (h *RankHandler) Demote(c *gin.Context) {
	factionID, err := uuid.Parse(c.Param("factionId"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "FACTION_ID_INVALID", "invalid faction id")
		return
	}
	demoterID, err := userIDFromContext(c)
	if err != nil {
		writeServiceError(c, err, "AUTH_CONTEXT_INVALID", "invalid auth context")
		return
	}
	var req dtoreq.PromoteDemoteRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
		apiresponse.Error(c, http.StatusBadRequest, "RANK_BAD_REQUEST", "invalid request body")
		return
	}
	if svcErr := h.rankService.DemoteUser(c.Request.Context(), factionID, req.UserID, demoterID); svcErr != nil {
		writeServiceError(c, svcErr, "RANK_DEMOTE_FAILED", "failed to demote user")
		return
	}
	apiresponse.Success(c, http.StatusOK, gin.H{"demoted": true})
}
