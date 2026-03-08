package models

import (
	"github.com/google/uuid"
	"time"
)

type GuildDailyStats struct {
	ID                uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	FactionID         uuid.UUID `gorm:"type:uuid;not null;index" json:"faction_id"`
	Date              time.Time `gorm:"type:date;not null" json:"date"`
	Messages          int       `gorm:"default:0" json:"messages"`
	VoiceMinutes      int       `gorm:"default:0" json:"voice_minutes"`
	UniqueActiveUsers int       `gorm:"default:0" json:"unique_active_users"`

	// Unique constraint on (faction_id, date) should be added via migration

	// Relations
	Faction *Faction `gorm:"foreignKey:FactionID;references:ID;constraint:OnDelete:CASCADE" json:"faction,omitempty"`
}

func (GuildDailyStats) TableName() string {
	return "guild_daily_stats"
}
