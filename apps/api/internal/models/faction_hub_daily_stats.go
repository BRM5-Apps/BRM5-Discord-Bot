package models

import (
	"github.com/google/uuid"
	"time"
)

type FactionHubDailyStats struct {
	ID                uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	HubID             uuid.UUID `gorm:"type:uuid;not null;index" json:"hub_id"`
	Date              time.Time `gorm:"type:date;not null" json:"date"`
	TotalMessages     int       `gorm:"default:0" json:"total_messages"`
	TotalVoiceMinutes int       `gorm:"default:0" json:"total_voice_minutes"`
	EventsCount       int       `gorm:"default:0" json:"events_count"`

	// Unique constraint on (hub_id, date) should be added via migration

	// Relations
	Hub *FactionHub `gorm:"foreignKey:HubID;references:ID;constraint:OnDelete:CASCADE" json:"hub,omitempty"`
}

func (FactionHubDailyStats) TableName() string {
	return "faction_hub_daily_stats"
}
