package mocks

import (
	"context"
	"time"

	"github.com/faction-hub/api/internal/models"
	"github.com/faction-hub/api/internal/repository"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
)

// MockEventRepository is a mock implementation of repository.EventRepository
type MockEventRepository struct {
	mock.Mock
}

func (m *MockEventRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.Event, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Event), args.Error(1)
}

func (m *MockEventRepository) ListByFactionID(ctx context.Context, factionID uuid.UUID, status string, startDate, endDate *time.Time, hostID *uuid.UUID, eventTypeID *uuid.UUID, page, pageSize int) ([]models.Event, *repository.Pagination, error) {
	args := m.Called(ctx, factionID, status, startDate, endDate, hostID, eventTypeID, page, pageSize)
	if args.Get(0) == nil {
		return nil, nil, args.Error(2)
	}
	var p *repository.Pagination
	if args.Get(1) != nil {
		p = args.Get(1).(*repository.Pagination)
	}
	return args.Get(0).([]models.Event), p, args.Error(2)
}

func (m *MockEventRepository) Create(ctx context.Context, event *models.Event) (*models.Event, error) {
	args := m.Called(ctx, event)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Event), args.Error(1)
}

func (m *MockEventRepository) Update(ctx context.Context, event *models.Event) (*models.Event, error) {
	args := m.Called(ctx, event)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Event), args.Error(1)
}

func (m *MockEventRepository) Delete(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockEventRepository) FindUpcoming(ctx context.Context, factionID uuid.UUID, limit int) ([]models.Event, error) {
	args := m.Called(ctx, factionID, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]models.Event), args.Error(1)
}

func (m *MockEventRepository) FindActive(ctx context.Context, factionID uuid.UUID) ([]models.Event, error) {
	args := m.Called(ctx, factionID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]models.Event), args.Error(1)
}

func (m *MockEventRepository) FindEventTypeByID(ctx context.Context, id uuid.UUID) (*models.EventType, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.EventType), args.Error(1)
}

func (m *MockEventRepository) CreateRSVP(ctx context.Context, rsvp *models.EventRSVP) (*models.EventRSVP, error) {
	args := m.Called(ctx, rsvp)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.EventRSVP), args.Error(1)
}

func (m *MockEventRepository) UpdateRSVP(ctx context.Context, rsvp *models.EventRSVP) (*models.EventRSVP, error) {
	args := m.Called(ctx, rsvp)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.EventRSVP), args.Error(1)
}

func (m *MockEventRepository) ListRSVPsByEventID(ctx context.Context, eventID uuid.UUID) ([]models.EventRSVP, error) {
	args := m.Called(ctx, eventID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]models.EventRSVP), args.Error(1)
}

func (m *MockEventRepository) CreateAttendance(ctx context.Context, attendance *models.EventAttendance) (*models.EventAttendance, error) {
	args := m.Called(ctx, attendance)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.EventAttendance), args.Error(1)
}

func (m *MockEventRepository) ListAttendanceByEventID(ctx context.Context, eventID uuid.UUID) ([]models.EventAttendance, error) {
	args := m.Called(ctx, eventID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]models.EventAttendance), args.Error(1)
}

func (m *MockEventRepository) ListAttendanceByEventLogID(ctx context.Context, eventLogID uuid.UUID) ([]models.EventAttendance, error) {
	args := m.Called(ctx, eventLogID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]models.EventAttendance), args.Error(1)
}

func (m *MockEventRepository) CreateLog(ctx context.Context, log *models.EventLog) (*models.EventLog, error) {
	args := m.Called(ctx, log)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.EventLog), args.Error(1)
}

func (m *MockEventRepository) ListLogsByEventID(ctx context.Context, eventID uuid.UUID) ([]models.EventLog, error) {
	args := m.Called(ctx, eventID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]models.EventLog), args.Error(1)
}

// Ensure MockEventRepository implements EventRepository
var _ repository.EventRepository = (*MockEventRepository)(nil)
