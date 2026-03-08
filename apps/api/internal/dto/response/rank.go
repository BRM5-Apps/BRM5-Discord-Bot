package response

import "github.com/faction-hub/api/internal/models"

type RanksResponse struct {
	Ranks []models.Rank `json:"ranks"`
}
