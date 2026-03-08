package repository

import (
	"context"

	"github.com/faction-hub/api/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// FactionHubRepository defines faction hub data access methods
type FactionHubRepository interface {
	FindByID(ctx context.Context, id uuid.UUID) (*models.FactionHub, error)
	Create(ctx context.Context, hub *models.FactionHub) (*models.FactionHub, error)
	Update(ctx context.Context, hub *models.FactionHub) (*models.FactionHub, error)
	Delete(ctx context.Context, id uuid.UUID) error
	ListByUserID(ctx context.Context, userID uuid.UUID, page, pageSize int) ([]models.FactionHub, *Pagination, error)
	AddFaction(ctx context.Context, hubID, factionID uuid.UUID) error
	RemoveFaction(ctx context.Context, hubID, factionID uuid.UUID) error
	ListFactions(ctx context.Context, hubID uuid.UUID, page, pageSize int) ([]models.Faction, *Pagination, error)
}

type factionHubRepository struct {
	db *gorm.DB
}

// NewFactionHubRepository creates a new faction hub repository
func NewFactionHubRepository(db *gorm.DB) FactionHubRepository {
	return &factionHubRepository{db: db}
}

func (r *factionHubRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.FactionHub, error) {
	var hub models.FactionHub
	if err := r.db.WithContext(ctx).Preload("Owner").Where("id = ?", id).First(&hub).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &hub, nil
}

func (r *factionHubRepository) Create(ctx context.Context, hub *models.FactionHub) (*models.FactionHub, error) {
	if err := r.db.WithContext(ctx).Create(hub).Error; err != nil {
		return nil, err
	}
	return hub, nil
}

func (r *factionHubRepository) Update(ctx context.Context, hub *models.FactionHub) (*models.FactionHub, error) {
	if err := r.db.WithContext(ctx).Save(hub).Error; err != nil {
		return nil, err
	}
	return hub, nil
}

func (r *factionHubRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.FactionHub{}, "id = ?", id).Error
}

func (r *factionHubRepository) ListByUserID(ctx context.Context, userID uuid.UUID, page, pageSize int) ([]models.FactionHub, *Pagination, error) {
	var hubs []models.FactionHub
	query := r.db.WithContext(ctx).
		Joins("INNER JOIN faction_hub_users ON faction_hubs.id = faction_hub_users.hub_id").
		Where("faction_hub_users.user_id = ? AND faction_hub_users.is_active = true", userID).
		Preload("Owner").
		Distinct("faction_hubs.id")

	// Count total
	var total int64
	if err := query.Model(&models.FactionHub{}).Count(&total).Error; err != nil {
		return nil, nil, err
	}

	// Apply pagination and fetch
	if err := query.Scopes(Paginate(page, pageSize)).Find(&hubs).Error; err != nil {
		return nil, nil, err
	}

	pagination := &Pagination{
		Page:      page,
		PageSize:  pageSize,
		Total:     total,
		TotalPage: int((total + int64(pageSize) - 1) / int64(pageSize)),
	}

	return hubs, pagination, nil
}

func (r *factionHubRepository) AddFaction(ctx context.Context, hubID, factionID uuid.UUID) error {
	return r.db.WithContext(ctx).Create(&models.FactionHubFaction{
		HubID:     hubID,
		FactionID: factionID,
	}).Error
}

func (r *factionHubRepository) RemoveFaction(ctx context.Context, hubID, factionID uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.FactionHubFaction{}, "hub_id = ? AND faction_id = ?", hubID, factionID).Error
}

func (r *factionHubRepository) ListFactions(ctx context.Context, hubID uuid.UUID, page, pageSize int) ([]models.Faction, *Pagination, error) {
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
