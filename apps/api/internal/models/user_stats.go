package models

import (
	"github.com/google/uuid"
	"time"
)

type UserStats struct {
	ID             uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	FactionUserID  uuid.UUID `gorm:"type:uuid;uniqueIndex;not null" json:"faction_user_id"`
	MessagesSent   int       `gorm:"default:0" json:"messages_sent"`
	VoiceMinutes   int       `gorm:"default:0" json:"voice_minutes"`
	EventsAttended int       `gorm:"default:0" json:"events_attended"`
	EventsHosted   int       `gorm:"default:0" json:"events_hosted"`
	LastActiveAt   *time.Time `json:"last_active_at"`

	// Relations
	FactionUser *FactionUser `gorm:"foreignKey:FactionUserID;references:ID;constraint:OnDelete:CASCADE" json:"faction_user,omitempty"`
}

func (UserStats) TableName() string {
	return "user_stats"
}
