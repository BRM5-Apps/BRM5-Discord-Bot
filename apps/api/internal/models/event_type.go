package models

import (
	"github.com/google/uuid"
	"time"
)

type EventType struct {
	ID             uuid.UUID  `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	FactionID      *uuid.UUID `gorm:"type:uuid;index" json:"faction_id"`             // nullable for hub types
	FactionHubID   *uuid.UUID `gorm:"type:uuid;index" json:"faction_hub_id"`         // nullable for faction types
	Name           string     `gorm:"type:varchar(100);not null" json:"name" validate:"required,max=100"`
	Description    *string    `gorm:"type:varchar(500)" json:"description"`
	DefaultPoints  int        `gorm:"not null;default:1" json:"default_points"`      // base points for attending
	CreatedAt      time.Time  `gorm:"autoCreateTime" json:"created_at"`

	// Relations
	Faction    *Faction    `gorm:"foreignKey:FactionID;references:ID;constraint:OnDelete:CASCADE" json:"faction,omitempty"`
	FactionHub *FactionHub `gorm:"foreignKey:FactionHubID;references:ID;constraint:OnDelete:CASCADE" json:"faction_hub,omitempty"`
}

func (EventType) TableName() string {
	return "EventType"
}
