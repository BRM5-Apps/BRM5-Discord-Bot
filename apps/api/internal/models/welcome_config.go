package models

import (
	"github.com/google/uuid"
	"time"
)

type WelcomeConfig struct {
	ID             uuid.UUID  `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	FactionID      uuid.UUID  `gorm:"type:uuid;uniqueIndex;not null" json:"faction_id"`
	Enabled        bool       `gorm:"default:false" json:"enabled"`
	ChannelID      string     `json:"channel_id"`
	EmbedTemplateID *uuid.UUID `gorm:"type:uuid" json:"embed_template_id"` // nullable
	MessageText    string     `gorm:"type:text" json:"message_text"`
	AssignRankID   *uuid.UUID `gorm:"type:uuid" json:"assign_rank_id"` // nullable
	CreatedAt      time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt      time.Time  `gorm:"autoUpdateTime" json:"updated_at"`

	// Relations
	Faction        *Faction       `gorm:"foreignKey:FactionID;references:ID;constraint:OnDelete:CASCADE" json:"faction,omitempty"`
	EmbedTemplate  *EmbedTemplate `gorm:"foreignKey:EmbedTemplateID;references:ID;constraint:OnDelete:SET NULL" json:"embed_template,omitempty"`
	AssignRank     *Rank          `gorm:"foreignKey:AssignRankID;references:ID;constraint:OnDelete:SET NULL" json:"assign_rank,omitempty"`
}

func (WelcomeConfig) TableName() string {
	return "welcome_configs"
}
