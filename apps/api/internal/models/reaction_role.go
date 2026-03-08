package models

import (
	"github.com/google/uuid"
	"time"
)

type ReactionRole struct {
	ID        uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	FactionID uuid.UUID `gorm:"type:uuid;not null;index" json:"faction_id"`
	MessageID string    `gorm:"not null" json:"message_id"` // discord message id
	ChannelID string    `gorm:"not null" json:"channel_id"` // discord channel id
	Emoji     string    `gorm:"not null" json:"emoji"`
	RoleID    string    `gorm:"not null" json:"role_id"` // discord role id
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`

	// Relations
	Faction *Faction `gorm:"foreignKey:FactionID;references:ID;constraint:OnDelete:CASCADE" json:"faction,omitempty"`
}

func (ReactionRole) TableName() string {
	return "reaction_roles"
}
