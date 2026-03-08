package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type FactionHubConfig struct {
	ID        uuid.UUID          `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	HubID     uuid.UUID          `gorm:"type:uuid;uniqueIndex;not null" json:"hub_id"`
	Settings  datatypes.JSONType[map[string]interface{}] `gorm:"type:jsonb" json:"settings"`
	CreatedAt time.Time          `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time          `gorm:"autoUpdateTime" json:"updated_at"`

	// Relations
	Hub *FactionHub `gorm:"foreignKey:HubID;references:ID;constraint:OnDelete:CASCADE" json:"hub,omitempty"`
}

func (FactionHubConfig) TableName() string {
	return "faction_hub_configs"
}
