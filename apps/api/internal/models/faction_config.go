package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type FactionConfig struct {
	ID            uuid.UUID          `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	FactionID     uuid.UUID          `gorm:"type:uuid;uniqueIndex;not null" json:"faction_id"`
	LogChannelID  string             `json:"log_channel_id"`
	ModChannelID  string             `json:"mod_channel_id"`
	EventChannelID string            `json:"event_channel_id"`
	Timezone      string             `gorm:"default:'UTC'" json:"timezone"`
	Locale        string             `gorm:"default:'en-US'" json:"locale"`
	Settings      datatypes.JSONType[map[string]interface{}] `gorm:"type:jsonb" json:"settings"`
	CreatedAt     time.Time          `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt     time.Time          `gorm:"autoUpdateTime" json:"updated_at"`

	// Relations
	Faction *Faction `gorm:"foreignKey:FactionID;references:ID;constraint:OnDelete:CASCADE" json:"faction,omitempty"`
}

func (FactionConfig) TableName() string {
	return "faction_configs"
}
