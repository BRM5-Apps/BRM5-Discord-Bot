package repository

import (
	"context"

	"github.com/faction-hub/api/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// BillingRepository defines billing data access methods
type BillingRepository interface {
	// GetSubscriptionByFactionID retrieves a subscription by faction
	GetSubscriptionByFactionID(ctx context.Context, factionID uuid.UUID) (map[string]interface{}, error)
	// GetSubscriptionByHubID retrieves a subscription by faction hub
	GetSubscriptionByHubID(ctx context.Context, hubID uuid.UUID) (map[string]interface{}, error)
	// UpsertSubscription creates or updates a subscription
	UpsertSubscription(ctx context.Context, factionID, hubID *uuid.UUID, data map[string]interface{}) error
	// UpdateSubscriptionStatus updates the status of a subscription by Stripe ID
	UpdateSubscriptionStatus(ctx context.Context, stripeSubID, status string) error
}

type billingRepository struct {
	db *gorm.DB
}

// NewBillingRepository creates a new billing repository
func NewBillingRepository(db *gorm.DB) BillingRepository {
	return &billingRepository{db: db}
}

func (r *billingRepository) GetSubscriptionByFactionID(ctx context.Context, factionID uuid.UUID) (map[string]interface{}, error) {
	var sub models.Subscription
	if err := r.db.WithContext(ctx).Where("faction_id = ?", factionID).First(&sub).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}

	return map[string]interface{}{
		"id":                 sub.ID,
		"faction_id":         sub.FactionID,
		"stripe_customer_id": sub.StripeCustomerID,
		"stripe_sub_id":      sub.StripeSubID,
		"stripe_price_id":    sub.StripePriceID,
		"tier":               sub.Tier,
		"status":             sub.Status,
		"current_period_end": sub.CurrentPeriodEnd.Unix(),
		"created_at":         sub.CreatedAt,
		"updated_at":         sub.UpdatedAt,
	}, nil
}

func (r *billingRepository) GetSubscriptionByHubID(ctx context.Context, hubID uuid.UUID) (map[string]interface{}, error) {
	var sub models.Subscription
	if err := r.db.WithContext(ctx).Where("faction_hub_id = ?", hubID).First(&sub).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}

	return map[string]interface{}{
		"id":                 sub.ID,
		"faction_hub_id":     sub.FactionHubID,
		"stripe_customer_id": sub.StripeCustomerID,
		"stripe_sub_id":      sub.StripeSubID,
		"stripe_price_id":    sub.StripePriceID,
		"tier":               sub.Tier,
		"status":             sub.Status,
		"current_period_end": sub.CurrentPeriodEnd.Unix(),
		"created_at":         sub.CreatedAt,
		"updated_at":         sub.UpdatedAt,
	}, nil
}

func (r *billingRepository) UpsertSubscription(ctx context.Context, factionID, hubID *uuid.UUID, data map[string]interface{}) error {
	sub := &models.Subscription{
		FactionID:   factionID,
		FactionHubID: hubID,
	}

	// Populate fields from data map
	if cid, ok := data["stripe_customer_id"].(string); ok {
		sub.StripeCustomerID = cid
	}
	if sid, ok := data["stripe_sub_id"].(string); ok {
		sub.StripeSubID = sid
	}
	if pid, ok := data["stripe_price_id"].(string); ok {
		sub.StripePriceID = pid
	}
	if tier, ok := data["tier"].(string); ok {
		sub.Tier = tier
	}
	if status, ok := data["status"].(string); ok {
		sub.Status = status
	}

	// Upsert: update if exists, create if not
	result := r.db.WithContext(ctx).Where("faction_id = ? AND faction_hub_id = ?", factionID, hubID).Save(sub)
	return result.Error
}

func (r *billingRepository) UpdateSubscriptionStatus(ctx context.Context, stripeSubID, status string) error {
	return r.db.WithContext(ctx).Model(&models.Subscription{}).
		Where("stripe_subscription_id = ?", stripeSubID).
		Update("status", status).
		Error
}
