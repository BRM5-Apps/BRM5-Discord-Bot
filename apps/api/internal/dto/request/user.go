package request

type UpdateUserRequest struct {
	Username  *string `json:"username" validate:"omitempty,min=1,max=255"`
	AvatarURL *string `json:"avatar_url" validate:"omitempty,url"`
}
