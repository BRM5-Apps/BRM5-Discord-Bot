package repository

import (
	"context"

	"github.com/faction-hub/api/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ModerationRepository defines moderation data access methods
type ModerationRepository interface {
	// Punishments
	CreatePunishment(ctx context.Context, punishment *models.Punishment) (*models.Punishment, error)
	ListPunishments(ctx context.Context, factionID *uuid.UUID, userID *uuid.UUID, punishmentType string, activeOnly bool, page, pageSize int) ([]models.Punishment, *Pagination, error)
	DeactivatePunishment(ctx context.Context, id uuid.UUID) error

	// Blacklist
	GetBlacklistEntry(ctx context.Context, discordID string) (*models.PL5Blacklist, error)
	AddToBlacklist(ctx context.Context, entry *models.PL5Blacklist) (*models.PL5Blacklist, error)
	RemoveFromBlacklist(ctx context.Context, discordID string) error
	ListBlacklist(ctx context.Context, page, pageSize int) ([]models.PL5Blacklist, *Pagination, error)

	// Blacklist Config
	GetBlacklistConfig(ctx context.Context, factionID uuid.UUID) (*models.PL5BlacklistConfig, error)
	UpsertBlacklistConfig(ctx context.Context, config *models.PL5BlacklistConfig) (*models.PL5BlacklistConfig, error)
}

type moderationRepository struct {
	db *gorm.DB
}

// NewModerationRepository creates a new moderation repository
func NewModerationRepository(db *gorm.DB) ModerationRepository {
	return &moderationRepository{db: db}
}

// --- Punishment Methods ---

func (r *moderationRepository) CreatePunishment(ctx context.Context, punishment *models.Punishment) (*models.Punishment, error) {
	if err := r.db.WithContext(ctx).Create(punishment).Error; err != nil {
		return nil, err
	}
	return punishment, nil
}

func (r *moderationRepository) ListPunishments(ctx context.Context, factionID *uuid.UUID, userID *uuid.UUID, punishmentType string, activeOnly bool, page, pageSize int) ([]models.Punishment, *Pagination, error) {
	var punishments []models.Punishment
	query := r.db.WithContext(ctx).Preload("Faction").Preload("User").Preload("IssuedBy")

	// Apply filters
	if factionID != nil {
		query = query.Where("faction_id = ?", factionID)
	}
	if userID != nil {
		query = query.Where("user_id = ?", userID)
	}
	if punishmentType != "" {
		query = query.Where("type = ?", punishmentType)
	}
	if activeOnly {
		query = query.Where("is_active = true")
	}

	// Count total
	var total int64
	if err := query.Model(&models.Punishment{}).Count(&total).Error; err != nil {
		return nil, nil, err
	}

	// Apply pagination and fetch
	if err := query.Scopes(Paginate(page, pageSize)).Order("created_at DESC").Find(&punishments).Error; err != nil {
		return nil, nil, err
	}

	pagination := &Pagination{
		Page:      page,
		PageSize:  pageSize,
		Total:     total,
		TotalPage: int((total + int64(pageSize) - 1) / int64(pageSize)),
	}

	return punishments, pagination, nil
}

func (r *moderationRepository) DeactivatePunishment(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Model(&models.Punishment{}).Where("id = ?", id).Update("is_active", false).Error
}

// --- Blacklist Methods ---

func (r *moderationRepository) GetBlacklistEntry(ctx context.Context, discordID string) (*models.PL5Blacklist, error) {
	var entry models.PL5Blacklist
	if err := r.db.WithContext(ctx).Preload("AddedBy").Where("discord_id = ?", discordID).First(&entry).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &entry, nil
}

func (r *moderationRepository) AddToBlacklist(ctx context.Context, entry *models.PL5Blacklist) (*models.PL5Blacklist, error) {
	if err := r.db.WithContext(ctx).Create(entry).Error; err != nil {
		return nil, err
	}
	return entry, nil
}

func (r *moderationRepository) RemoveFromBlacklist(ctx context.Context, discordID string) error {
	return r.db.WithContext(ctx).Delete(&models.PL5Blacklist{}, "discord_id = ?", discordID).Error
}

func (r *moderationRepository) ListBlacklist(ctx context.Context, page, pageSize int) ([]models.PL5Blacklist, *Pagination, error) {
	var entries []models.PL5Blacklist
	query := r.db.WithContext(ctx).Preload("AddedBy")

	// Count total
	var total int64
	if err := query.Model(&models.PL5Blacklist{}).Count(&total).Error; err != nil {
		return nil, nil, err
	}

	// Apply pagination and fetch
	if err := query.Scopes(Paginate(page, pageSize)).Order("created_at DESC").Find(&entries).Error; err != nil {
		return nil, nil, err
	}

	pagination := &Pagination{
		Page:      page,
		PageSize:  pageSize,
		Total:     total,
		TotalPage: int((total + int64(pageSize) - 1) / int64(pageSize)),
	}

	return entries, pagination, nil
}

// --- Blacklist Config Methods ---

func (r *moderationRepository) GetBlacklistConfig(ctx context.Context, factionID uuid.UUID) (*models.PL5BlacklistConfig, error) {
	var config models.PL5BlacklistConfig
	if err := r.db.WithContext(ctx).Preload("Faction").Where("faction_id = ?", factionID).First(&config).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &config, nil
}

func (r *moderationRepository) UpsertBlacklistConfig(ctx context.Context, config *models.PL5BlacklistConfig) (*models.PL5BlacklistConfig, error) {
	if err := r.db.WithContext(ctx).Save(config).Error; err != nil {
		return nil, err
	}
	return config, nil
}
