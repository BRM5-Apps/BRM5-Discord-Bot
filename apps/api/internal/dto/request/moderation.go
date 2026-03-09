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

// ReviewPunishmentNotificationRequest is used to action or dismiss a hub
// punishment notification.
type ReviewPunishmentNotificationRequest struct {
	Status     string `json:"status" validate:"required,oneof=actioned dismissed"`
	ReviewNote string `json:"review_note" validate:"max=1000"`
}

// UpdatePunishmentNotificationConfigRequest updates notification preferences.
type UpdatePunishmentNotificationConfigRequest struct {
	NotifyOnBan           *bool  `json:"notify_on_ban"`
	NotifyOnKick          *bool  `json:"notify_on_kick"`
	NotifyOnWarn          *bool  `json:"notify_on_warn"`
	NotifyOnTimeout       *bool  `json:"notify_on_timeout"`
	NotifyOnMute          *bool  `json:"notify_on_mute"`
	NotifyOnEventlock     *bool  `json:"notify_on_eventlock"`
	NotificationChannelID *int64 `json:"notification_channel_id"`
	AutoExpireDays        *int   `json:"auto_expire_days"`
	MinReviewRankLevel    *int   `json:"min_review_rank_level"`
}

// UpdateAutoModerationConfigRequest updates auto-moderation settings.
type UpdateAutoModerationConfigRequest struct {
	IsEnabled        *bool   `json:"is_enabled"`
	Action           string  `json:"action" validate:"omitempty,oneof=ban kick notify"`
	MinBanCount      *int    `json:"min_ban_count"`
	MinWarnCount     *int    `json:"min_warn_count"`
	MinKickCount     *int    `json:"min_kick_count"`
	CheckPl5Blacklist *bool  `json:"check_pl5_blacklist"`
	CheckPl5Warning  *bool   `json:"check_pl5_warning"`
	LookbackDays     *int    `json:"lookback_days"`
	TriggerOnJoin    *bool   `json:"trigger_on_join"`
	TriggerOnCommand *bool   `json:"trigger_on_command"`
	LogChannelID     *int64  `json:"log_channel_id"`
	ReasonTemplate   string  `json:"reason_template" validate:"max=500"`
}

// CreatePunishmentAppealRequest is used by a user to appeal a punishment.
type CreatePunishmentAppealRequest struct {
	AppealText string `json:"appeal_text" validate:"required,max=2000"`
}

// ReviewPunishmentAppealRequest is used by a moderator to approve/deny an appeal.
type ReviewPunishmentAppealRequest struct {
	Status     string `json:"status" validate:"required,oneof=approved denied escalated"`
	ReviewNote string `json:"review_note" validate:"max=1000"`
}
