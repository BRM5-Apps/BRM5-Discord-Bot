package models

import (
	"github.com/google/uuid"
	"time"
)

type EventRequest struct {
	ID            uuid.UUID  `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	FactionID     *uuid.UUID `gorm:"type:uuid;index" json:"faction_id"`               // nullable for hub requests
	FactionHubID  *uuid.UUID `gorm:"type:uuid;index" json:"faction_hub_id"`           // nullable for faction requests
	RequestedBy   uuid.UUID  `gorm:"type:uuid;not null;index" json:"requested_by"`   // FK to User
	EventTypeID   *uuid.UUID `gorm:"type:uuid;index" json:"event_type_id"`           // nullable
	PreferredDate time.Time  `gorm:"type:timestamptz;not null" json:"preferred_date" validate:"required"`
	Description   string     `gorm:"type:text" json:"description"`                   // additional info
	Status        string     `gorm:"type:varchar(20);not null;default:'pending'" json:"status"` // pending, approved, denied
	ReviewedBy    *uuid.UUID `gorm:"type:uuid;index" json:"reviewed_by"`             // nullable, FK to User
	ReviewedAt    *time.Time `json:"reviewed_at"`                                    // when it was reviewed
	ReviewNote    string     `gorm:"type:text" json:"review_note"`                   // note from reviewer
	EventID       *uuid.UUID `gorm:"type:uuid;index" json:"event_id"`                // nullable, FK to Event created on approval
	MessageID     *int64     `json:"message_id"`                                      // Discord message snowflake
	CreatedAt     time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt     time.Time  `gorm:"autoUpdateTime" json:"updated_at"`

	// Relations
	Faction   *Faction  `gorm:"foreignKey:FactionID;references:ID;constraint:OnDelete:CASCADE" json:"faction,omitempty"`
	FactionHub *FactionHub `gorm:"foreignKey:FactionHubID;references:ID;constraint:OnDelete:CASCADE" json:"faction_hub,omitempty"`
	RequestedByUser *User `gorm:"foreignKey:RequestedBy;references:ID;constraint:OnDelete:CASCADE" json:"requested_by_user,omitempty"`
	EventType       *EventType `gorm:"foreignKey:EventTypeID;references:ID;constraint:OnDelete:CASCADE" json:"event_type,omitempty"`
	ReviewedByUser  *User `gorm:"foreignKey:ReviewedBy;references:ID;constraint:OnDelete:SET NULL" json:"reviewed_by_user,omitempty"`
	Event           *Event `gorm:"foreignKey:EventID;references:ID;constraint:OnDelete:SET NULL" json:"event,omitempty"`
}

func (EventRequest) TableName() string {
	return "EventRequest"
}
