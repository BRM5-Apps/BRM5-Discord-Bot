package models

import (
	"time"

	"github.com/google/uuid"
)

// PunishmentNotificationConfig holds per-faction/hub settings for how they
// receive hub punishment notifications.
type PunishmentNotificationConfig struct {
	ID                    uuid.UUID  `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	FactionID             *uuid.UUID `gorm:"type:uuid;index" json:"faction_id"`
	FactionHubID          *uuid.UUID `gorm:"type:uuid;index" json:"faction_hub_id"`
	NotifyOnBan           bool       `gorm:"not null;default:true" json:"notify_on_ban"`
	NotifyOnKick          bool       `gorm:"not null;default:true" json:"notify_on_kick"`
	NotifyOnWarn          bool       `gorm:"not null;default:true" json:"notify_on_warn"`
	NotifyOnTimeout       bool       `gorm:"not null;default:false" json:"notify_on_timeout"`
	NotifyOnMute          bool       `gorm:"not null;default:false" json:"notify_on_mute"`
	NotifyOnEventlock     bool       `gorm:"not null;default:false" json:"notify_on_eventlock"`
	NotificationChannelID *int64     `json:"notification_channel_id"`
	AutoExpireDays        int        `gorm:"not null;default:7" json:"auto_expire_days"`   // 0 = never
	MinReviewRankLevel    int        `gorm:"not null;default:0" json:"min_review_rank_level"`
	CreatedAt             time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt             time.Time  `gorm:"autoUpdateTime" json:"updated_at"`

	// Relations
	Faction    *Faction    `gorm:"foreignKey:FactionID;references:ID;constraint:OnDelete:CASCADE" json:"faction,omitempty"`
	FactionHub *FactionHub `gorm:"foreignKey:FactionHubID;references:ID;constraint:OnDelete:CASCADE" json:"faction_hub,omitempty"`
}

func (PunishmentNotificationConfig) TableName() string {
	return "punishment_notification_configs"
}
