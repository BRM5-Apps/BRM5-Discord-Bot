package response

import "github.com/faction-hub/api/internal/service"

type SubscriptionResponse struct {
	Subscription *service.SubscriptionView `json:"subscription"`
}

type CheckoutSessionResponse struct {
	Session *service.CheckoutSession `json:"session"`
}
