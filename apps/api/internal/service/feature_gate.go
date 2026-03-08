package service

import (
	"context"
	"fmt"

	"github.com/faction-hub/api/internal/models"
	"github.com/faction-hub/api/internal/repository"
	"github.com/google/uuid"
)

// FeatureGate provides tier-based feature access checks
type FeatureGate struct {
	billingRepo repository.BillingRepository
}

// NewFeatureGate creates a new FeatureGate
func NewFeatureGate(billingRepo repository.BillingRepository) *FeatureGate {
	return &FeatureGate{billingRepo: billingRepo}
}

// CheckMemberLimit checks if a faction can add more members
func (fg *FeatureGate) CheckMemberLimit(ctx context.Context, factionID uuid.UUID, currentMemberCount int) error {
	tier, err := fg.GetFactionTier(ctx, factionID)
	if err != nil {
		return err
	}
	limits := models.GetTierLimits(tier)
	if limits.MaxMembers == -1 {
		return nil // Unlimited
	}
	if currentMemberCount >= limits.MaxMembers {
		return BadRequest(
			"MEMBER_LIMIT_EXCEEDED",
			fmt.Sprintf("faction has reached member limit of %d for %s tier", limits.MaxMembers, tier),
		)
	}
	return nil
}

// CheckEventTypeLimit checks if a faction can create more event types
func (fg *FeatureGate) CheckEventTypeLimit(ctx context.Context, factionID uuid.UUID, currentEventTypeCount int) error {
	tier, err := fg.GetFactionTier(ctx, factionID)
	if err != nil {
		return err
	}
	limits := models.GetTierLimits(tier)
	if limits.MaxEventTypes == -1 {
		return nil // Unlimited
	}
	if currentEventTypeCount >= limits.MaxEventTypes {
		return BadRequest(
			"EVENT_TYPE_LIMIT_EXCEEDED",
			fmt.Sprintf("faction has reached event type limit of %d for %s tier", limits.MaxEventTypes, tier),
		)
	}
	return nil
}

// CheckHubAccess checks if a faction can access hubs (requires Pro+ tier)
func (fg *FeatureGate) CheckHubAccess(ctx context.Context, factionID uuid.UUID) error {
	tier, err := fg.GetFactionTier(ctx, factionID)
	if err != nil {
		return err
	}
	limits := models.GetTierLimits(tier)
	if !limits.HubAccess {
		return Forbidden(
			"HUB_ACCESS_DENIED",
			fmt.Sprintf("hub access not available in %s tier. upgrade to pro to use hubs", tier),
		)
	}
	return nil
}

// CheckHubLimit checks if a faction has exceeded hub count
func (fg *FeatureGate) CheckHubLimit(ctx context.Context, factionID uuid.UUID, currentHubCount int) error {
	tier, err := fg.GetFactionTier(ctx, factionID)
	if err != nil {
		return err
	}
	limits := models.GetTierLimits(tier)
	if limits.MaxHubs == -1 {
		return nil // Unlimited
	}
	if currentHubCount >= limits.MaxHubs {
		return BadRequest(
			"HUB_LIMIT_EXCEEDED",
			fmt.Sprintf("faction has reached hub limit of %d for %s tier", limits.MaxHubs, tier),
		)
	}
	return nil
}

// CheckTemplateAccess checks if a faction can use premium templates
func (fg *FeatureGate) CheckTemplateAccess(ctx context.Context, factionID uuid.UUID, templateType string) error {
	tier, err := fg.GetFactionTier(ctx, factionID)
	if err != nil {
		return err
	}
	limits := models.GetTierLimits(tier)
	
	// Only free tier has restrictions; pro+ has all templates
	if !limits.TemplateAccess && templateType == "premium" {
		return Forbidden(
			"TEMPLATE_ACCESS_DENIED",
			fmt.Sprintf("premium templates not available in %s tier. upgrade to pro for all templates", tier),
		)
	}
	return nil
}

// GetFactionTier retrieves the subscription tier for a faction
func (fg *FeatureGate) GetFactionTier(ctx context.Context, factionID uuid.UUID) (string, error) {
	sub, err := fg.billingRepo.GetSubscriptionByFactionID(ctx, factionID)
	if err != nil {
		return "free", err
	}
	if sub == nil {
		return "free", nil // Default to free if no subscription
	}
	
	// Extract tier from subscription record
	if tier, ok := sub["tier"].(string); ok && tier != "" {
		return tier, nil
	}
	return "free", nil
}

// GetHubTier retrieves the subscription tier for a hub
func (fg *FeatureGate) GetHubTier(ctx context.Context, hubID uuid.UUID) (string, error) {
	sub, err := fg.billingRepo.GetSubscriptionByHubID(ctx, hubID)
	if err != nil {
		return "free", err
	}
	if sub == nil {
		return "free", nil // Default to free if no subscription
	}
	
	// Extract tier from subscription record
	if tier, ok := sub["tier"].(string); ok && tier != "" {
		return tier, nil
	}
	return "free", nil
}
