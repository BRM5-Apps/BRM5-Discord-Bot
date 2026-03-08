package models

import (
	"github.com/google/uuid"
	"time"
)

type FactionUser struct {
	ID        uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	FactionID uuid.UUID `gorm:"type:uuid;not null;index" json:"faction_id"`
	UserID    uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	RankID    *uuid.UUID `gorm:"type:uuid" json:"rank_id"` // nullable
	JoinedAt  time.Time `gorm:"autoCreateTime" json:"joined_at"`
	IsActive  bool      `gorm:"default:true" json:"is_active"`

	// Unique index on (faction_id, user_id)
	// Add this constraint via migration or struct tag

	// Relations
	Faction *Faction `gorm:"foreignKey:FactionID;references:ID;constraint:OnDelete:CASCADE" json:"faction,omitempty"`
	User    *User    `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE" json:"user,omitempty"`
	Rank    *Rank    `gorm:"foreignKey:RankID;references:ID;constraint:OnDelete:SET NULL" json:"rank,omitempty"`
}

func (FactionUser) TableName() string {
	return "faction_users"
}
