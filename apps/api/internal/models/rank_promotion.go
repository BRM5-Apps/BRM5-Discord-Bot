package models

import (
	"github.com/google/uuid"
	"time"
)

type RankPromotion struct {
	ID               uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	FromRankID       uuid.UUID `gorm:"type:uuid;not null;index" json:"from_rank_id"`
	ToRankID         uuid.UUID `gorm:"type:uuid;not null;index" json:"to_rank_id"`
	RequiredPoints   int       `gorm:"not null;default:0" json:"required_points"`
	AutoPromote      bool      `gorm:"default:false" json:"auto_promote"`
	CreatedAt        time.Time `gorm:"autoCreateTime" json:"created_at"`

	// Relations
	FromRank *Rank `gorm:"foreignKey:FromRankID;references:ID;constraint:OnDelete:CASCADE" json:"from_rank,omitempty"`
	ToRank   *Rank `gorm:"foreignKey:ToRankID;references:ID;constraint:OnDelete:CASCADE" json:"to_rank,omitempty"`
}

func (RankPromotion) TableName() string {
	return "rank_promotions"
}
