package request

import (
	"time"

	"github.com/google/uuid"
)

type EventButtonInput struct {
	Label    string `json:"label" validate:"required,max=100"`
	Style    string `json:"style" validate:"required,oneof=primary secondary success danger"`
	CustomID string `json:"custom_id" validate:"required,max=100"`
	Action   string `json:"action" validate:"required,oneof=rsvp join leave"`
	Position int    `json:"position"`
}

type CreateEventRequest struct {
	EventTypeID      uuid.UUID          `json:"event_type_id" validate:"required"`
	Title            string             `json:"title" validate:"required,min=2,max=255"`
	Description      string             `json:"description" validate:"omitempty,max=2000"`
	ScheduledAt      *time.Time         `json:"scheduled_at"`
	DiscordChannelID string             `json:"discord_channel_id"`
	EmbedTemplateID  *uuid.UUID         `json:"embed_template_id"`
	Buttons          []EventButtonInput `json:"buttons"`
}

type UpdateEventRequest struct {
	Title            *string    `json:"title" validate:"omitempty,min=2,max=255"`
	Description      *string    `json:"description" validate:"omitempty,max=2000"`
	ScheduledAt      *time.Time `json:"scheduled_at"`
	DiscordChannelID *string    `json:"discord_channel_id"`
	EmbedTemplateID  *uuid.UUID `json:"embed_template_id"`
}

type EndEventRequest struct {
	Attendees []uuid.UUID `json:"attendees" validate:"required"`
}

type CancelEventRequest struct {
	Reason string `json:"reason" validate:"required,max=500"`
}

type RSVPRequest struct {
	Status string `json:"status" validate:"required,oneof=going maybe declined"`
}

type CreateEventRequestRequest struct {
	EventTypeID   uuid.UUID  `json:"event_type_id" validate:"required"`
	Title         string     `json:"title" validate:"required,min=2,max=255"`
	Description   string     `json:"description" validate:"omitempty,max=2000"`
	PreferredTime *time.Time `json:"preferred_time"`
}

type DenyEventRequestRequest struct {
	Note string `json:"note" validate:"required,max=500"`
}
