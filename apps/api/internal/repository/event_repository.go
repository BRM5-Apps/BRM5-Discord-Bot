package repository

import (
	"context"
	"time"

	"github.com/faction-hub/api/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// EventRepository defines event data access methods
type EventRepository interface {
	// Event Methods
	FindByID(ctx context.Context, id uuid.UUID) (*models.Event, error)
	ListByFactionID(ctx context.Context, factionID uuid.UUID, status string, startDate, endDate *time.Time, hostID *uuid.UUID, eventTypeID *uuid.UUID, page, pageSize int) ([]models.Event, *Pagination, error)
	Create(ctx context.Context, event *models.Event) (*models.Event, error)
	Update(ctx context.Context, event *models.Event) (*models.Event, error)
	Delete(ctx context.Context, id uuid.UUID) error
	FindUpcoming(ctx context.Context, factionID uuid.UUID, limit int) ([]models.Event, error)
	FindActive(ctx context.Context, factionID uuid.UUID) ([]models.Event, error)

	// EventType Methods
	FindEventTypeByID(ctx context.Context, id uuid.UUID) (*models.EventType, error)

	// RSVP Methods
	CreateRSVP(ctx context.Context, rsvp *models.EventRSVP) (*models.EventRSVP, error)
	UpdateRSVP(ctx context.Context, rsvp *models.EventRSVP) (*models.EventRSVP, error)
	ListRSVPsByEventID(ctx context.Context, eventID uuid.UUID) ([]models.EventRSVP, error)

	// Attendance Methods
	CreateAttendance(ctx context.Context, attendance *models.EventAttendance) (*models.EventAttendance, error)
	ListAttendanceByEventID(ctx context.Context, eventID uuid.UUID) ([]models.EventAttendance, error)
	ListAttendanceByEventLogID(ctx context.Context, eventLogID uuid.UUID) ([]models.EventAttendance, error)

	// Log Methods
	CreateLog(ctx context.Context, log *models.EventLog) (*models.EventLog, error)
	ListLogsByEventID(ctx context.Context, eventID uuid.UUID) ([]models.EventLog, error)
}

type eventRepository struct {
	db *gorm.DB
}

// NewEventRepository creates a new event repository
func NewEventRepository(db *gorm.DB) EventRepository {
	return &eventRepository{db: db}
}

func (r *eventRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.Event, error) {
	var event models.Event
	if err := r.db.WithContext(ctx).
		Preload("Faction").
		Preload("FactionHub").
		Preload("EventType").
		Preload("HostUser").
		Where("id = ?", id).
		First(&event).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &event, nil
}

func (r *eventRepository) ListByFactionID(ctx context.Context, factionID uuid.UUID, status string, startDate, endDate *time.Time, hostID *uuid.UUID, eventTypeID *uuid.UUID, page, pageSize int) ([]models.Event, *Pagination, error) {
	var events []models.Event
	query := r.db.WithContext(ctx).
		Preload("Faction").
		Preload("FactionHub").
		Preload("EventType").
		Preload("HostUser").
		Where("factionId = ?", factionID)

	// Apply filters
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if startDate != nil {
		query = query.Where("scheduledStart >= ?", startDate)
	}
	if endDate != nil {
		query = query.Where("scheduledStart <= ?", endDate)
	}
	if hostID != nil {
		query = query.Where("hostUserId = ?", hostID)
	}
	if eventTypeID != nil {
		query = query.Where("eventTypeId = ?", eventTypeID)
	}

	// Count total
	var total int64
	if err := query.Model(&models.Event{}).Count(&total).Error; err != nil {
		return nil, nil, err
	}

	// Apply pagination and fetch
	if err := query.Scopes(Paginate(page, pageSize)).Order("scheduledStart").Find(&events).Error; err != nil {
		return nil, nil, err
	}

	pagination := &Pagination{
		Page:      page,
		PageSize:  pageSize,
		Total:     total,
		TotalPage: int((total + int64(pageSize) - 1) / int64(pageSize)),
	}

	return events, pagination, nil
}

func (r *eventRepository) Create(ctx context.Context, event *models.Event) (*models.Event, error) {
	if err := r.db.WithContext(ctx).Create(event).Error; err != nil {
		return nil, err
	}
	return event, nil
}

func (r *eventRepository) Update(ctx context.Context, event *models.Event) (*models.Event, error) {
	if err := r.db.WithContext(ctx).Save(event).Error; err != nil {
		return nil, err
	}
	return event, nil
}

func (r *eventRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.Event{}, "id = ?", id).Error
}

func (r *eventRepository) FindUpcoming(ctx context.Context, factionID uuid.UUID, limit int) ([]models.Event, error) {
	var events []models.Event
	if err := r.db.WithContext(ctx).
		Preload("Faction").
		Preload("EventType").
		Preload("HostUser").
		Where("factionId = ? AND status = ? AND scheduledStart > ?", factionID, "scheduled", time.Now()).
		Order("scheduledStart ASC").
		Limit(limit).
		Find(&events).Error; err != nil {
		return nil, err
	}
	return events, nil
}

func (r *eventRepository) FindActive(ctx context.Context, factionID uuid.UUID) ([]models.Event, error) {
	var events []models.Event
	if err := r.db.WithContext(ctx).
		Preload("Faction").
		Preload("EventType").
		Preload("HostUser").
		Where("factionId = ? AND status = ?", factionID, "active").
		Find(&events).Error; err != nil {
		return nil, err
	}
	return events, nil
}

// --- EventType Methods ---

func (r *eventRepository) FindEventTypeByID(ctx context.Context, id uuid.UUID) (*models.EventType, error) {
	var eventType models.EventType
	if err := r.db.WithContext(ctx).
		Preload("Faction").
		Preload("FactionHub").
		Where("id = ?", id).
		First(&eventType).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &eventType, nil
}

// --- RSVP Methods ---

func (r *eventRepository) CreateRSVP(ctx context.Context, rsvp *models.EventRSVP) (*models.EventRSVP, error) {
	if err := r.db.WithContext(ctx).Create(rsvp).Error; err != nil {
		return nil, err
	}
	return rsvp, nil
}

func (r *eventRepository) UpdateRSVP(ctx context.Context, rsvp *models.EventRSVP) (*models.EventRSVP, error) {
	if err := r.db.WithContext(ctx).Save(rsvp).Error; err != nil {
		return nil, err
	}
	return rsvp, nil
}

func (r *eventRepository) ListRSVPsByEventID(ctx context.Context, eventID uuid.UUID) ([]models.EventRSVP, error) {
	var rsvps []models.EventRSVP
	if err := r.db.WithContext(ctx).
		Preload("Event").
		Preload("User").
		Preload("EventButton").
		Where("eventId = ?", eventID).
		Find(&rsvps).Error; err != nil {
		return nil, err
	}
	return rsvps, nil
}

// --- Attendance Methods ---

func (r *eventRepository) CreateAttendance(ctx context.Context, attendance *models.EventAttendance) (*models.EventAttendance, error) {
	if err := r.db.WithContext(ctx).Create(attendance).Error; err != nil {
		return nil, err
	}
	return attendance, nil
}

func (r *eventRepository) ListAttendanceByEventID(ctx context.Context, eventID uuid.UUID) ([]models.EventAttendance, error) {
	var attendances []models.EventAttendance
	if err := r.db.WithContext(ctx).
		Preload("EventLog").
		Preload("User").
		Where(""+ // Join with EventLog to filter by eventId
			"eventLogId IN (SELECT id FROM EventLog WHERE eventId = ?)", eventID).
		Find(&attendances).Error; err != nil {
		return nil, err
	}
	return attendances, nil
}

func (r *eventRepository) ListAttendanceByEventLogID(ctx context.Context, eventLogID uuid.UUID) ([]models.EventAttendance, error) {
	var attendances []models.EventAttendance
	if err := r.db.WithContext(ctx).
		Preload("EventLog").
		Preload("User").
		Where("eventLogId = ?", eventLogID).
		Find(&attendances).Error; err != nil {
		return nil, err
	}
	return attendances, nil
}

// --- Log Methods ---

func (r *eventRepository) CreateLog(ctx context.Context, log *models.EventLog) (*models.EventLog, error) {
	if err := r.db.WithContext(ctx).Create(log).Error; err != nil {
		return nil, err
	}
	return log, nil
}

func (r *eventRepository) ListLogsByEventID(ctx context.Context, eventID uuid.UUID) ([]models.EventLog, error) {
	var logs []models.EventLog
	if err := r.db.WithContext(ctx).
		Preload("Event").
		Preload("Faction").
		Preload("FactionHub").
		Preload("LoggedBy").
		Where("eventId = ?", eventID).
		Order("createdAt DESC").
		Find(&logs).Error; err != nil {
		return nil, err
	}
	return logs, nil
}
