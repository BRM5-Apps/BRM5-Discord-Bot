package repository

import (
	"context"
	"time"

	"github.com/faction-hub/api/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// StatsRepository defines statistics data access methods
type StatsRepository interface {
	// User Stats
	GetUserStats(ctx context.Context, factionUserID uuid.UUID) (*models.UserStats, error)
	UpsertUserStats(ctx context.Context, stats *models.UserStats) (*models.UserStats, error)
	CreateDailyUserStats(ctx context.Context, stats *models.UserDailyStats) (*models.UserDailyStats, error)
	GetDailyUserStats(ctx context.Context, factionUserID uuid.UUID, startDate, endDate time.Time) ([]models.UserDailyStats, error)

	// Faction Stats
	GetFactionStats(ctx context.Context, factionID uuid.UUID) (*models.FactionStats, error)
	UpsertFactionStats(ctx context.Context, stats *models.FactionStats) (*models.FactionStats, error)

	// Hub Stats
	GetHubStats(ctx context.Context, hubID uuid.UUID) (*models.FactionHubStats, error)
	UpsertHubStats(ctx context.Context, stats *models.FactionHubStats) (*models.FactionHubStats, error)

	// Guild Daily Stats
	GetGuildDailyStats(ctx context.Context, factionID uuid.UUID, startDate, endDate time.Time) ([]models.GuildDailyStats, error)
	UpsertGuildDailyStats(ctx context.Context, stats *models.GuildDailyStats) (*models.GuildDailyStats, error)

	// Hub Daily Stats
	GetHubDailyStats(ctx context.Context, hubID uuid.UUID, startDate, endDate time.Time) ([]models.FactionHubDailyStats, error)
	UpsertHubDailyStats(ctx context.Context, stats *models.FactionHubDailyStats) (*models.FactionHubDailyStats, error)

	// Increment Methods
	IncrementMessageCount(ctx context.Context, factionUserID uuid.UUID) error
	IncrementVoiceMinutes(ctx context.Context, factionUserID uuid.UUID, minutes int) error
}

type statsRepository struct {
	db *gorm.DB
}

// NewStatsRepository creates a new stats repository
func NewStatsRepository(db *gorm.DB) StatsRepository {
	return &statsRepository{db: db}
}

// --- User Stats ---

func (r *statsRepository) GetUserStats(ctx context.Context, factionUserID uuid.UUID) (*models.UserStats, error) {
	var stats models.UserStats
	if err := r.db.WithContext(ctx).Preload("FactionUser").Where("faction_user_id = ?", factionUserID).First(&stats).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &stats, nil
}

func (r *statsRepository) UpsertUserStats(ctx context.Context, stats *models.UserStats) (*models.UserStats, error) {
	if err := r.db.WithContext(ctx).Save(stats).Error; err != nil {
		return nil, err
	}
	return stats, nil
}

func (r *statsRepository) CreateDailyUserStats(ctx context.Context, stats *models.UserDailyStats) (*models.UserDailyStats, error) {
	if err := r.db.WithContext(ctx).Create(stats).Error; err != nil {
		return nil, err
	}
	return stats, nil
}

func (r *statsRepository) GetDailyUserStats(ctx context.Context, factionUserID uuid.UUID, startDate, endDate time.Time) ([]models.UserDailyStats, error) {
	var stats []models.UserDailyStats
	if err := r.db.WithContext(ctx).
		Preload("FactionUser").
		Where("faction_user_id = ? AND date >= ? AND date <= ?", factionUserID, startDate, endDate).
		Order("date DESC").
		Find(&stats).Error; err != nil {
		return nil, err
	}
	return stats, nil
}

// --- Faction Stats ---

func (r *statsRepository) GetFactionStats(ctx context.Context, factionID uuid.UUID) (*models.FactionStats, error) {
	var stats models.FactionStats
	if err := r.db.WithContext(ctx).Preload("Faction").Where("faction_id = ?", factionID).First(&stats).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &stats, nil
}

func (r *statsRepository) UpsertFactionStats(ctx context.Context, stats *models.FactionStats) (*models.FactionStats, error) {
	if err := r.db.WithContext(ctx).Save(stats).Error; err != nil {
		return nil, err
	}
	return stats, nil
}

// --- Hub Stats ---

func (r *statsRepository) GetHubStats(ctx context.Context, hubID uuid.UUID) (*models.FactionHubStats, error) {
	var stats models.FactionHubStats
	if err := r.db.WithContext(ctx).Preload("Hub").Where("hub_id = ?", hubID).First(&stats).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &stats, nil
}

func (r *statsRepository) UpsertHubStats(ctx context.Context, stats *models.FactionHubStats) (*models.FactionHubStats, error) {
	if err := r.db.WithContext(ctx).Save(stats).Error; err != nil {
		return nil, err
	}
	return stats, nil
}

// --- Guild Daily Stats ---

func (r *statsRepository) GetGuildDailyStats(ctx context.Context, factionID uuid.UUID, startDate, endDate time.Time) ([]models.GuildDailyStats, error) {
	var stats []models.GuildDailyStats
	if err := r.db.WithContext(ctx).
		Preload("Faction").
		Where("faction_id = ? AND date >= ? AND date <= ?", factionID, startDate, endDate).
		Order("date DESC").
		Find(&stats).Error; err != nil {
		return nil, err
	}
	return stats, nil
}

func (r *statsRepository) UpsertGuildDailyStats(ctx context.Context, stats *models.GuildDailyStats) (*models.GuildDailyStats, error) {
	if err := r.db.WithContext(ctx).Save(stats).Error; err != nil {
		return nil, err
	}
	return stats, nil
}

// --- Hub Daily Stats ---

func (r *statsRepository) GetHubDailyStats(ctx context.Context, hubID uuid.UUID, startDate, endDate time.Time) ([]models.FactionHubDailyStats, error) {
	var stats []models.FactionHubDailyStats
	if err := r.db.WithContext(ctx).
		Preload("Hub").
		Where("hub_id = ? AND date >= ? AND date <= ?", hubID, startDate, endDate).
		Order("date DESC").
		Find(&stats).Error; err != nil {
		return nil, err
	}
	return stats, nil
}

func (r *statsRepository) UpsertHubDailyStats(ctx context.Context, stats *models.FactionHubDailyStats) (*models.FactionHubDailyStats, error) {
	if err := r.db.WithContext(ctx).Save(stats).Error; err != nil {
		return nil, err
	}
	return stats, nil
}

// --- Increment Methods ---

func (r *statsRepository) IncrementMessageCount(ctx context.Context, factionUserID uuid.UUID) error {
	return r.db.WithContext(ctx).Model(&models.UserStats{}).
		Where("faction_user_id = ?", factionUserID).
		Update("messages_sent", gorm.Expr("messages_sent + ?", 1)).
		Error
}

func (r *statsRepository) IncrementVoiceMinutes(ctx context.Context, factionUserID uuid.UUID, minutes int) error {
	return r.db.WithContext(ctx).Model(&models.UserStats{}).
		Where("faction_user_id = ?", factionUserID).
		Update("voice_minutes", gorm.Expr("voice_minutes + ?", minutes)).
		Error
}
