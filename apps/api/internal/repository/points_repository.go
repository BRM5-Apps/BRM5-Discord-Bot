package repository

import (
	"context"
	"time"

	"github.com/faction-hub/api/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// PointsRepository defines points and promotion data access methods
type PointsRepository interface {
	// User Points
	GetUserPoints(ctx context.Context, factionUserID uuid.UUID) (*models.UserPoints, error)
	UpsertUserPoints(ctx context.Context, points *models.UserPoints) (*models.UserPoints, error)

	// Transactions
	CreateTransaction(ctx context.Context, transaction *models.PointTransaction) (*models.PointTransaction, error)
	ListTransactions(ctx context.Context, factionUserID uuid.UUID, startDate, endDate *time.Time) ([]models.PointTransaction, error)

	// Promotion Thresholds
	GetPromotionThresholds(ctx context.Context, rankID uuid.UUID) (*models.PromotionThreshold, error)

	// Promotion Flags
	CreatePromotionFlag(ctx context.Context, flag *models.PromotionFlag) (*models.PromotionFlag, error)
	ListPromotionFlags(ctx context.Context, factionID uuid.UUID, status string, page, pageSize int) ([]models.PromotionFlag, *Pagination, error)
	UpdatePromotionFlag(ctx context.Context, flag *models.PromotionFlag) (*models.PromotionFlag, error)

	// Reset Methods
	ResetWeeklyPoints(ctx context.Context) error
	ResetMonthlyPoints(ctx context.Context) error
}

type pointsRepository struct {
	db *gorm.DB
}

// NewPointsRepository creates a new points repository
func NewPointsRepository(db *gorm.DB) PointsRepository {
	return &pointsRepository{db: db}
}

// --- User Points ---

func (r *pointsRepository) GetUserPoints(ctx context.Context, factionUserID uuid.UUID) (*models.UserPoints, error) {
	var points models.UserPoints
	if err := r.db.WithContext(ctx).Preload("FactionUser").Where("faction_user_id = ?", factionUserID).First(&points).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &points, nil
}

func (r *pointsRepository) UpsertUserPoints(ctx context.Context, points *models.UserPoints) (*models.UserPoints, error) {
	if err := r.db.WithContext(ctx).Save(points).Error; err != nil {
		return nil, err
	}
	return points, nil
}

// --- Transactions ---

func (r *pointsRepository) CreateTransaction(ctx context.Context, transaction *models.PointTransaction) (*models.PointTransaction, error) {
	if err := r.db.WithContext(ctx).Create(transaction).Error; err != nil {
		return nil, err
	}
	return transaction, nil
}

func (r *pointsRepository) ListTransactions(ctx context.Context, factionUserID uuid.UUID, startDate, endDate *time.Time) ([]models.PointTransaction, error) {
	var transactions []models.PointTransaction
	query := r.db.WithContext(ctx).Preload("FactionUser").Where("faction_user_id = ?", factionUserID)

	// Apply date filters
	if startDate != nil {
		query = query.Where("created_at >= ?", startDate)
	}
	if endDate != nil {
		query = query.Where("created_at <= ?", endDate)
	}

	if err := query.Order("created_at DESC").Find(&transactions).Error; err != nil {
		return nil, err
	}
	return transactions, nil
}

// --- Promotion Thresholds ---

func (r *pointsRepository) GetPromotionThresholds(ctx context.Context, rankID uuid.UUID) (*models.PromotionThreshold, error) {
	var threshold models.PromotionThreshold
	if err := r.db.WithContext(ctx).Preload("Rank").Where("rank_id = ?", rankID).First(&threshold).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &threshold, nil
}

// --- Promotion Flags ---

func (r *pointsRepository) CreatePromotionFlag(ctx context.Context, flag *models.PromotionFlag) (*models.PromotionFlag, error) {
	if err := r.db.WithContext(ctx).Create(flag).Error; err != nil {
		return nil, err
	}
	return flag, nil
}

func (r *pointsRepository) ListPromotionFlags(ctx context.Context, factionID uuid.UUID, status string, page, pageSize int) ([]models.PromotionFlag, *Pagination, error) {
	var flags []models.PromotionFlag
	query := r.db.WithContext(ctx).
		Joins("JOIN faction_users ON promotion_flags.faction_user_id = faction_users.id").
		Preload("FactionUser").
		Preload("Rank").
		Preload("ReviewedBy").
		Where("faction_users.faction_id = ?", factionID)

	// Apply status filter
	if status != "" {
		query = query.Where("promotion_flags.status = ?", status)
	}

	// Count total
	var total int64
	if err := query.Model(&models.PromotionFlag{}).Count(&total).Error; err != nil {
		return nil, nil, err
	}

	// Apply pagination and fetch
	if err := query.Scopes(Paginate(page, pageSize)).Order("flagged_at DESC").Find(&flags).Error; err != nil {
		return nil, nil, err
	}

	pagination := &Pagination{
		Page:      page,
		PageSize:  pageSize,
		Total:     total,
		TotalPage: int((total + int64(pageSize) - 1) / int64(pageSize)),
	}

	return flags, pagination, nil
}

func (r *pointsRepository) UpdatePromotionFlag(ctx context.Context, flag *models.PromotionFlag) (*models.PromotionFlag, error) {
	if err := r.db.WithContext(ctx).Save(flag).Error; err != nil {
		return nil, err
	}
	return flag, nil
}

// --- Reset Methods ---

func (r *pointsRepository) ResetWeeklyPoints(ctx context.Context) error {
	return r.db.WithContext(ctx).Model(&models.UserPoints{}).Update("weekly_points", 0).Error
}

func (r *pointsRepository) ResetMonthlyPoints(ctx context.Context) error {
	return r.db.WithContext(ctx).Model(&models.UserPoints{}).Update("monthly_points", 0).Error
}
