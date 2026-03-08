package models

import (
	"github.com/google/uuid"
	"time"
)

type FactionStats struct {
	ID                uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	FactionID         uuid.UUID `gorm:"type:uuid;uniqueIndex;not null" json:"faction_id"`
	TotalMembers      int       `gorm:"default:0" json:"total_members"`
	ActiveMembers     int       `gorm:"default:0" json:"active_members"`
	TotalEvents       int       `gorm:"default:0" json:"total_events"`
	TotalMessages     int       `gorm:"default:0" json:"total_messages"`
	TotalVoiceMinutes int       `gorm:"default:0" json:"total_voice_minutes"`
	UpdatedAt         time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	// Relations
	Faction *Faction `gorm:"foreignKey:FactionID;references:ID;constraint:OnDelete:CASCADE" json:"faction,omitempty"`
}

func (FactionStats) TableName() string {
	return "faction_stats"
}
