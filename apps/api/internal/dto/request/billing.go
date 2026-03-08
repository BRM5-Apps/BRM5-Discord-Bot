package request

import "github.com/google/uuid"

type CreateCheckoutSessionRequest struct {
	FactionID  uuid.UUID `json:"faction_id" validate:"required"`
	Tier       string    `json:"tier" validate:"required,oneof=free pro enterprise"`
	SuccessURL string    `json:"success_url" validate:"required,url"`
	CancelURL  string    `json:"cancel_url" validate:"required,url"`
}

type WebhookRequest struct {
	Payload   string `json:"payload" validate:"required"`
	Signature string `json:"signature" validate:"required"`
}
