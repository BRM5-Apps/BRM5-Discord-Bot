package repository

import (
	"context"

	"github.com/faction-hub/api/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// EventRequestRepository defines event request data access methods
type EventRequestRepository interface {
	FindByID(ctx context.Context, id uuid.UUID) (*models.EventRequest, error)
	ListByFactionID(ctx context.Context, factionID uuid.UUID, status string, page, pageSize int) ([]models.EventRequest, *Pagination, error)
	Create(ctx context.Context, request *models.EventRequest) (*models.EventRequest, error)
	Update(ctx context.Context, request *models.EventRequest) (*models.EventRequest, error)
}

type eventRequestRepository struct {
	db *gorm.DB
}

// NewEventRequestRepository creates a new event request repository
func NewEventRequestRepository(db *gorm.DB) EventRequestRepository {
	return &eventRequestRepository{db: db}
}

func (r *eventRequestRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.EventRequest, error) {
	var request models.EventRequest
	if err := r.db.WithContext(ctx).
		Preload("Faction").
		Preload("RequestedBy").
		Preload("EventType").
		Preload("ReviewedBy").
		Where("id = ?", id).
		First(&request).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &request, nil
}

func (r *eventRequestRepository) ListByFactionID(ctx context.Context, factionID uuid.UUID, status string, page, pageSize int) ([]models.EventRequest, *Pagination, error) {
	var requests []models.EventRequest
	query := r.db.WithContext(ctx).
		Preload("Faction").
		Preload("RequestedBy").
		Preload("EventType").
		Preload("ReviewedBy").
		Where("faction_id = ?", factionID)

	// Apply status filter
	if status != "" {
		query = query.Where("status = ?", status)
	}

	// Count total
	var total int64
	if err := query.Model(&models.EventRequest{}).Count(&total).Error; err != nil {
		return nil, nil, err
	}

	// Apply pagination and fetch
	if err := query.Scopes(Paginate(page, pageSize)).Order("created_at DESC").Find(&requests).Error; err != nil {
		return nil, nil, err
	}

	pagination := &Pagination{
		Page:      page,
		PageSize:  pageSize,
		Total:     total,
		TotalPage: int((total + int64(pageSize) - 1) / int64(pageSize)),
	}

	return requests, pagination, nil
}

func (r *eventRequestRepository) Create(ctx context.Context, request *models.EventRequest) (*models.EventRequest, error) {
	if err := r.db.WithContext(ctx).Create(request).Error; err != nil {
		return nil, err
	}
	return request, nil
}

func (r *eventRequestRepository) Update(ctx context.Context, request *models.EventRequest) (*models.EventRequest, error) {
	if err := r.db.WithContext(ctx).Save(request).Error; err != nil {
		return nil, err
	}
	return request, nil
}
