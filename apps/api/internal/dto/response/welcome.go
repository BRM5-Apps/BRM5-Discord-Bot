package response

import "github.com/faction-hub/api/internal/models"

type WelcomeConfigResponse struct {
	Config *models.WelcomeConfig `json:"config"`
}
