package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type ContainerTemplate struct {
	ID           uuid.UUID          `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	FactionID    uuid.UUID          `gorm:"type:uuid;not null;index" json:"faction_id"`
	Name         string             `gorm:"not null" json:"name" validate:"required,max=255"`
	TemplateData datatypes.JSONType[[]map[string]interface{}] `gorm:"type:jsonb" json:"template_data"` // components array for Discord containers
	CreatedAt    time.Time          `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time          `gorm:"autoUpdateTime" json:"updated_at"`

	// Relations
	Faction *Faction `gorm:"foreignKey:FactionID;references:ID;constraint:OnDelete:CASCADE" json:"faction,omitempty"`
}

func (ContainerTemplate) TableName() string {
	return "container_templates"
}
