package models

import (
	"github.com/google/uuid"
	"time"
)

// Subscription represents a Stripe subscription for a faction or hub
type Subscription struct {
	ID                uuid.UUID  `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	FactionID         *uuid.UUID `gorm:"type:uuid;index" json:"faction_id"`
	FactionHubID      *uuid.UUID `gorm:"type:uuid;index" json:"faction_hub_id"`
	StripeCustomerID  string     `gorm:"uniqueIndex;not null" json:"stripe_customer_id"`
	StripeSubID       string     `gorm:"uniqueIndex;not null" json:"stripe_subscription_id"`
	StripePriceID     string     `gorm:"not null" json:"stripe_price_id"`
	Tier              string     `gorm:"type:varchar(50);not null;default:'free'" json:"tier"` // free, pro, enterprise
	Status            string     `gorm:"type:varchar(50);not null;default:'active'" json:"status"`
	CurrentPeriodEnd  time.Time  `gorm:"not null" json:"current_period_end"`
	CurrentPeriodStart time.Time  `gorm:"not null" json:"current_period_start"`
	CreatedAt         time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt         time.Time  `gorm:"autoUpdateTime" json:"updated_at"`

	// Relations
	Faction    *Faction   `gorm:"foreignKey:FactionID;references:ID" json:"faction,omitempty"`
	FactionHub *FactionHub `gorm:"foreignKey:FactionHubID;references:ID" json:"faction_hub,omitempty"`
}

func (Subscription) TableName() string {
	return "subscriptions"
}

// GetTierLimits returns the limits for a given subscription tier
func GetTierLimits(tier string) TierLimits {
	switch tier {
	case "pro":
		return TierLimits{
			MaxMembers:      500,
			MaxEventTypes:   -1, // unlimited
			MaxHubs:         1,
			TemplateAccess:  true,
			HubAccess:       true,
			PrioritySupport: false,
		}
	case "enterprise":
		return TierLimits{
			MaxMembers:      -1, // unlimited
			MaxEventTypes:   -1, // unlimited
			MaxHubs:         -1, // unlimited
			TemplateAccess:  true,
			HubAccess:       true,
			PrioritySupport: true,
		}
	default: // free
		return TierLimits{
			MaxMembers:      50,
			MaxEventTypes:   3,
			MaxHubs:         0,
			TemplateAccess:  false,
			HubAccess:       false,
			PrioritySupport: false,
		}
	}
}

type TierLimits struct {
	MaxMembers      int  // -1 means unlimited
	MaxEventTypes   int  // -1 means unlimited
	MaxHubs         int  // -1 means unlimited
	TemplateAccess  bool
	HubAccess       bool
	PrioritySupport bool
}
