package models

import (
	"github.com/google/uuid"
	"time"
)

type PL5BlacklistConfig struct {
	ID            uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	FactionID     uuid.UUID `gorm:"type:uuid;uniqueIndex;not null" json:"faction_id"`
	Enabled       bool      `gorm:"default:false" json:"enabled"`
	Action        string    `gorm:"type:varchar(50);default:'notify'" json:"action"` // notify, block, auto_ban
	NotifyChannelID string   `json:"notify_channel_id"`
	CreatedAt     time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt     time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	// Relations
	Faction *Faction `gorm:"foreignKey:FactionID;references:ID;constraint:OnDelete:CASCADE" json:"faction,omitempty"`
}

func (PL5BlacklistConfig) TableName() string {
	return "pl5_blacklist_configs"
}
