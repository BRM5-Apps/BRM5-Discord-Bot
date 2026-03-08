package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type TextTemplate struct {
	ID        uuid.UUID          `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	FactionID uuid.UUID          `gorm:"type:uuid;not null;index" json:"faction_id"`
	Name      string             `gorm:"not null" json:"name" validate:"required,max=255"`
	Content   string             `gorm:"type:text;not null" json:"content"`
	Variables datatypes.JSONType[[]string] `gorm:"type:jsonb" json:"variables"` // array of variable names
	CreatedAt time.Time          `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time          `gorm:"autoUpdateTime" json:"updated_at"`

	// Relations
	Faction *Faction `gorm:"foreignKey:FactionID;references:ID;constraint:OnDelete:CASCADE" json:"faction,omitempty"`
}

func (TextTemplate) TableName() string {
	return "text_templates"
}
