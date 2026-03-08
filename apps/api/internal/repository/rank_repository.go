package repository

import (
	"context"

	"github.com/faction-hub/api/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// RankRepository defines rank data access methods
type RankRepository interface {
	FindByID(ctx context.Context, id uuid.UUID) (*models.Rank, error)
	ListByFactionID(ctx context.Context, factionID uuid.UUID) ([]models.Rank, error)
	ListByHubID(ctx context.Context, hubID uuid.UUID) ([]models.Rank, error)
	Create(ctx context.Context, rank *models.Rank) (*models.Rank, error)
	Update(ctx context.Context, rank *models.Rank) (*models.Rank, error)
	Delete(ctx context.Context, id uuid.UUID) error
	FindDefaultByFactionID(ctx context.Context, factionID uuid.UUID) (*models.Rank, error)
	ReorderLevels(ctx context.Context, rankID uuid.UUID, newLevel int) error
	GetWithPermissions(ctx context.Context, id uuid.UUID) (*models.Rank, error)
	AddPermissions(ctx context.Context, rankID uuid.UUID, permissionIDs []uuid.UUID) error
	RemoveAllPermissions(ctx context.Context, rankID uuid.UUID) error
	SetPermissions(ctx context.Context, rankID uuid.UUID, permissionIDs []uuid.UUID) error
}

type rankRepository struct {
	db *gorm.DB
}

// NewRankRepository creates a new rank repository
func NewRankRepository(db *gorm.DB) RankRepository {
	return &rankRepository{db: db}
}

func (r *rankRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.Rank, error) {
	var rank models.Rank
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&rank).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &rank, nil
}

func (r *rankRepository) ListByFactionID(ctx context.Context, factionID uuid.UUID) ([]models.Rank, error) {
	var ranks []models.Rank
	if err := r.db.WithContext(ctx).Where("faction_id = ?", factionID).Order("level DESC").Find(&ranks).Error; err != nil {
		return nil, err
	}
	return ranks, nil
}

func (r *rankRepository) ListByHubID(ctx context.Context, hubID uuid.UUID) ([]models.Rank, error) {
	var ranks []models.Rank
	if err := r.db.WithContext(ctx).Where("hub_id = ?", hubID).Order("level DESC").Find(&ranks).Error; err != nil {
		return nil, err
	}
	return ranks, nil
}

func (r *rankRepository) Create(ctx context.Context, rank *models.Rank) (*models.Rank, error) {
	if err := r.db.WithContext(ctx).Create(rank).Error; err != nil {
		return nil, err
	}
	return rank, nil
}

func (r *rankRepository) Update(ctx context.Context, rank *models.Rank) (*models.Rank, error) {
	if err := r.db.WithContext(ctx).Save(rank).Error; err != nil {
		return nil, err
	}
	return rank, nil
}

func (r *rankRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.Rank{}, "id = ?", id).Error
}

func (r *rankRepository) FindDefaultByFactionID(ctx context.Context, factionID uuid.UUID) (*models.Rank, error) {
	var rank models.Rank
	if err := r.db.WithContext(ctx).Where("faction_id = ? AND is_default = true", factionID).First(&rank).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &rank, nil
}

func (r *rankRepository) ReorderLevels(ctx context.Context, rankID uuid.UUID, newLevel int) error {
	// Shift levels of other ranks
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var rank models.Rank
		if err := tx.Where("id = ?", rankID).First(&rank).Error; err != nil {
			return err
		}

		oldLevel := rank.Level
		if newLevel > oldLevel {
			// Shifting down
			if err := tx.Where("level > ? AND level <= ?", oldLevel, newLevel).Update("level", gorm.Expr("level - 1")).Error; err != nil {
				return err
			}
		} else if newLevel < oldLevel {
			// Shifting up
			if err := tx.Where("level >= ? AND level < ?", newLevel, oldLevel).Update("level", gorm.Expr("level + 1")).Error; err != nil {
				return err
			}
		}

		return tx.Model(&rank).Update("level", newLevel).Error
	})
}

func (r *rankRepository) GetWithPermissions(ctx context.Context, id uuid.UUID) (*models.Rank, error) {
	var rank models.Rank
	if err := r.db.WithContext(ctx).
		Preload("Permissions").
		Where("id = ?", id).
		First(&rank).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &rank, nil
}

// AddPermissions adds permissions to a rank (without removing existing ones)
func (r *rankRepository) AddPermissions(ctx context.Context, rankID uuid.UUID, permissionIDs []uuid.UUID) error {
	for _, permID := range permissionIDs {
		rankPerm := models.RankPermission{
			RankID:       rankID,
			PermissionID: permID,
		}
		// Use FirstOrCreate to avoid duplicates
		if err := r.db.WithContext(ctx).Where("rank_id = ? AND permission_id = ?", rankID, permID).FirstOrCreate(&rankPerm).Error; err != nil {
			return err
		}
	}
	return nil
}

// RemoveAllPermissions removes all permissions from a rank
func (r *rankRepository) RemoveAllPermissions(ctx context.Context, rankID uuid.UUID) error {
	return r.db.WithContext(ctx).Where("rank_id = ?", rankID).Delete(&models.RankPermission{}).Error
}

// SetPermissions replaces all permissions for a rank with the specified set
func (r *rankRepository) SetPermissions(ctx context.Context, rankID uuid.UUID, permissionIDs []uuid.UUID) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Remove all existing permissions
		if err := tx.Where("rank_id = ?", rankID).Delete(&models.RankPermission{}).Error; err != nil {
			return err
		}

		// Add new permissions
		for _, permID := range permissionIDs {
			rankPerm := models.RankPermission{
				RankID:       rankID,
				PermissionID: permID,
			}
			if err := tx.Create(&rankPerm).Error; err != nil {
				return err
			}
		}

		return nil
	})
}
