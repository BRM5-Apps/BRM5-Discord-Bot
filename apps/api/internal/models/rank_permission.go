package models

import (
	"github.com/google/uuid"
)

// RankPermission represents a junction between Rank and Permission
type RankPermission struct {
	RankID       uuid.UUID `gorm:"type:uuid;primaryKey" json:"rank_id"`
	PermissionID uuid.UUID `gorm:"type:uuid;primaryKey" json:"permission_id"`

	// Relations
	Rank       *Rank       `gorm:"foreignKey:RankID;references:ID;constraint:OnDelete:CASCADE" json:"rank,omitempty"`
	Permission *Permission `gorm:"foreignKey:PermissionID;references:ID;constraint:OnDelete:CASCADE" json:"permission,omitempty"`
}

func (RankPermission) TableName() string {
	return "rank_permissions"
}
