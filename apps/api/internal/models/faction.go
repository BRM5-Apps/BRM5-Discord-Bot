package models

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
	"time"
)

type Faction struct {
	ID                 uuid.UUID      `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	Name               string         `gorm:"not null" json:"name" validate:"required,max=255"`
	DiscordGuildID     string         `gorm:"uniqueIndex;not null" json:"discord_guild_id" validate:"required"`
	OwnerID            uuid.UUID      `gorm:"type:uuid;not null;index" json:"owner_id"`
	Description        string         `gorm:"type:text" json:"description"`
	IconURL            string         `json:"icon_url"`
	SubscriptionTier   string         `gorm:"type:varchar(50);default:'free'" json:"subscription_tier"` // free, pro, enterprise
	CreatedAt          time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt          time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt          gorm.DeletedAt `gorm:"index" json:"-"`

	// Relations
	Owner *User `gorm:"foreignKey:OwnerID;references:ID" json:"owner,omitempty"`
}

func (Faction) TableName() string {
	return "factions"
}
