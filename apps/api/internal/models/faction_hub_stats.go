package models

import (
	"github.com/google/uuid"
	"time"
)

type FactionHubStats struct {
	ID             uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	HubID          uuid.UUID `gorm:"type:uuid;uniqueIndex;not null" json:"hub_id"`
	TotalFactions  int       `gorm:"default:0" json:"total_factions"`
	TotalMembers   int       `gorm:"default:0" json:"total_members"`
	UpdatedAt      time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	// Relations
	Hub *FactionHub `gorm:"foreignKey:HubID;references:ID;constraint:OnDelete:CASCADE" json:"hub,omitempty"`
}

func (FactionHubStats) TableName() string {
	return "faction_hub_stats"
}
