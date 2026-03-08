package models

import (
	"time"

	"github.com/google/uuid"
)

// Rank represents a role/rank within a faction or hub
type Rank struct {
	ID        uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	FactionID *uuid.UUID `gorm:"type:uuid;index" json:"faction_id"` // nullable, can be faction-specific or hub-specific
	HubID     *uuid.UUID `gorm:"type:uuid;index" json:"hub_id"`     // nullable
	Name      string    `gorm:"not null" json:"name" validate:"required,max=100"`
	Level     int       `gorm:"not null;default:0" json:"level"` // higher = more authority
	Color     string    `json:"color"`                             // hex color code
	IconURL   string    `json:"icon_url"`
	IsDefault bool      `gorm:"default:false" json:"is_default"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	// Relations
	Faction     *Faction     `gorm:"foreignKey:FactionID;references:ID" json:"faction,omitempty"`
	Hub         *FactionHub  `gorm:"foreignKey:HubID;references:ID" json:"hub,omitempty"`
	Permissions []Permission `gorm:"many2many:rank_permissions;" json:"permissions,omitempty"`
}

func (Rank) TableName() string {
	return "ranks"
}
