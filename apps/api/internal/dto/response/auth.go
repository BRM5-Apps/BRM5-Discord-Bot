package response

import "github.com/faction-hub/api/internal/models"

type AuthTokenResponse struct {
	Token string `json:"token"`
}

type CurrentUserResponse struct {
	User *models.User `json:"user"`
}
