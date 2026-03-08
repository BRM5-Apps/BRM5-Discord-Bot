package models

import (
	"github.com/google/uuid"
	"time"
)

type Punishment struct {
	ID        uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	FactionID uuid.UUID `gorm:"type:uuid;not null;index" json:"faction_id"`
	UserID    uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	Type      string    `gorm:"type:varchar(50)" json:"type"` // warn, mute, kick, ban
	Reason    string    `gorm:"type:text" json:"reason"`
	IssuedByID uuid.UUID `gorm:"type:uuid;not null" json:"issued_by_id"`
	ExpiresAt *time.Time `json:"expires_at"` // nullable
	IsActive  bool       `gorm:"default:true" json:"is_active"`
	CreatedAt time.Time  `gorm:"autoCreateTime" json:"created_at"`

	// Relations
	Faction   *Faction `gorm:"foreignKey:FactionID;references:ID;constraint:OnDelete:CASCADE" json:"faction,omitempty"`
	User      *User    `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE" json:"user,omitempty"`
	IssuedBy  *User    `gorm:"foreignKey:IssuedByID;references:ID" json:"issued_by,omitempty"`
}

func (Punishment) TableName() string {
	return "punishments"
}
