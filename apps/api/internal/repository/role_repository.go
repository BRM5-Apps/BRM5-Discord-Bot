package repository

import (
	"context"

	"github.com/faction-hub/api/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// RoleRepository is kept for backward compatibility and maps to Rank.
type RoleRepository interface {
	FindByName(ctx context.Context, name string) (*models.Rank, error)
	Create(ctx context.Context, rank *models.Rank) error
}

type roleRepository struct {
	db *gorm.DB
}

func NewRoleRepository(db *gorm.DB) RoleRepository {
	return &roleRepository{db: db}
}

func (r *roleRepository) FindByName(ctx context.Context, name string) (*models.Rank, error) {
	var rank models.Rank
	if err := r.db.WithContext(ctx).Where("name = ?", name).First(&rank).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &rank, nil
}

func (r *roleRepository) Create(ctx context.Context, rank *models.Rank) error {
	if rank.ID == uuid.Nil {
		rank.ID = uuid.New()
	}
	return r.db.WithContext(ctx).Create(rank).Error
}
