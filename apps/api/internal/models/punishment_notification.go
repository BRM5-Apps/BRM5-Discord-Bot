package models

import (
	"time"

	"github.com/google/uuid"
)

// PunishmentNotification is created when a hub punishes a user — each faction
// under that hub gets a notification row so they can review and optionally
// take their own action.
type PunishmentNotification struct {
	ID                 uuid.UUID  `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	PunishmentID       uuid.UUID  `gorm:"type:uuid;not null;index" json:"punishment_id"`
	FactionID          *uuid.UUID `gorm:"type:uuid;index" json:"faction_id"`
	FactionHubID       *uuid.UUID `gorm:"type:uuid;index" json:"faction_hub_id"`
	UserID             uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	Status             string     `gorm:"type:varchar(20);not null;default:'pending'" json:"status"` // pending | actioned | dismissed | expired
	ActionPunishmentID *uuid.UUID `gorm:"type:uuid" json:"action_punishment_id"`                     // FK to Punishment if faction took own action
	ReviewedByID       *uuid.UUID `gorm:"type:uuid" json:"reviewed_by_id"`
	ReviewedAt         *time.Time `json:"reviewed_at"`
	ReviewNote         string     `gorm:"type:text" json:"review_note"`
	ChannelID          *int64     `json:"channel_id"`
	MessageID          *int64     `json:"message_id"`
	ExpiresAt          *time.Time `json:"expires_at"`
	CreatedAt          time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt          time.Time  `gorm:"autoUpdateTime" json:"updated_at"`

	// Relations
	Punishment       *Punishment `gorm:"foreignKey:PunishmentID;references:ID;constraint:OnDelete:CASCADE" json:"punishment,omitempty"`
	Faction          *Faction    `gorm:"foreignKey:FactionID;references:ID;constraint:OnDelete:CASCADE" json:"faction,omitempty"`
	FactionHub       *FactionHub `gorm:"foreignKey:FactionHubID;references:ID;constraint:OnDelete:CASCADE" json:"faction_hub,omitempty"`
	User             *User       `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE" json:"user,omitempty"`
	ActionPunishment *Punishment `gorm:"foreignKey:ActionPunishmentID;references:ID" json:"action_punishment,omitempty"`
	ReviewedBy       *User       `gorm:"foreignKey:ReviewedByID;references:ID" json:"reviewed_by,omitempty"`
}

func (PunishmentNotification) TableName() string {
	return "punishment_notifications"
}
