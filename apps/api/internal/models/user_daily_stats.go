package models

import (
	"github.com/google/uuid"
	"time"
)

type UserDailyStats struct {
	ID             uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	FactionUserID  uuid.UUID `gorm:"type:uuid;not null;index" json:"faction_user_id"`
	Date           time.Time `gorm:"type:date;not null" json:"date"`
	Messages       int       `gorm:"default:0" json:"messages"`
	VoiceMinutes   int       `gorm:"default:0" json:"voice_minutes"`
	EventsAttended int       `gorm:"default:0" json:"events_attended"`

	// Unique constraint on (faction_user_id, date) should be added via migration

	// Relations
	FactionUser *FactionUser `gorm:"foreignKey:FactionUserID;references:ID;constraint:OnDelete:CASCADE" json:"faction_user,omitempty"`
}

func (UserDailyStats) TableName() string {
	return "user_daily_stats"
}
