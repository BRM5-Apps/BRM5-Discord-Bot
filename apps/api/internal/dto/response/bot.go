package response

import (
	"github.com/google/uuid"
)

// ===== EVENT LOGGING RESPONSE =====

type BotEventLogResponse struct {
	Logged bool `json:"logged"`
}

// ===== STATS RECORDING RESPONSES =====

type BotStatsRecordedResponse struct {
	Recorded bool `json:"recorded"`
}

// ===== MEMBER SYNC RESPONSE =====

type BotSyncResultResponse struct {
	Processed int `json:"processed"`
	Created   int `json:"created"`
	Updated   int `json:"updated"`
	Deactivated int `json:"deactivated"`
}

type BotMemberJoinResponse struct {
	Joined bool `json:"joined"`
}

type BotMemberLeaveResponse struct {
	Left bool `json:"left"`
}

type BotFactionIndexUpsertResponse struct {
	Upserted bool      `json:"upserted"`
	Created  bool      `json:"created"`
	FactionID uuid.UUID `json:"faction_id"`
}

// ===== FACTION CONFIG RESPONSE =====

type BotFactionConfigResponse struct {
	FactionID        uuid.UUID `json:"faction_id"`
	GuildID          string    `json:"guild_id"`
	Name             string    `json:"name"`
	Description      *string   `json:"description,omitempty"`
	LogChannelID     string    `json:"log_channel_id,omitempty"`
	ModChannelID     string    `json:"mod_channel_id,omitempty"`
	EventChannelID   string    `json:"event_channel_id,omitempty"`
	Timezone         string    `json:"timezone"`
	Locale           string    `json:"locale"`
}

// ===== TEMPLATE RESPONSE =====

type BotEmbedTemplateResponse struct {
	ID           uuid.UUID              `json:"id"`
	FactionID    uuid.UUID              `json:"faction_id"`
	Name         string                 `json:"name"`
	Description  *string                `json:"description,omitempty"`
	TemplateData map[string]interface{} `json:"template_data"`
	CreatedAt    string                 `json:"created_at"`
}

// ===== BLACKLIST RESPONSE =====

type BotBlacklistCheckResponse struct {
	IsBlacklisted bool    `json:"is_blacklisted"`
	Reason        *string `json:"reason,omitempty"`
	AddedAt       *string `json:"added_at,omitempty"`
}
