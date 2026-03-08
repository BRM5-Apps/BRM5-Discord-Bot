package models

import (
	"github.com/google/uuid"
	"time"
)

type PromoLock struct {
	ID             uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	FactionUserID  uuid.UUID `gorm:"type:uuid;not null;index" json:"faction_user_id"`
	LockedByID     uuid.UUID `gorm:"type:uuid;not null" json:"locked_by_id"`
	Reason         string    `gorm:"type:text" json:"reason"`
	ExpiresAt      *time.Time `json:"expires_at"` // nullable
	CreatedAt      time.Time `gorm:"autoCreateTime" json:"created_at"`

	// Relations
	FactionUser *FactionUser `gorm:"foreignKey:FactionUserID;references:ID;constraint:OnDelete:CASCADE" json:"faction_user,omitempty"`
	LockedBy    *User        `gorm:"foreignKey:LockedByID;references:ID" json:"locked_by,omitempty"`
}

func (PromoLock) TableName() string {
	return "promo_locks"
}
