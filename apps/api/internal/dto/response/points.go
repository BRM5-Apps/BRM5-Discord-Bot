package response

import "github.com/faction-hub/api/internal/models"

type UserPointsResponse struct {
	Points *models.UserPoints `json:"points"`
}
