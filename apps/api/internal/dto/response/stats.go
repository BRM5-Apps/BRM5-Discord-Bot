package response

import "github.com/faction-hub/api/internal/service"

type FactionOverviewResponse struct {
	Overview *service.FactionOverview `json:"overview"`
}

type LeaderboardResponse struct {
	Items []service.LeaderboardEntry `json:"items"`
}
