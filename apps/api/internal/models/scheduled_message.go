package models

import (
	"github.com/google/uuid"
	"time"
)

type ScheduledMessage struct {
	ID              uuid.UUID  `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	FactionID       uuid.UUID  `gorm:"type:uuid;not null;index" json:"faction_id"`
	ChannelID       string     `gorm:"not null" json:"channel_id"`
	Content         string     `gorm:"type:text" json:"content"`
	EmbedTemplateID *uuid.UUID `gorm:"type:uuid" json:"embed_template_id"` // nullable
	CronExpression  string     `gorm:"not null" json:"cron_expression"`
	IsActive        bool       `gorm:"default:true" json:"is_active"`
	NextRunAt       *time.Time `json:"next_run_at"`
	LastRunAt       *time.Time `json:"last_run_at"`
	CreatedAt       time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt       time.Time  `gorm:"autoUpdateTime" json:"updated_at"`

	// Relations
	Faction        *Faction       `gorm:"foreignKey:FactionID;references:ID;constraint:OnDelete:CASCADE" json:"faction,omitempty"`
	EmbedTemplate  *EmbedTemplate `gorm:"foreignKey:EmbedTemplateID;references:ID;constraint:OnDelete:SET NULL" json:"embed_template,omitempty"`
}

func (ScheduledMessage) TableName() string {
	return "scheduled_messages"
}
