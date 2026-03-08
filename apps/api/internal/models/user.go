package models

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
	"time"
)

type User struct {
	ID               uuid.UUID      `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	DiscordID        string         `gorm:"uniqueIndex;not null" json:"discord_id" validate:"required"`
	Username         string         `gorm:"not null" json:"username" validate:"required,max=255"`
	AvatarURL        string         `json:"avatar_url"`
	GlobalRole       string         `gorm:"type:varchar(50);default:'user'" json:"global_role"` // user, admin
	StripeCustomerID string         `json:"stripe_customer_id"`
	CreatedAt        time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt        time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"index" json:"-"`
}

func (User) TableName() string {
	return "users"
}
