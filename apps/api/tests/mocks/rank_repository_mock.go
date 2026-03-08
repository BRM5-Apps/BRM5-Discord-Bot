package mocks

import (
	"context"

	"github.com/faction-hub/api/internal/models"
	"github.com/faction-hub/api/internal/repository"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
)

// MockRankRepository is a mock implementation of repository.RankRepository
type MockRankRepository struct {
	mock.Mock
}

func (m *MockRankRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.Rank, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Rank), args.Error(1)
}

func (m *MockRankRepository) ListByFactionID(ctx context.Context, factionID uuid.UUID) ([]models.Rank, error) {
	args := m.Called(ctx, factionID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]models.Rank), args.Error(1)
}

func (m *MockRankRepository) Create(ctx context.Context, rank *models.Rank) (*models.Rank, error) {
	args := m.Called(ctx, rank)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Rank), args.Error(1)
}

func (m *MockRankRepository) Update(ctx context.Context, rank *models.Rank) (*models.Rank, error) {
	args := m.Called(ctx, rank)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Rank), args.Error(1)
}

func (m *MockRankRepository) Delete(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockRankRepository) SetPermissions(ctx context.Context, rankID uuid.UUID, permissionIDs []uuid.UUID) error {
	args := m.Called(ctx, rankID, permissionIDs)
	return args.Error(0)
}

func (m *MockRankRepository) GetRankPermissions(ctx context.Context, rankID uuid.UUID) ([]models.Permission, error) {
	args := m.Called(ctx, rankID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]models.Permission), args.Error(1)
}

func (m *MockRankRepository) ListByHubID(ctx context.Context, hubID uuid.UUID) ([]models.Rank, error) {
	args := m.Called(ctx, hubID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]models.Rank), args.Error(1)
}

func (m *MockRankRepository) FindDefaultByFactionID(ctx context.Context, factionID uuid.UUID) (*models.Rank, error) {
	args := m.Called(ctx, factionID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Rank), args.Error(1)
}

func (m *MockRankRepository) ReorderLevels(ctx context.Context, rankID uuid.UUID, newLevel int) error {
	args := m.Called(ctx, rankID, newLevel)
	return args.Error(0)
}

func (m *MockRankRepository) GetWithPermissions(ctx context.Context, id uuid.UUID) (*models.Rank, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Rank), args.Error(1)
}

func (m *MockRankRepository) AddPermissions(ctx context.Context, rankID uuid.UUID, permissionIDs []uuid.UUID) error {
	args := m.Called(ctx, rankID, permissionIDs)
	return args.Error(0)
}

func (m *MockRankRepository) RemoveAllPermissions(ctx context.Context, rankID uuid.UUID) error {
	args := m.Called(ctx, rankID)
	return args.Error(0)
}

// Ensure MockRankRepository implements RankRepository
var _ repository.RankRepository = (*MockRankRepository)(nil)

// MockRankMembershipRepository mocks faction user management
type MockRankMembershipRepository struct {
	mock.Mock
}

func (m *MockRankMembershipRepository) FindFactionUser(ctx context.Context, factionID, userID uuid.UUID) (*models.FactionUser, error) {
	args := m.Called(ctx, factionID, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.FactionUser), args.Error(1)
}

func (m *MockRankMembershipRepository) AddMember(ctx context.Context, member *models.FactionUser) error {
	args := m.Called(ctx, member)
	return args.Error(0)
}

func (m *MockRankMembershipRepository) FindMember(ctx context.Context, factionID, userID uuid.UUID) (*models.FactionUser, error) {
	args := m.Called(ctx, factionID, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.FactionUser), args.Error(1)
}

func (m *MockRankMembershipRepository) CountMembers(ctx context.Context, factionID uuid.UUID) (int64, error) {
	args := m.Called(ctx, factionID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockRankMembershipRepository) UpdateFactionUser(ctx context.Context, member *models.FactionUser) error {
	args := m.Called(ctx, member)
	return args.Error(0)
}

func (m *MockRankMembershipRepository) ListFactionUsersByRank(ctx context.Context, factionID, rankID uuid.UUID) ([]models.FactionUser, error) {
	args := m.Called(ctx, factionID, rankID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]models.FactionUser), args.Error(1)
}

// MockRankHistoryRepository mocks rank history tracking
type MockRankHistoryRepository struct {
	mock.Mock
}

func (m *MockRankHistoryRepository) CreateRankHistory(ctx context.Context, history *models.RankHistory) error {
	args := m.Called(ctx, history)
	return args.Error(0)
}

func (m *MockRankHistoryRepository) GetPromoLock(ctx context.Context, factionUserID uuid.UUID) (*models.PromoLock, error) {
	args := m.Called(ctx, factionUserID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.PromoLock), args.Error(1)
}

// MockFactionConfigRepository mocks faction config management
type MockFactionConfigRepository struct {
	mock.Mock
}

func (m *MockFactionConfigRepository) CreateDefaultConfig(ctx context.Context, factionID uuid.UUID) error {
	args := m.Called(ctx, factionID)
	return args.Error(0)
}
