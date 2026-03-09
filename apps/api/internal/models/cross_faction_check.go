package models

import (
	"time"

	"github.com/google/uuid"
)

// CrossFactionCheck is a premium-only audit log of every cross-faction
// punishment lookup. It tracks what was found and what action was taken.
type CrossFactionCheck struct {
	ID                   uuid.UUID  `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	FactionID            *uuid.UUID `gorm:"type:uuid;index" json:"faction_id"`
	FactionHubID         *uuid.UUID `gorm:"type:uuid;index" json:"faction_hub_id"`
	CheckedByID          *uuid.UUID `gorm:"type:uuid" json:"checked_by_id"`
	UserID               uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	Trigger              string     `gorm:"type:varchar(20);not null" json:"trigger"`                // user_join | manual_command | scheduled
	ExternalBanCount     int        `gorm:"not null;default:0" json:"external_ban_count"`
	ExternalKickCount    int        `gorm:"not null;default:0" json:"external_kick_count"`
	ExternalWarnCount    int        `gorm:"not null;default:0" json:"external_warn_count"`
	ExternalTimeoutCount int        `gorm:"not null;default:0" json:"external_timeout_count"`
	PL5BlacklistFound    bool       `gorm:"not null;default:false" json:"pl5_blacklist_found"`
	PL5WarningFound      bool       `gorm:"not null;default:false" json:"pl5_warning_found"`
	ActionTaken          string     `gorm:"type:varchar(20)" json:"action_taken"` // ban | kick | notify | none
	ResultPunishmentID   *uuid.UUID `gorm:"type:uuid" json:"result_punishment_id"`
	CreatedAt            time.Time  `gorm:"autoCreateTime" json:"created_at"`

	// Relations
	Faction          *Faction    `gorm:"foreignKey:FactionID;references:ID;constraint:OnDelete:CASCADE" json:"faction,omitempty"`
	FactionHub       *FactionHub `gorm:"foreignKey:FactionHubID;references:ID;constraint:OnDelete:CASCADE" json:"faction_hub,omitempty"`
	CheckedBy        *User       `gorm:"foreignKey:CheckedByID;references:ID" json:"checked_by,omitempty"`
	User             *User       `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE" json:"user,omitempty"`
	ResultPunishment *Punishment `gorm:"foreignKey:ResultPunishmentID;references:ID" json:"result_punishment,omitempty"`
}

func (CrossFactionCheck) TableName() string {
	return "cross_faction_checks"
}
