package models

import (
	"github.com/google/uuid"
	"time"
)

type RankHistory struct {
	ID             uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	FactionUserID  uuid.UUID `gorm:"type:uuid;not null;index" json:"faction_user_id"`
	OldRankID      *uuid.UUID `gorm:"type:uuid" json:"old_rank_id"` // nullable
	NewRankID      *uuid.UUID `gorm:"type:uuid" json:"new_rank_id"` // nullable
	ChangedByID    uuid.UUID `gorm:"type:uuid;not null" json:"changed_by_id"`
	Reason         string    `gorm:"type:text" json:"reason"`
	CreatedAt      time.Time `gorm:"autoCreateTime" json:"created_at"`

	// Relations
	FactionUser *FactionUser `gorm:"foreignKey:FactionUserID;references:ID;constraint:OnDelete:CASCADE" json:"faction_user,omitempty"`
	OldRank     *Rank        `gorm:"foreignKey:OldRankID;references:ID;constraint:OnDelete:SET NULL" json:"old_rank,omitempty"`
	NewRank     *Rank        `gorm:"foreignKey:NewRankID;references:ID;constraint:OnDelete:SET NULL" json:"new_rank,omitempty"`
	ChangedBy   *User        `gorm:"foreignKey:ChangedByID;references:ID" json:"changed_by,omitempty"`
}

func (RankHistory) TableName() string {
	return "rank_histories"
}
