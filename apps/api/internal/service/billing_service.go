package service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/faction-hub/api/internal/config"
	"github.com/faction-hub/api/internal/repository"
	"github.com/google/uuid"
	"github.com/stripe/stripe-go/v76"
	"github.com/stripe/stripe-go/v76/checkout/session"
	"github.com/stripe/stripe-go/v76/webhook"
)

type CheckoutSession struct {
	ID  string `json:"id"`
	URL string `json:"url"`
}

type SubscriptionView struct {
	FactionID        uuid.UUID `json:"faction_id"`
	Tier             string    `json:"tier"`
	StripeCustomerID string    `json:"stripe_customer_id,omitempty"`
	Status           string    `json:"status,omitempty"`
	CurrentPeriodEnd int64     `json:"current_period_end,omitempty"`
}

// BillingService contains billing/subscription business logic.
type BillingService interface {
	CreateCheckoutSession(ctx context.Context, factionID uuid.UUID, tier, successURL, cancelURL string) (*CheckoutSession, error)
	HandleWebhook(ctx context.Context, payload, signature string) error
	GetSubscription(ctx context.Context, factionID uuid.UUID) (*SubscriptionView, error)
}

type billingService struct {
	billingRepo    repository.BillingRepository
	factionRepo    repository.FactionRepository
	webhookSecret  string
	cfg            *config.Config
}

func NewBillingService(
	billingRepo repository.BillingRepository,
	factionRepo repository.FactionRepository,
	cfg *config.Config,
) BillingService {
	stripe.Key = cfg.StripeSecret
	return &billingService{
		billingRepo:   billingRepo,
		factionRepo:   factionRepo,
		webhookSecret: cfg.StripeWebhook,
		cfg:           cfg,
	}
}

func (s *billingService) CreateCheckoutSession(ctx context.Context, factionID uuid.UUID, tier, successURL, cancelURL string) (*CheckoutSession, error) {
	if factionID == uuid.Nil || tier == "" || successURL == "" || cancelURL == "" {
		return nil, BadRequest("BILLING_CHECKOUT_INVALID", "faction_id, tier, success_url, and cancel_url are required")
	}
	
	// Validate tier
	if tier != "pro" && tier != "enterprise" {
		return nil, BadRequest("BILLING_TIER_INVALID", "tier must be pro or enterprise")
	}

	// Get or create customer
	faction, err := s.factionRepo.FindByID(ctx, factionID)
	if err != nil {
		return nil, err
	}
	if faction == nil {
		return nil, NotFound("FACTION_NOT_FOUND", "faction not found")
	}

	// Get Stripe customer from subscription or create new
	var customerID string
	sub, err := s.billingRepo.GetSubscriptionByFactionID(ctx, factionID)
	if err == nil && sub != nil {
		if cid, ok := sub["stripe_customer_id"].(string); ok && cid != "" {
			customerID = cid
		}
	}

	if customerID == "" {
		// Create new customer
		// TODO: Use Stripe customer API (customer.New) to create a real customer
		// For now, use a placeholder customer ID
		customerID = "cus_" + factionID.String()[:20]
	}

	// Get price ID based on tier
	priceID := s.getPriceIDForTier(tier)
	if priceID == "" {
		return nil, BadRequest("BILLING_TIER_NOT_CONFIGURED", fmt.Sprintf("price not configured for tier: %s", tier))
	}

	// Create checkout session
	params := &stripe.CheckoutSessionParams{
		Mode:       stripe.String(string(stripe.CheckoutSessionModeSubscription)),
		Customer:   stripe.String(customerID),
		SuccessURL: stripe.String(successURL),
		CancelURL:  stripe.String(cancelURL),
		LineItems: []*stripe.CheckoutSessionLineItemParams{
			{
				Price:    stripe.String(priceID),
				Quantity: stripe.Int64(1),
			},
		},
		Metadata: map[string]string{
			"faction_id": factionID.String(),
			"tier":       tier,
		},
	}

	sess, err := session.New(params)
	if err != nil {
		return nil, Internal("STRIPE_SESSION_CREATION_FAILED", fmt.Sprintf("failed to create checkout session: %v", err))
	}

	return &CheckoutSession{
		ID:  sess.ID,
		URL: sess.URL,
	}, nil
}

func (s *billingService) HandleWebhook(ctx context.Context, payload, signature string) error {
	if payload == "" || signature == "" {
		return BadRequest("BILLING_WEBHOOK_INVALID", "payload and signature are required")
	}

	// Verify Stripe signature
	evt, err := webhook.ConstructEvent([]byte(payload), signature, s.webhookSecret)
	if err != nil {
		return Forbidden("BILLING_WEBHOOK_SIGNATURE_INVALID", fmt.Sprintf("invalid webhook signature: %v", err))
	}

	// Handle different event types
	switch evt.Type {
	case stripe.EventTypeCheckoutSessionCompleted:
		return s.handleCheckoutCompleted(ctx, evt.Data.Raw)
	case stripe.EventTypeCustomerSubscriptionUpdated:
		return s.handleSubscriptionUpdated(ctx, evt.Data.Raw)
	case stripe.EventTypeCustomerSubscriptionDeleted:
		return s.handleSubscriptionDeleted(ctx, evt.Data.Raw)
	case stripe.EventTypeInvoicePaymentFailed:
		return s.handlePaymentFailed(ctx, evt.Data.Raw)
	default:
		// Ignore unknown event types
		return nil
	}
}

func (s *billingService) handleCheckoutCompleted(ctx context.Context, data json.RawMessage) error {
	var session stripe.CheckoutSession
	if err := json.Unmarshal(data, &session); err != nil {
		return BadRequest("BILLING_WEBHOOK_PAYLOAD_INVALID", "invalid checkout session payload")
	}

	// Extract faction_id from metadata
	factionIDStr, ok := session.Metadata["faction_id"]
	if !ok {
		return BadRequest("BILLING_WEBHOOK_METADATA_INVALID", "missing faction_id in session metadata")
	}
	factionID, err := uuid.Parse(factionIDStr)
	if err != nil {
		return BadRequest("BILLING_WEBHOOK_METADATA_INVALID", "invalid faction_id format")
	}

	// Extract tier from metadata
	tier, ok := session.Metadata["tier"]
	if !ok {
		tier = "pro" // Default to pro if not specified
	}

	// Update or create subscription record
	subData := map[string]interface{}{
		"faction_id":         factionID,
		"stripe_customer_id": session.Customer,
		"stripe_sub_id":      session.Subscription,
		"tier":               tier,
		"status":             "active",
	}

	return s.billingRepo.UpsertSubscription(ctx, &factionID, nil, subData)
}

func (s *billingService) handleSubscriptionUpdated(ctx context.Context, data json.RawMessage) error {
	var sub stripe.Subscription
	if err := json.Unmarshal(data, &sub); err != nil {
		return BadRequest("BILLING_WEBHOOK_PAYLOAD_INVALID", "invalid subscription payload")
	}

	// Extract faction_id from metadata
	factionIDStr, ok := sub.Metadata["faction_id"]
	if !ok {
		return nil // Ignore if not our subscription
	}
	factionID, err := uuid.Parse(factionIDStr)
	if err != nil {
		return nil
	}

	// Determine tier from price
	tier := s.getTierFromPriceID(sub.Items.Data[0].Price.ID)

	// Update subscription
	subData := map[string]interface{}{
		"tier":               tier,
		"status":             string(sub.Status),
		"current_period_end": sub.CurrentPeriodEnd,
	}

	return s.billingRepo.UpsertSubscription(ctx, &factionID, nil, subData)
}

func (s *billingService) handleSubscriptionDeleted(ctx context.Context, data json.RawMessage) error {
	var sub stripe.Subscription
	if err := json.Unmarshal(data, &sub); err != nil {
		return BadRequest("BILLING_WEBHOOK_PAYLOAD_INVALID", "invalid subscription payload")
	}

	// Extract faction_id from metadata
	factionIDStr, ok := sub.Metadata["faction_id"]
	if !ok {
		return nil // Ignore if not our subscription
	}
	factionID, err := uuid.Parse(factionIDStr)
	if err != nil {
		return nil
	}

	// Downgrade to free tier
	subData := map[string]interface{}{
		"tier":   "free",
		"status": "canceled",
	}

	return s.billingRepo.UpsertSubscription(ctx, &factionID, nil, subData)
}

func (s *billingService) handlePaymentFailed(ctx context.Context, data json.RawMessage) error {
	var invoice stripe.Invoice
	if err := json.Unmarshal(data, &invoice); err != nil {
		return BadRequest("BILLING_WEBHOOK_PAYLOAD_INVALID", "invalid invoice payload")
	}

	if invoice.Subscription == nil {
		return nil
	}

	// Mark subscription as past_due
	// In a real implementation, query the subscription to get faction_id
	// For now, we'll search by subscription ID
	return s.billingRepo.UpdateSubscriptionStatus(ctx, invoice.Subscription.ID, "past_due")
}

func (s *billingService) GetSubscription(ctx context.Context, factionID uuid.UUID) (*SubscriptionView, error) {
	sub, err := s.billingRepo.GetSubscriptionByFactionID(ctx, factionID)
	if err != nil {
		return nil, Internal("BILLING_SUBSCRIPTION_GET_FAILED", fmt.Sprintf("get subscription: %v", err))
	}
	
	view := &SubscriptionView{FactionID: factionID, Tier: "free"}
	
	if sub == nil {
		return view, nil // Default to free tier
	}

	if tier, ok := sub["tier"].(string); ok && tier != "" {
		view.Tier = tier
	}
	if cid, ok := sub["stripe_customer_id"].(string); ok {
		view.StripeCustomerID = cid
	}
	if status, ok := sub["status"].(string); ok {
		view.Status = status
	}
	if periodEnd, ok := sub["current_period_end"].(int64); ok {
		view.CurrentPeriodEnd = periodEnd
	}

	return view, nil
}

// getPriceIDForTier returns the Stripe price ID for a given tier
func (s *billingService) getPriceIDForTier(tier string) string {
	switch tier {
	case "pro":
		return s.cfg.StripePriceProID
	case "enterprise":
		return s.cfg.StripePriceEnterpriseID
	default:
		return ""
	}
}

// getTierFromPriceID determines the tier based on Stripe price ID
func (s *billingService) getTierFromPriceID(priceID string) string {
	if priceID == s.cfg.StripePriceProID {
		return "pro"
	}
	if priceID == s.cfg.StripePriceEnterpriseID {
		return "enterprise"
	}
	return "free"
}
