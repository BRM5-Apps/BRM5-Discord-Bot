package models

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
	"time"
)

type Permission struct {
	ID          uuid.UUID      `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	Key         string         `gorm:"uniqueIndex;not null" json:"key" validate:"required"` // e.g., "events.create"
	Description string         `gorm:"type:text" json:"description"`
	Category    string         `gorm:"not null" json:"category"` // e.g., "events", "moderation"
	CreatedAt   time.Time      `gorm:"autoCreateTime" json:"created_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Permission) TableName() string {
	return "permissions"
}
