package models

import (
	"time"

	"github.com/google/uuid"
)

// AutoModerationConfig is a premium-only per-faction/hub config for
// automatically banning/kicking users who have punishments in other
// factions or faction hubs.
type AutoModerationConfig struct {
	ID               uuid.UUID  `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	FactionID        *uuid.UUID `gorm:"type:uuid;index" json:"faction_id"`
	FactionHubID     *uuid.UUID `gorm:"type:uuid;index" json:"faction_hub_id"`
	IsEnabled        bool       `gorm:"not null;default:false" json:"is_enabled"`
	Action           string     `gorm:"type:varchar(10);not null;default:'notify'" json:"action"` // ban | kick | notify
	MinBanCount      int        `gorm:"not null;default:1" json:"min_ban_count"`
	MinWarnCount     int        `gorm:"not null;default:3" json:"min_warn_count"`
	MinKickCount     int        `gorm:"not null;default:2" json:"min_kick_count"`
	CheckPl5Blacklist bool      `gorm:"not null;default:true" json:"check_pl5_blacklist"`
	CheckPl5Warning  bool       `gorm:"not null;default:true" json:"check_pl5_warning"`
	LookbackDays     int        `gorm:"not null;default:0" json:"lookback_days"` // 0 = all time
	TriggerOnJoin    bool       `gorm:"not null;default:true" json:"trigger_on_join"`
	TriggerOnCommand bool       `gorm:"not null;default:true" json:"trigger_on_command"`
	LogChannelID     *int64     `json:"log_channel_id"`
	ReasonTemplate   string     `gorm:"type:text;default:'Auto-moderated: user has {count} punishment(s) in other factions/hubs.'" json:"reason_template"`
	CreatedAt        time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt        time.Time  `gorm:"autoUpdateTime" json:"updated_at"`

	// Relations
	Faction    *Faction    `gorm:"foreignKey:FactionID;references:ID;constraint:OnDelete:CASCADE" json:"faction,omitempty"`
	FactionHub *FactionHub `gorm:"foreignKey:FactionHubID;references:ID;constraint:OnDelete:CASCADE" json:"faction_hub,omitempty"`
}

func (AutoModerationConfig) TableName() string {
	return "auto_moderation_configs"
}
