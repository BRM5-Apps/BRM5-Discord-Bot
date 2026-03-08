package models

import (
	"github.com/google/uuid"
	"time"
)

type UserPoints struct {
	ID             uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	FactionUserID  uuid.UUID `gorm:"type:uuid;uniqueIndex;not null" json:"faction_user_id"`
	TotalPoints    int       `gorm:"default:0" json:"total_points"`
	WeeklyPoints   int       `gorm:"default:0" json:"weekly_points"`
	MonthlyPoints  int       `gorm:"default:0" json:"monthly_points"`
	LastResetAt    *time.Time `json:"last_reset_at"`
	UpdatedAt      time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	// Relations
	FactionUser *FactionUser `gorm:"foreignKey:FactionUserID;references:ID;constraint:OnDelete:CASCADE" json:"faction_user,omitempty"`
}

func (UserPoints) TableName() string {
	return "user_points"
}
