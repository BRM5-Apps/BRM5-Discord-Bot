package models

import (
	"github.com/google/uuid"
	"time"
)

type PointTransaction struct {
	ID             uuid.UUID  `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	FactionUserID  uuid.UUID  `gorm:"type:uuid;not null;index" json:"faction_user_id"`
	Amount         int        `gorm:"not null" json:"amount"` // can be negative
	Reason         string     `gorm:"type:text" json:"reason"`
	Source         string     `gorm:"type:varchar(50)" json:"source"` // event, manual, bonus, deduction
	ReferenceID    *uuid.UUID `gorm:"type:uuid" json:"reference_id"` // nullable, links to event/etc
	CreatedAt      time.Time  `gorm:"autoCreateTime" json:"created_at"`

	// Relations
	FactionUser *FactionUser `gorm:"foreignKey:FactionUserID;references:ID;constraint:OnDelete:CASCADE" json:"faction_user,omitempty"`
}

func (PointTransaction) TableName() string {
	return "point_transactions"
}
