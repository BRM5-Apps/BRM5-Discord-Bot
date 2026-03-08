package service

import (
	"context"
	"errors"
	"testing"

	"github.com/faction-hub/api/internal/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// mockPermissionRepository is a mock implementation of PermissionRepository
type mockPermissionRepository struct {
	mock.Mock
}

func (m *mockPermissionRepository) GetUserPermissionKeys(ctx context.Context, userID, factionID uuid.UUID) ([]string, error) {
	args := m.Called(ctx, userID, factionID)
	return args.Get(0).([]string), args.Error(1)
}

func (m *mockPermissionRepository) GetUserPermissionKeysForHub(ctx context.Context, userID, hubID uuid.UUID) ([]string, error) {
	args := m.Called(ctx, userID, hubID)
	return args.Get(0).([]string), args.Error(1)
}

func (m *mockPermissionRepository) GetUserRankLevel(ctx context.Context, userID, factionID uuid.UUID) (int, error) {
	args := m.Called(ctx, userID, factionID)
	return args.Int(0), args.Error(1)
}

func (m *mockPermissionRepository) GetUserRankLevelForHub(ctx context.Context, userID, hubID uuid.UUID) (int, error) {
	args := m.Called(ctx, userID, hubID)
	return args.Int(0), args.Error(1)
}

func (m *mockPermissionRepository) SeedPermissions(ctx context.Context, permissions []models.Permission) error {
	args := m.Called(ctx, permissions)
	return args.Error(0)
}

func (m *mockPermissionRepository) FindByKey(ctx context.Context, key string) (*models.Permission, error) {
	args := m.Called(ctx, key)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Permission), args.Error(1)
}

func (m *mockPermissionRepository) List(ctx context.Context) ([]models.Permission, error) {
	args := m.Called(ctx)
	return args.Get(0).([]models.Permission), args.Error(1)
}

func TestPermissionService_HasPermission_Success(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(mockPermissionRepository)
	svc := NewPermissionService(mockRepo)

	userID := uuid.New()
	factionID := uuid.New()
	permKey := "events.create"

	mockRepo.On("GetUserPermissionKeys", ctx, userID, factionID).Return([]string{"events.view", "events.create", "events.manage"}, nil)

	hasPermission, err := svc.HasPermission(ctx, userID, factionID, permKey)

	assert.NoError(t, err)
	assert.True(t, hasPermission)
	mockRepo.AssertExpectations(t)
}

func TestPermissionService_HasPermission_NoPermission(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(mockPermissionRepository)
	svc := NewPermissionService(mockRepo)

	userID := uuid.New()
	factionID := uuid.New()
	permKey := "members.promote"

	mockRepo.On("GetUserPermissionKeys", ctx, userID, factionID).Return([]string{"events.view", "events.create"}, nil)

	hasPermission, err := svc.HasPermission(ctx, userID, factionID, permKey)

	assert.NoError(t, err)
	assert.False(t, hasPermission)
	mockRepo.AssertExpectations(t)
}

func TestPermissionService_HasPermission_EmptyKey(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(mockPermissionRepository)
	svc := NewPermissionService(mockRepo)

	userID := uuid.New()
	factionID := uuid.New()

	hasPermission, err := svc.HasPermission(ctx, userID, factionID, "")

	assert.Error(t, err)
	assert.False(t, hasPermission)
	assert.Contains(t, err.Error(), "PERMISSION_KEY_REQUIRED")
}

func TestPermissionService_HasPermission_RepositoryError(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(mockPermissionRepository)
	svc := NewPermissionService(mockRepo)

	userID := uuid.New()
	factionID := uuid.New()
	permKey := "events.create"

	mockRepo.On("GetUserPermissionKeys", ctx, userID, factionID).Return([]string{}, errors.New("database error"))

	hasPermission, err := svc.HasPermission(ctx, userID, factionID, permKey)

	assert.Error(t, err)
	assert.False(t, hasPermission)
	assert.Contains(t, err.Error(), "PERMISSION_GET_FAILED")
	mockRepo.AssertExpectations(t)
}

func TestPermissionService_HasAnyPermission_Success(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(mockPermissionRepository)
	svc := NewPermissionService(mockRepo)

	userID := uuid.New()
	factionID := uuid.New()
	permKeys := []string{"events.manage", "events.host"}

	mockRepo.On("GetUserPermissionKeys", ctx, userID, factionID).Return([]string{"events.view", "events.create", "events.host"}, nil)

	hasPermission, err := svc.HasAnyPermission(ctx, userID, factionID, permKeys)

	assert.NoError(t, err)
	assert.True(t, hasPermission)
	mockRepo.AssertExpectations(t)
}

func TestPermissionService_HasAnyPermission_NoMatch(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(mockPermissionRepository)
	svc := NewPermissionService(mockRepo)

	userID := uuid.New()
	factionID := uuid.New()
	permKeys := []string{"members.promote", "members.kick"}

	mockRepo.On("GetUserPermissionKeys", ctx, userID, factionID).Return([]string{"events.view", "events.create"}, nil)

	hasPermission, err := svc.HasAnyPermission(ctx, userID, factionID, permKeys)

	assert.NoError(t, err)
	assert.False(t, hasPermission)
	mockRepo.AssertExpectations(t)
}

func TestPermissionService_HasAnyPermission_EmptyKeys(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(mockPermissionRepository)
	svc := NewPermissionService(mockRepo)

	userID := uuid.New()
	factionID := uuid.New()

	hasPermission, err := svc.HasAnyPermission(ctx, userID, factionID, []string{})

	assert.Error(t, err)
	assert.False(t, hasPermission)
	assert.Contains(t, err.Error(), "PERMISSION_KEYS_REQUIRED")
}

func TestPermissionService_GetUserPermissions_Success(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(mockPermissionRepository)
	svc := NewPermissionService(mockRepo)

	userID := uuid.New()
	factionID := uuid.New()
	expectedPerms := []string{"events.view", "events.create", "members.view"}

	mockRepo.On("GetUserPermissionKeys", ctx, userID, factionID).Return(expectedPerms, nil)

	perms, err := svc.GetUserPermissions(ctx, userID, factionID)

	assert.NoError(t, err)
	assert.Equal(t, expectedPerms, perms)
	mockRepo.AssertExpectations(t)
}

func TestPermissionService_GetUserRankLevel_Success(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(mockPermissionRepository)
	svc := NewPermissionService(mockRepo)

	userID := uuid.New()
	factionID := uuid.New()

	mockRepo.On("GetUserRankLevel", ctx, userID, factionID).Return(75, nil)

	level, err := svc.GetUserRankLevel(ctx, userID, factionID)

	assert.NoError(t, err)
	assert.Equal(t, 75, level)
	mockRepo.AssertExpectations(t)
}

func TestPermissionService_GetUserRankLevel_NotMember(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(mockPermissionRepository)
	svc := NewPermissionService(mockRepo)

	userID := uuid.New()
	factionID := uuid.New()

	mockRepo.On("GetUserRankLevel", ctx, userID, factionID).Return(0, nil)

	level, err := svc.GetUserRankLevel(ctx, userID, factionID)

	assert.NoError(t, err)
	assert.Equal(t, 0, level)
	mockRepo.AssertExpectations(t)
}

func TestPermissionService_CanActOnUser_ActorHigher(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(mockPermissionRepository)
	svc := NewPermissionService(mockRepo)

	actorID := uuid.New()
	targetID := uuid.New()
	factionID := uuid.New()

	mockRepo.On("GetUserRankLevel", ctx, actorID, factionID).Return(75, nil)
	mockRepo.On("GetUserRankLevel", ctx, targetID, factionID).Return(50, nil)

	canAct, err := svc.CanActOnUser(ctx, actorID, targetID, factionID)

	assert.NoError(t, err)
	assert.True(t, canAct)
	mockRepo.AssertExpectations(t)
}

func TestPermissionService_CanActOnUser_ActorEqual(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(mockPermissionRepository)
	svc := NewPermissionService(mockRepo)

	actorID := uuid.New()
	targetID := uuid.New()
	factionID := uuid.New()

	mockRepo.On("GetUserRankLevel", ctx, actorID, factionID).Return(50, nil)
	mockRepo.On("GetUserRankLevel", ctx, targetID, factionID).Return(50, nil)

	canAct, err := svc.CanActOnUser(ctx, actorID, targetID, factionID)

	assert.NoError(t, err)
	assert.False(t, canAct)
	mockRepo.AssertExpectations(t)
}

func TestPermissionService_CanActOnUser_ActorLower(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(mockPermissionRepository)
	svc := NewPermissionService(mockRepo)

	actorID := uuid.New()
	targetID := uuid.New()
	factionID := uuid.New()

	mockRepo.On("GetUserRankLevel", ctx, actorID, factionID).Return(10, nil)
	mockRepo.On("GetUserRankLevel", ctx, targetID, factionID).Return(50, nil)

	canAct, err := svc.CanActOnUser(ctx, actorID, targetID, factionID)

	assert.NoError(t, err)
	assert.False(t, canAct)
	mockRepo.AssertExpectations(t)
}

func TestPermissionService_CanActOnUser_ActorNotMember(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(mockPermissionRepository)
	svc := NewPermissionService(mockRepo)

	actorID := uuid.New()
	targetID := uuid.New()
	factionID := uuid.New()

	mockRepo.On("GetUserRankLevel", ctx, actorID, factionID).Return(0, nil)
	mockRepo.On("GetUserRankLevel", ctx, targetID, factionID).Return(50, nil)

	canAct, err := svc.CanActOnUser(ctx, actorID, targetID, factionID)

	assert.NoError(t, err)
	assert.False(t, canAct)
	mockRepo.AssertExpectations(t)
}

func TestPermissionService_SeedDefaultPermissions_Success(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(mockPermissionRepository)
	svc := NewPermissionService(mockRepo)

	mockRepo.On("SeedPermissions", ctx, mock.MatchedBy(func(perms []models.Permission) bool {
		// Verify we're seeding all 31 permissions
		return len(perms) == 31
	})).Return(nil)

	err := svc.SeedDefaultPermissions(ctx)

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestPermissionService_SeedDefaultPermissions_RepositoryError(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(mockPermissionRepository)
	svc := NewPermissionService(mockRepo)

	mockRepo.On("SeedPermissions", ctx, mock.Anything).Return(errors.New("database error"))

	err := svc.SeedDefaultPermissions(ctx)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "PERMISSION_SEED_FAILED")
	mockRepo.AssertExpectations(t)
}

func TestPermissionService_ListAllPermissions_Success(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(mockPermissionRepository)
	svc := NewPermissionService(mockRepo)

	expectedPerms := []models.Permission{
		{ID: uuid.New(), Key: "faction.view", Category: "faction"},
		{ID: uuid.New(), Key: "events.create", Category: "events"},
	}

	mockRepo.On("List", ctx).Return(expectedPerms, nil)

	perms, err := svc.ListAllPermissions(ctx)

	assert.NoError(t, err)
	assert.Equal(t, expectedPerms, perms)
	mockRepo.AssertExpectations(t)
}
