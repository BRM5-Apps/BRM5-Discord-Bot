package request

import "github.com/google/uuid"

type AwardPointsRequest struct {
	FactionUserID uuid.UUID  `json:"faction_user_id" validate:"required"`
	Amount        int        `json:"amount" validate:"required,gt=0"`
	Reason        string     `json:"reason" validate:"required,max=500"`
	Source        string     `json:"source" validate:"required,oneof=event manual bonus deduction"`
	ReferenceID   *uuid.UUID `json:"reference_id"`
}

type DeductPointsRequest struct {
	FactionUserID uuid.UUID `json:"faction_user_id" validate:"required"`
	Amount        int       `json:"amount" validate:"required,gt=0"`
	Reason        string    `json:"reason" validate:"required,max=500"`
}

type ProcessPromotionFlagRequest struct {
	FlagID    uuid.UUID `json:"flag_id" validate:"required"`
	ReviewerID uuid.UUID `json:"reviewer_id" validate:"required"`
	Approved  bool      `json:"approved"`
}
