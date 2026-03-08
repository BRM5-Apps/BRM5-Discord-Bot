package request

type DiscordAuthRequest struct {
	Code string `json:"code" validate:"required"`
}

type RefreshTokenRequest struct {
	Token string `json:"token" validate:"required"`
}
