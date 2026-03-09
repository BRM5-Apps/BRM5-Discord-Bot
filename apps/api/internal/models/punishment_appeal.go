package models

import (
	"time"

	"github.com/google/uuid"
)

// PunishmentAppeal records appeals for any punishment (faction, hub, or
// PL5-linked). Supports escalation up to hub or PL5 level.
type PunishmentAppeal struct {
	ID           uuid.UUID  `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	PunishmentID uuid.UUID  `gorm:"type:uuid;not null;index" json:"punishment_id"`
	UserID       uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	AppealText   string     `gorm:"type:text;not null" json:"appeal_text"`
	Status       string     `gorm:"type:varchar(20);not null;default:'pending'" json:"status"` // pending | approved | denied | escalated
	ReviewedByID *uuid.UUID `gorm:"type:uuid" json:"reviewed_by_id"`
	ReviewedAt   *time.Time `json:"reviewed_at"`
	ReviewNote   string     `gorm:"type:text" json:"review_note"`
	EscalatedTo  string     `gorm:"type:varchar(20)" json:"escalated_to"` // faction_hub | pl5
	MessageID    *int64     `json:"message_id"`
	CreatedAt    time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time  `gorm:"autoUpdateTime" json:"updated_at"`

	// Relations
	Punishment *Punishment `gorm:"foreignKey:PunishmentID;references:ID;constraint:OnDelete:CASCADE" json:"punishment,omitempty"`
	User       *User       `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE" json:"user,omitempty"`
	ReviewedBy *User       `gorm:"foreignKey:ReviewedByID;references:ID" json:"reviewed_by,omitempty"`
}

func (PunishmentAppeal) TableName() string {
	return "punishment_appeals"
}
