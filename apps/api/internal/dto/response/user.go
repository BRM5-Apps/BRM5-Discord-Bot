package response

import "github.com/faction-hub/api/internal/models"

type UserResponse struct {
	User *models.User `json:"user"`
}

type UserFactionsResponse struct {
	Factions []models.Faction `json:"factions"`
}
