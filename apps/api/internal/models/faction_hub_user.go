package models

import (
	"github.com/google/uuid"
	"time"
)

type FactionHubUser struct {
	ID       uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	HubID    uuid.UUID `gorm:"type:uuid;not null;index" json:"hub_id"`
	UserID   uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	RankID   *uuid.UUID `gorm:"type:uuid" json:"rank_id"` // nullable
	JoinedAt time.Time `gorm:"autoCreateTime" json:"joined_at"`
	IsActive bool      `gorm:"default:true" json:"is_active"`

	// Relations
	Hub  *FactionHub `gorm:"foreignKey:HubID;references:ID;constraint:OnDelete:CASCADE" json:"hub,omitempty"`
	User *User       `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE" json:"user,omitempty"`
	Rank *Rank       `gorm:"foreignKey:RankID;references:ID;constraint:OnDelete:SET NULL" json:"rank,omitempty"`
}

func (FactionHubUser) TableName() string {
	return "faction_hub_users"
}
