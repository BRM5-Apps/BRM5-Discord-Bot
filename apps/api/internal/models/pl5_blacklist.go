package models

import (
	"github.com/google/uuid"
	"time"
)

// PL5Blacklist is a global cross-faction blacklist
type PL5Blacklist struct {
	ID        uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	DiscordID string    `gorm:"index;not null" json:"discord_id" validate:"required"`
	Reason    string    `gorm:"type:text" json:"reason"`
	AddedByID uuid.UUID `gorm:"type:uuid;not null" json:"added_by_id"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`

	// Relations
	AddedBy *User `gorm:"foreignKey:AddedByID;references:ID" json:"added_by,omitempty"`
}

func (PL5Blacklist) TableName() string {
	return "pl5_blacklists"
}
