package models

import (
	"github.com/google/uuid"
	"time"
)

// FactionHubFaction represents a junction between FactionHub and Faction
type FactionHubFaction struct {
	HubID     uuid.UUID `gorm:"type:uuid;primaryKey" json:"hub_id"`
	FactionID uuid.UUID `gorm:"type:uuid;primaryKey" json:"faction_id"`
	JoinedAt  time.Time `gorm:"autoCreateTime" json:"joined_at"`

	// Relations
	Hub     *FactionHub `gorm:"foreignKey:HubID;references:ID;constraint:OnDelete:CASCADE" json:"hub,omitempty"`
	Faction *Faction    `gorm:"foreignKey:FactionID;references:ID;constraint:OnDelete:CASCADE" json:"faction,omitempty"`
}

func (FactionHubFaction) TableName() string {
	return "faction_hub_factions"
}
