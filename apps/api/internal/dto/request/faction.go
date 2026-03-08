package request

type CreateFactionRequest struct {
	Name    string `json:"name" validate:"required,min=2,max=255"`
	GuildID string `json:"guild_id" validate:"required"`
}

type UpdateFactionRequest struct {
	Name        *string `json:"name" validate:"omitempty,min=2,max=255"`
	Description *string `json:"description" validate:"omitempty,max=2000"`
	IconURL     *string `json:"icon_url" validate:"omitempty,url"`
}

type CreateFactionHubRequest struct {
	Name string `json:"name" validate:"required,min=2,max=255"`
}

type UpdateFactionHubRequest struct {
	Name        *string `json:"name" validate:"omitempty,min=2,max=255"`
	Description *string `json:"description" validate:"omitempty,max=2000"`
	IconURL     *string `json:"icon_url" validate:"omitempty,url"`
}
