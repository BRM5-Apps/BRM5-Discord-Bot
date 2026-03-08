package request

import "github.com/google/uuid"

type IssuePunishmentRequest struct {
	TargetUserID uuid.UUID `json:"target_user_id" validate:"required"`
	Type         string    `json:"type" validate:"required,oneof=warn mute kick ban"`
	Reason       string    `json:"reason" validate:"required,max=500"`
	DurationMins *int64    `json:"duration_mins"`
}

type AddBlacklistRequest struct {
	DiscordID string    `json:"discord_id" validate:"required"`
	Reason    string    `json:"reason" validate:"required,max=500"`
	AdderID   uuid.UUID `json:"adder_id" validate:"required"`
}

type UpdateBlacklistConfigRequest struct {
	Enabled         bool   `json:"enabled"`
	Action          string `json:"action" validate:"required,oneof=notify block auto_ban"`
	NotifyChannelID string `json:"notify_channel_id"`
}
