package models

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
	"time"
)

type Event struct {
	ID               uuid.UUID      `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	FactionID        *uuid.UUID     `gorm:"type:uuid;index" json:"faction_id"`          // nullable for hub events
	FactionHubID     *uuid.UUID     `gorm:"type:uuid;index" json:"faction_hub_id"`      // nullable for faction events
	EventTypeID      *uuid.UUID     `gorm:"type:uuid;index" json:"event_type_id"`       // nullable
	Title            string         `gorm:"type:varchar(200);not null" json:"title" validate:"required,max=255"`
	Description      string         `gorm:"type:text" json:"description"`
	ScheduledStart   time.Time      `gorm:"type:timestamptz;not null" json:"scheduled_start" validate:"required"`
	ScheduledEnd     *time.Time     `gorm:"type:timestamptz" json:"scheduled_end"`     // nullable
	HostUserID       *uuid.UUID     `gorm:"type:uuid;index" json:"host_user_id"`       // nullable
	ChannelID        *int64         `json:"channel_id"`                                   // Discord channel snowflake
	VcChannelID      *int64         `json:"vc_channel_id"`                                // Discord VC channel snowflake
	MessageID        *int64         `json:"message_id"`                                   // Discord message snowflake
	ThreadID         *int64         `json:"thread_id"`                                    // Discord thread snowflake
	GoogleCalendarID *string        `gorm:"type:varchar(255)" json:"google_calendar_id"` // nullable
	Status           string         `gorm:"type:varchar(20);not null;default:'scheduled'" json:"status"` // scheduled, active, completed, cancelled
	CancelReason     string         `gorm:"type:text" json:"cancel_reason"`              // reason if cancelled
	CreatedAt        time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt        time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"index" json:"-"`

	// Relations
	Faction      *Faction  `gorm:"foreignKey:FactionID;references:ID;constraint:OnDelete:CASCADE" json:"faction,omitempty"`
	FactionHub   *FactionHub `gorm:"foreignKey:FactionHubID;references:ID;constraint:OnDelete:CASCADE" json:"faction_hub,omitempty"`
	EventType    *EventType `gorm:"foreignKey:EventTypeID;references:ID;constraint:OnDelete:CASCADE" json:"event_type,omitempty"`
	HostUser     *User     `gorm:"foreignKey:HostUserID;references:ID;constraint:OnDelete:CASCADE" json:"host_user,omitempty"`
}

func (Event) TableName() string {
	return "Event"
}
