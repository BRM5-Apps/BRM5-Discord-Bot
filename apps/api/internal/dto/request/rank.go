package request

import "github.com/google/uuid"

type CreateRankRequest struct {
	Name          string      `json:"name" validate:"required,min=2,max=100"`
	Level         int         `json:"level" validate:"required"`
	PermissionIDs []uuid.UUID `json:"permission_ids"`
}

type UpdateRankRequest struct {
	Name      *string `json:"name" validate:"omitempty,min=2,max=100"`
	Level     *int    `json:"level"`
	Color     *string `json:"color" validate:"omitempty,max=20"`
	IconURL   *string `json:"icon_url" validate:"omitempty,url"`
	IsDefault *bool   `json:"is_default"`
}

type PromoteDemoteRequest struct {
	UserID uuid.UUID `json:"user_id" validate:"required"`
	Reason string    `json:"reason" validate:"omitempty,max=500"`
}
