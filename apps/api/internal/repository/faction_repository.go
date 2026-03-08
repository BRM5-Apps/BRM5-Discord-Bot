package repository

import (
	"context"

	"github.com/faction-hub/api/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// FactionRepository defines faction data access methods
type FactionRepository interface {
	FindByID(ctx context.Context, id uuid.UUID) (*models.Faction, error)
	FindByGuildID(ctx context.Context, guildID string) (*models.Faction, error)
	Create(ctx context.Context, faction *models.Faction) (*models.Faction, error)
	Update(ctx context.Context, faction *models.Faction) (*models.Faction, error)
	Delete(ctx context.Context, id uuid.UUID) error
	ListByUserID(ctx context.Context, userID uuid.UUID, page, pageSize int) ([]models.Faction, *Pagination, error)
	ListByHubID(ctx context.Context, hubID uuid.UUID, page, pageSize int) ([]models.Faction, *Pagination, error)
}

type factionRepository struct {
	db *gorm.DB
}

// NewFactionRepository creates a new faction repository
func NewFactionRepository(db *gorm.DB) FactionRepository {
	return &factionRepository{db: db}
}

func (r *factionRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.Faction, error) {
	var faction models.Faction
	if err := r.db.WithContext(ctx).Preload("Owner").Where("id = ?", id).First(&faction).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &faction, nil
}

func (r *factionRepository) FindByGuildID(ctx context.Context, guildID string) (*models.Faction, error) {
	var faction models.Faction
	if err := r.db.WithContext(ctx).Preload("Owner").Where("discord_guild_id = ?", guildID).First(&faction).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &faction, nil
}

func (r *factionRepository) Create(ctx context.Context, faction *models.Faction) (*models.Faction, error) {
	if err := r.db.WithContext(ctx).Create(faction).Error; err != nil {
		return nil, err
	}
	return faction, nil
}

func (r *factionRepository) Update(ctx context.Context, faction *models.Faction) (*models.Faction, error) {
	if err := r.db.WithContext(ctx).Save(faction).Error; err != nil {
		return nil, err
	}
	return faction, nil
}

func (r *factionRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.Faction{}, "id = ?", id).Error
}

func (r *factionRepository) ListByUserID(ctx context.Context, userID uuid.UUID, page, pageSize int) ([]models.Faction, *Pagination, error) {
	var factions []models.Faction
	query := r.db.WithContext(ctx).
		Joins("INNER JOIN faction_users ON factions.id = faction_users.faction_id").
		Where("faction_users.user_id = ? AND faction_users.is_active = true", userID).
		Preload("Owner").
		Distinct("factions.id")

	// Count total
	var total int64
	if err := query.Model(&models.Faction{}).Count(&total).Error; err != nil {
		return nil, nil, err
	}

	// Apply pagination and fetch
	if err := query.Scopes(Paginate(page, pageSize)).Find(&factions).Error; err != nil {
		return nil, nil, err
	}

	pagination := &Pagination{
		Page:      page,
		PageSize:  pageSize,
		Total:     total,
		TotalPage: int((total + int64(pageSize) - 1) / int64(pageSize)),
	}

	return factions, pagination, nil
}

func (r *factionRepository) ListByHubID(ctx context.Context, hubID uuid.UUID, page, pageSize int) ([]models.Faction, *Pagination, error) {
	var factions []models.Faction
	query := r.db.WithContext(ctx).
		Joins("INNER JOIN faction_hub_factions ON factions.id = faction_hub_factions.faction_id").
		Where("faction_hub_factions.hub_id = ?", hubID).
		Preload("Owner")

	// Count total
	var total int64
	if err := query.Model(&models.Faction{}).Count(&total).Error; err != nil {
		return nil, nil, err
	}

	// Apply pagination and fetch
	if err := query.Scopes(Paginate(page, pageSize)).Find(&factions).Error; err != nil {
		return nil, nil, err
	}

	pagination := &Pagination{
		Page:      page,
		PageSize:  pageSize,
		Total:     total,
		TotalPage: int((total + int64(pageSize) - 1) / int64(pageSize)),
	}

	return factions, pagination, nil
}
