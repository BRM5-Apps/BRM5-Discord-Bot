package models

import (
	"github.com/google/uuid"
	"time"
)

type PromotionFlag struct {
	ID             uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	FactionUserID  uuid.UUID `gorm:"type:uuid;not null;index" json:"faction_user_id"`
	RankID         uuid.UUID `gorm:"type:uuid;not null;index" json:"rank_id"` // target rank
	Status         string    `gorm:"type:varchar(50);default:'pending'" json:"status"` // pending, approved, denied
	FlaggedAt      time.Time `gorm:"autoCreateTime" json:"flagged_at"`
	ReviewedByID   *uuid.UUID `gorm:"type:uuid" json:"reviewed_by_id"` // nullable
	ReviewedAt     *time.Time `json:"reviewed_at"`

	// Relations
	FactionUser *FactionUser `gorm:"foreignKey:FactionUserID;references:ID;constraint:OnDelete:CASCADE" json:"faction_user,omitempty"`
	Rank        *Rank        `gorm:"foreignKey:RankID;references:ID;constraint:OnDelete:CASCADE" json:"rank,omitempty"`
	ReviewedBy  *User        `gorm:"foreignKey:ReviewedByID;references:ID;constraint:OnDelete:SET NULL" json:"reviewed_by,omitempty"`
}

func (PromotionFlag) TableName() string {
	return "promotion_flags"
}
