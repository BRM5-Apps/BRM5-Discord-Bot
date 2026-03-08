package models

import (
	"github.com/google/uuid"
)

type EventButton struct {
	ID       uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	EventID  uuid.UUID `gorm:"type:uuid;not null;index" json:"event_id"`
	Label    string    `gorm:"not null" json:"label" validate:"required,max=100"`
	Style    string    `gorm:"type:varchar(50)" json:"style"` // primary, secondary, success, danger
	CustomID string    `json:"custom_id"`
	Action   string    `gorm:"type:varchar(50)" json:"action"` // rsvp, join, leave
	Position int       `gorm:"default:0" json:"position"`

	// Relations
	Event *Event `gorm:"foreignKey:EventID;references:ID;constraint:OnDelete:CASCADE" json:"event,omitempty"`
}

func (EventButton) TableName() string {
	return "event_buttons"
}
