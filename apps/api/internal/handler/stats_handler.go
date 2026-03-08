package handler

import (
	"net/http"
	"strconv"
	"time"

	dtoreq "github.com/faction-hub/api/internal/dto/request"
	dtoresp "github.com/faction-hub/api/internal/dto/response"
	"github.com/faction-hub/api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	apiresponse "github.com/faction-hub/api/pkg/response"
)

type StatsHandler struct { svc service.StatsService }

func NewStatsHandler(svc service.StatsService) *StatsHandler { return &StatsHandler{svc: svc} }

func (h *StatsHandler) RegisterRoutes(group *gin.RouterGroup) {
	group.GET(":factionId/stats", h.Overview)
	group.GET(":factionId/stats/daily", h.Daily)
	group.GET(":factionId/stats/leaderboard", h.Leaderboard)
}

func (h *StatsHandler) Overview(c *gin.Context) {
	factionID, err := uuid.Parse(c.Param("factionId")); if err != nil { apiresponse.Error(c, http.StatusBadRequest, "FACTION_ID_INVALID", "invalid faction id"); return }
	overview, svcErr := h.svc.GetFactionOverview(c.Request.Context(), factionID)
	if svcErr != nil { writeServiceError(c, svcErr, "STATS_OVERVIEW_FAILED", "failed to get stats overview"); return }
	apiresponse.Success(c, http.StatusOK, dtoresp.FactionOverviewResponse{Overview: overview})
}

func (h *StatsHandler) Daily(c *gin.Context) {
	factionID, err := uuid.Parse(c.Param("factionId")); if err != nil { apiresponse.Error(c, http.StatusBadRequest, "FACTION_ID_INVALID", "invalid faction id"); return }
	var q dtoreq.StatsDailyQuery
	if bindErr := c.ShouldBindQuery(&q); bindErr != nil { apiresponse.Error(c, http.StatusBadRequest, "STATS_QUERY_INVALID", "invalid query params"); return }
	start, _ := time.Parse("2006-01-02", q.Start)
	end, _ := time.Parse("2006-01-02", q.End)
	items, svcErr := h.svc.GetMemberActivity(c.Request.Context(), factionID, service.DateRange{Start: start, End: end})
	if svcErr != nil { writeServiceError(c, svcErr, "STATS_DAILY_FAILED", "failed to get daily stats"); return }
	apiresponse.Success(c, http.StatusOK, items)
}

func (h *StatsHandler) Leaderboard(c *gin.Context) {
	factionID, err := uuid.Parse(c.Param("factionId")); if err != nil { apiresponse.Error(c, http.StatusBadRequest, "FACTION_ID_INVALID", "invalid faction id"); return }
	metric := c.DefaultQuery("metric", "messages")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	items, svcErr := h.svc.GetLeaderboard(c.Request.Context(), factionID, metric, limit)
	if svcErr != nil { writeServiceError(c, svcErr, "STATS_LEADERBOARD_FAILED", "failed to get leaderboard"); return }
	apiresponse.Success(c, http.StatusOK, dtoresp.LeaderboardResponse{Items: items})
}
