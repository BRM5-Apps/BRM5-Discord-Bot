package handler

import (
	"net/http"

	dtoreq "github.com/faction-hub/api/internal/dto/request"
	"github.com/faction-hub/api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	apiresponse "github.com/faction-hub/api/pkg/response"
)

type PointsHandler struct { svc service.PointsService }

func NewPointsHandler(svc service.PointsService) *PointsHandler { return &PointsHandler{svc: svc} }

func (h *PointsHandler) RegisterRoutes(group *gin.RouterGroup) {
	group.GET(":factionUserId", h.GetUserPoints)
	group.POST("/award", h.Award)
	group.POST("/deduct", h.Deduct)
	group.GET("/promotion-flags", h.ListFlags)
	group.POST("/promotion-flags/process", h.ProcessFlag)
}

func (h *PointsHandler) GetUserPoints(c *gin.Context) {
	factionUserID, err := uuid.Parse(c.Param("factionUserId")); if err != nil { apiresponse.Error(c, http.StatusBadRequest, "FACTION_USER_ID_INVALID", "invalid faction user id"); return }
	points, svcErr := h.svc.GetUserPoints(c.Request.Context(), factionUserID)
	if svcErr != nil { writeServiceError(c, svcErr, "POINTS_GET_FAILED", "failed to get points"); return }
	apiresponse.Success(c, http.StatusOK, points)
}

func (h *PointsHandler) Award(c *gin.Context) {
	var req dtoreq.AwardPointsRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil { apiresponse.Error(c, http.StatusBadRequest, "POINTS_BAD_REQUEST", "invalid request body"); return }
	if svcErr := h.svc.AwardPoints(c.Request.Context(), req.FactionUserID, req.Amount, req.Reason, req.Source, req.ReferenceID); svcErr != nil { writeServiceError(c, svcErr, "POINTS_AWARD_FAILED", "failed to award points"); return }
	apiresponse.Success(c, http.StatusOK, gin.H{"awarded": true})
}

func (h *PointsHandler) Deduct(c *gin.Context) {
	var req dtoreq.DeductPointsRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil { apiresponse.Error(c, http.StatusBadRequest, "POINTS_BAD_REQUEST", "invalid request body"); return }
	if svcErr := h.svc.DeductPoints(c.Request.Context(), req.FactionUserID, req.Amount, req.Reason); svcErr != nil { writeServiceError(c, svcErr, "POINTS_DEDUCT_FAILED", "failed to deduct points"); return }
	apiresponse.Success(c, http.StatusOK, gin.H{"deducted": true})
}

func (h *PointsHandler) ListFlags(c *gin.Context) {
	apiresponse.Success(c, http.StatusOK, gin.H{"items": []interface{}{}})
}

func (h *PointsHandler) ProcessFlag(c *gin.Context) {
	var req dtoreq.ProcessPromotionFlagRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil { apiresponse.Error(c, http.StatusBadRequest, "POINTS_BAD_REQUEST", "invalid request body"); return }
	flag, svcErr := h.svc.ProcessPromotionFlag(c.Request.Context(), req.FlagID, req.ReviewerID, req.Approved)
	if svcErr != nil { writeServiceError(c, svcErr, "POINTS_FLAG_PROCESS_FAILED", "failed to process promotion flag"); return }
	apiresponse.Success(c, http.StatusOK, flag)
}
