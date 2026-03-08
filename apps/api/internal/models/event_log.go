package models

import (
	"github.com/google/uuid"
	"time"
)

type EventLog struct {
	ID             uuid.UUID  `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	EventID        *uuid.UUID `gorm:"type:uuid;index" json:"event_id"`                 // nullable for ad-hoc logs
	FactionID      *uuid.UUID `gorm:"type:uuid;index" json:"faction_id"`               // nullable
	FactionHubID   *uuid.UUID `gorm:"type:uuid;index" json:"faction_hub_id"`           // nullable
	LoggedByID     uuid.UUID  `gorm:"type:uuid;not null;index" json:"logged_by_id"`    // FK to User who ran log/end
	VcChannelID    *int64     `json:"vc_channel_id"`                                    // Discord VC channel snowflake
	EventStartedAt time.Time  `gorm:"type:timestamptz;not null" json:"event_started_at"` // when event actually started
	EventEndedAt   time.Time  `gorm:"type:timestamptz;not null" json:"event_ended_at"`   // when log command was run
	ThresholdPercent int      `gorm:"not null;default:50" json:"threshold_percent"`   // attendance threshold used
	CreatedAt      time.Time  `gorm:"autoCreateTime" json:"created_at"`

	// Relations
	Event   *Event `gorm:"foreignKey:EventID;references:ID;constraint:OnDelete:CASCADE" json:"event,omitempty"`
	Faction *Faction `gorm:"foreignKey:FactionID;references:ID;constraint:OnDelete:CASCADE" json:"faction,omitempty"`
	FactionHub *FactionHub `gorm:"foreignKey:FactionHubID;references:ID;constraint:OnDelete:CASCADE" json:"faction_hub,omitempty"`
	LoggedBy *User `gorm:"foreignKey:LoggedByID;references:ID;constraint:OnDelete:CASCADE" json:"logged_by,omitempty"`
}

func (EventLog) TableName() string {
	return "EventLog"
}
