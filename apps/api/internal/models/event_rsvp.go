package models

import (
	"github.com/google/uuid"
	"time"
)

type EventRSVP struct {
	ID             uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	EventID        uuid.UUID `gorm:"type:uuid;not null;index" json:"event_id"`           // FK to Event
	UserID         uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`           // FK to User
	EventButtonID  uuid.UUID `gorm:"type:uuid;not null;index" json:"event_button_id"`   // FK to EventButton
	RespondedAt    time.Time `gorm:"autoCreateTime" json:"responded_at"`
	UpdatedAt      time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	// Relations
	Event       *Event      `gorm:"foreignKey:EventID;references:ID;constraint:OnDelete:CASCADE" json:"event,omitempty"`
	User        *User       `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE" json:"user,omitempty"`
	EventButton *EventButton `gorm:"foreignKey:EventButtonID;references:ID;constraint:OnDelete:CASCADE" json:"event_button,omitempty"`
}

func (EventRSVP) TableName() string {
	return "EventRSVP"
}
