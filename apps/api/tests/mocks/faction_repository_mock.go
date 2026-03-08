package mocks

import (
	"context"

	"github.com/faction-hub/api/internal/models"
	"github.com/faction-hub/api/internal/repository"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
)

// MockFactionRepository is a mock implementation of repository.FactionRepository
type MockFactionRepository struct {
	mock.Mock
}

func (m *MockFactionRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.Faction, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Faction), args.Error(1)
}

func (m *MockFactionRepository) FindByGuildID(ctx context.Context, guildID string) (*models.Faction, error) {
	args := m.Called(ctx, guildID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Faction), args.Error(1)
}

func (m *MockFactionRepository) Create(ctx context.Context, faction *models.Faction) (*models.Faction, error) {
	args := m.Called(ctx, faction)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Faction), args.Error(1)
}

func (m *MockFactionRepository) Update(ctx context.Context, faction *models.Faction) (*models.Faction, error) {
	args := m.Called(ctx, faction)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Faction), args.Error(1)
}

func (m *MockFactionRepository) Delete(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockFactionRepository) ListByUserID(ctx context.Context, userID uuid.UUID, page, pageSize int) ([]models.Faction, *repository.Pagination, error) {
	args := m.Called(ctx, userID, page, pageSize)
	if args.Get(0) == nil {
		return nil, nil, args.Error(2)
	}
	return args.Get(0).([]models.Faction), args.Get(1).(*repository.Pagination), args.Error(2)
}

func (m *MockFactionRepository) ListByHubID(ctx context.Context, hubID uuid.UUID, page, pageSize int) ([]models.Faction, *repository.Pagination, error) {
	args := m.Called(ctx, hubID, page, pageSize)
	if args.Get(0) == nil {
		return nil, nil, args.Error(2)
	}
	return args.Get(0).([]models.Faction), args.Get(1).(*repository.Pagination), args.Error(2)
}

// Ensure MockFactionRepository implements FactionRepository
var _ repository.FactionRepository = (*MockFactionRepository)(nil)
