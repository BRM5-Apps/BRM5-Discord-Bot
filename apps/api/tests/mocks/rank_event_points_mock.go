package mocks

import (
	"context"
	"time"

	"github.com/faction-hub/api/internal/models"
	"github.com/faction-hub/api/internal/repository"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
)

// MockPermissionRepository is a mock implementation of repository.PermissionRepository
type MockPermissionRepository struct {
	mock.Mock
}

func (m *MockPermissionRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.Permission, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Permission), args.Error(1)
}

func (m *MockPermissionRepository) FindByKey(ctx context.Context, key string) (*models.Permission, error) {
	args := m.Called(ctx, key)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Permission), args.Error(1)
}

func (m *MockPermissionRepository) List(ctx context.Context) ([]models.Permission, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]models.Permission), args.Error(1)
}

func (m *MockPermissionRepository) GetRankPermissions(ctx context.Context, rankID uuid.UUID) ([]models.Permission, error) {
	args := m.Called(ctx, rankID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]models.Permission), args.Error(1)
}

func (m *MockPermissionRepository) GetUserPermissions(ctx context.Context, factionID, userID uuid.UUID) ([]models.Permission, error) {
	args := m.Called(ctx, factionID, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]models.Permission), args.Error(1)
}

func (m *MockPermissionRepository) GetUserPermissionKeys(ctx context.Context, userID, factionID uuid.UUID) ([]string, error) {
	args := m.Called(ctx, userID, factionID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]string), args.Error(1)
}

func (m *MockPermissionRepository) GetUserPermissionKeysForHub(ctx context.Context, userID, hubID uuid.UUID) ([]string, error) {
	args := m.Called(ctx, userID, hubID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]string), args.Error(1)
}

func (m *MockPermissionRepository) GetUserRankLevel(ctx context.Context, userID, factionID uuid.UUID) (int, error) {
	args := m.Called(ctx, userID, factionID)
	return args.Int(0), args.Error(1)
}

func (m *MockPermissionRepository) GetUserRankLevelForHub(ctx context.Context, userID, hubID uuid.UUID) (int, error) {
	args := m.Called(ctx, userID, hubID)
	return args.Int(0), args.Error(1)
}

func (m *MockPermissionRepository) SeedPermissions(ctx context.Context, permissions []models.Permission) error {
	args := m.Called(ctx, permissions)
	return args.Error(0)
}

// Ensure MockPermissionRepository implements PermissionRepository
var _ repository.PermissionRepository = (*MockPermissionRepository)(nil)

// MockPointsRepository is a mock implementation of repository.PointsRepository
type MockPointsRepository struct {
	mock.Mock
}

func (m *MockPointsRepository) GetUserPoints(ctx context.Context, factionUserID uuid.UUID) (*models.UserPoints, error) {
	args := m.Called(ctx, factionUserID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.UserPoints), args.Error(1)
}

func (m *MockPointsRepository) UpsertUserPoints(ctx context.Context, points *models.UserPoints) (*models.UserPoints, error) {
	args := m.Called(ctx, points)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.UserPoints), args.Error(1)
}

func (m *MockPointsRepository) CreateTransaction(ctx context.Context, transaction *models.PointTransaction) (*models.PointTransaction, error) {
	args := m.Called(ctx, transaction)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.PointTransaction), args.Error(1)
}

func (m *MockPointsRepository) ListTransactions(ctx context.Context, factionUserID uuid.UUID, startDate, endDate *time.Time) ([]models.PointTransaction, error) {
	args := m.Called(ctx, factionUserID, startDate, endDate)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]models.PointTransaction), args.Error(1)
}

func (m *MockPointsRepository) GetPromotionThresholds(ctx context.Context, rankID uuid.UUID) (*models.PromotionThreshold, error) {
	args := m.Called(ctx, rankID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.PromotionThreshold), args.Error(1)
}

func (m *MockPointsRepository) CreatePromotionFlag(ctx context.Context, flag *models.PromotionFlag) (*models.PromotionFlag, error) {
	args := m.Called(ctx, flag)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.PromotionFlag), args.Error(1)
}

func (m *MockPointsRepository) ListPromotionFlags(ctx context.Context, factionID uuid.UUID, status string, page, pageSize int) ([]models.PromotionFlag, *repository.Pagination, error) {
	args := m.Called(ctx, factionID, status, page, pageSize)
	if args.Get(0) == nil {
		return nil, nil, args.Error(2)
	}
	var pagination *repository.Pagination
	if args.Get(1) != nil {
		pagination = args.Get(1).(*repository.Pagination)
	}
	return args.Get(0).([]models.PromotionFlag), pagination, args.Error(2)
}

func (m *MockPointsRepository) UpdatePromotionFlag(ctx context.Context, flag *models.PromotionFlag) (*models.PromotionFlag, error) {
	args := m.Called(ctx, flag)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.PromotionFlag), args.Error(1)
}

func (m *MockPointsRepository) ResetWeeklyPoints(ctx context.Context) error {
	args := m.Called(ctx)
	return args.Error(0)
}

func (m *MockPointsRepository) ResetMonthlyPoints(ctx context.Context) error {
	args := m.Called(ctx)
	return args.Error(0)
}

// Ensure MockPointsRepository implements PointsRepository
var _ repository.PointsRepository = (*MockPointsRepository)(nil)

// MockPointsMemberRepository mocks faction user lookup for points
type MockPointsMemberRepository struct {
	mock.Mock
}

func (m *MockPointsMemberRepository) GetFactionUserByID(ctx context.Context, id uuid.UUID) (*models.FactionUser, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.FactionUser), args.Error(1)
}

func (m *MockPointsMemberRepository) GetFactionUserByUserAndFaction(ctx context.Context, factionID, userID uuid.UUID) (*models.FactionUser, error) {
	args := m.Called(ctx, factionID, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.FactionUser), args.Error(1)
}
