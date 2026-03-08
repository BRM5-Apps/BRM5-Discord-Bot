package response

import "github.com/faction-hub/api/internal/service"

type FactionResponse struct {
	Faction interface{} `json:"faction"`
}

type UserFactionsViewResponse struct {
	Items []service.UserFactionView `json:"items"`
}
