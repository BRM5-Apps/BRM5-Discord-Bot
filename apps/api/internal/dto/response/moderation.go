package response

import "github.com/faction-hub/api/internal/models"

type BlacklistResponse struct {
	Entry *models.PL5Blacklist `json:"entry"`
}
