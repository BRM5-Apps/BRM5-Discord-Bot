package request

import (
	"github.com/google/uuid"
	"time"
)

// ===== EVENT ENDPOINTS =====

type BotLogEventRequest struct {
	Action    string             `json:"action" validate:"required,oneof=start end cancel"`
	Attendees []BotAttendee      `json:"attendees"`
	Reason    string             `json:"reason"`
	ChannelID *int64             `json:"channel_id"`
	StartedAt *time.Time         `json:"started_at"`
	EndedAt   *time.Time         `json:"ended_at"`
	Threshold int                `json:"threshold"` // percentage for promotion flag
}

type BotAttendee struct {
	DiscordID       string    `json:"discord_id" validate:"required"`
	JoinedAt        time.Time `json:"joined_at"`
	LeftAt          time.Time `json:"left_at"`
	DurationMinutes int       `json:"duration_minutes"`
}

// ===== STATS ENDPOINTS =====

type BotMessageStatsRequest struct {
	FactionID uuid.UUID `json:"faction_id" validate:"required"`
	UserID    uuid.UUID `json:"user_id" validate:"required"`
	ChannelID string    `json:"channel_id"`
}

type BotVoiceStatsRequest struct {
	FactionID uuid.UUID `json:"faction_id" validate:"required"`
	UserID    uuid.UUID `json:"user_id" validate:"required"`
	Minutes   int       `json:"minutes" validate:"required,gt=0"`
}

// ===== MEMBER SYNC ENDPOINTS =====

type BotSyncMembersRequest struct {
	FactionID uuid.UUID          `json:"faction_id" validate:"required"`
	Members   []BotMemberPayload `json:"members" validate:"required"`
}

type BotMemberPayload struct {
	DiscordID string   `json:"discord_id" validate:"required"`
	Username  string   `json:"username" validate:"required"`
	AvatarURL string   `json:"avatar_url"`
	Roles     []string `json:"roles"`
}

type BotMemberJoinRequest struct {
	FactionID uuid.UUID `json:"faction_id" validate:"required"`
	DiscordID string    `json:"discord_id" validate:"required"`
	Username  string    `json:"username" validate:"required"`
	AvatarURL string    `json:"avatar_url"`
}

type BotMemberLeaveRequest struct {
	FactionID uuid.UUID `json:"faction_id" validate:"required"`
	DiscordID string    `json:"discord_id" validate:"required"`
}

// ===== FACTION INDEX ENDPOINT =====

type BotUpsertFactionIndexRequest struct {
	GuildID     string  `json:"guildId" validate:"required"`
	FactionName string  `json:"factionName" validate:"required"`
	OwnerUserID *string `json:"ownerUserId"`
	MemberCount int     `json:"memberCount"`
	JoinedAt    string  `json:"joinedAt"`
}

// ===== BLACKLIST ENDPOINT =====

type BotBlacklistCheckRequest struct {
	DiscordID string `json:"discord_id" validate:"required"`
}
