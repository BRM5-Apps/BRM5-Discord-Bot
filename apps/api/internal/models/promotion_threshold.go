package models

import (
	"github.com/google/uuid"
)

type PromotionThreshold struct {
	ID               uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	RankID           uuid.UUID `gorm:"type:uuid;not null;index" json:"rank_id"`
	RequiredPoints   int       `gorm:"not null;default:0" json:"required_points"`
	RequiredEvents   int       `gorm:"not null;default:0" json:"required_events"`
	RequiredDaysActive int     `gorm:"not null;default:0" json:"required_days_active"`
	AutoPromote      bool      `gorm:"default:false" json:"auto_promote"`

	// Relations
	Rank *Rank `gorm:"foreignKey:RankID;references:ID;constraint:OnDelete:CASCADE" json:"rank,omitempty"`
}

func (PromotionThreshold) TableName() string {
	return "promotion_thresholds"
}
