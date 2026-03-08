package service_test

import (
	"context"
	"testing"

	"github.com/faction-hub/api/internal/models"
	"github.com/faction-hub/api/internal/service"
	"github.com/faction-hub/api/tests/mocks"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestFactionService_CreateFaction(t *testing.T) {
	mockFactionRepo := new(mocks.MockFactionRepository)
	mockRankRepo := new(mocks.MockRankRepository)
	mockMemberRepo := new(mocks.MockRankMembershipRepository)
	mockConfigRepo := new(mocks.MockFactionConfigRepository)
	mockPermissionRepo := new(mocks.MockPermissionRepository)

	factionService := service.NewFactionService(
		mockFactionRepo,
		mockRankRepo,
		mockMemberRepo,
		mockConfigRepo,
		mockPermissionRepo,
	)

	t.Run("Happy Path - Create Faction Success", func(t *testing.T) {
		ctx := context.Background()
		ownerID := uuid.New()
		guildID := "123456789"
		name := "Test Faction"

		mockFactionRepo.On("FindByGuildID", ctx, guildID).Return(nil, nil).Once()
		mockFactionRepo.On("Create", ctx, mock.MatchedBy(func(f *models.Faction) bool {
			return f.Name == name && f.DiscordGuildID == guildID && f.OwnerID == ownerID
		})).Return(&models.Faction{
			ID:             uuid.New(),
			Name:           name,
			DiscordGuildID: guildID,
			OwnerID:        ownerID,
		}, nil).Once()

		// Mock default rank creation
		mockRankRepo.On("Create", ctx, mock.AnythingOfType("*models.Rank")).Return(&models.Rank{}, nil).Times(4)

		// Mock permission lookups for default ranks
		mockPermissionRepo.On("FindByKey", ctx, mock.Anything).Return(&models.Permission{ID: uuid.New()}, nil).Maybe()

		// Mock config creation
		mockConfigRepo.On("CreateDefaultConfig", ctx, mock.AnythingOfType("uuid.UUID")).Return(nil).Once()

		faction, err := factionService.CreateFaction(ctx, ownerID, name, guildID)
		assert.NoError(t, err)
		assert.NotNil(t, faction)
		assert.Equal(t, name, faction.Name)
		assert.Equal(t, guildID, faction.DiscordGuildID)

		mockFactionRepo.AssertExpectations(t)
	})

	t.Run("Duplicate Guild ID", func(t *testing.T) {
		ctx := context.Background()
		ownerID := uuid.New()
		guildID := "123456789"

		// Guild already exists
		existingFaction := &models.Faction{
			ID:             uuid.New(),
			DiscordGuildID: guildID,
		}
		mockFactionRepo.On("FindByGuildID", ctx, guildID).Return(existingFaction, nil).Once()

		faction, err := factionService.CreateFaction(ctx, ownerID, "Test Faction", guildID)
		assert.Error(t, err)
		assert.Nil(t, faction)
		assert.Contains(t, err.Error(), "guild already connected")

		mockFactionRepo.AssertExpectations(t)
	})

	t.Run("Invalid Input - Empty Name", func(t *testing.T) {
		ctx := context.Background()
		ownerID := uuid.New()

		faction, err := factionService.CreateFaction(ctx, ownerID, "", "123456789")
		assert.Error(t, err)
		assert.Nil(t, faction)
	})

	t.Run("Invalid Input - Empty Guild ID", func(t *testing.T) {
		ctx := context.Background()
		ownerID := uuid.New()

		faction, err := factionService.CreateFaction(ctx, ownerID, "Test Faction", "")
		assert.Error(t, err)
		assert.Nil(t, faction)
	})
}

func TestFactionService_UpdateFaction(t *testing.T) {
	mockFactionRepo := new(mocks.MockFactionRepository)
	mockRankRepo := new(mocks.MockRankRepository)

	factionService := service.NewFactionService(
		mockFactionRepo,
		mockRankRepo,
		nil, nil, nil,
	)

	t.Run("Owner Can Update - Success", func(t *testing.T) {
		ctx := context.Background()
		factionID := uuid.New()
		ownerID := uuid.New()
		newName := "Updated Faction Name"

		existingFaction := &models.Faction{
			ID:             factionID,
			OwnerID:        ownerID,
			Name:           "Old Name",
			DiscordGuildID: "123456789",
		}

		mockFactionRepo.On("FindByID", ctx, factionID).Return(existingFaction, nil).Once()
		mockFactionRepo.On("Update", ctx, mock.MatchedBy(func(f *models.Faction) bool {
			return f.ID == factionID && f.Name == newName
		})).Return(&models.Faction{
			ID:             factionID,
			Name:           newName,
			DiscordGuildID: "123456789",
		}, nil).Once()

		updates := service.FactionUpdateInput{
			RequesterID: ownerID,
			Name:        &newName,
		}

		faction, err := factionService.UpdateFaction(ctx, factionID, updates)
		assert.NoError(t, err)
		assert.NotNil(t, faction)
		assert.Equal(t, newName, faction.Name)

		mockFactionRepo.AssertExpectations(t)
	})

	t.Run("Non-Owner Cannot Update - Unauthorized", func(t *testing.T) {
		ctx := context.Background()
		factionID := uuid.New()
		ownerID := uuid.New()
		nonOwnerID := uuid.New()
		newName := "Updated Name"

		existingFaction := &models.Faction{
			ID:      factionID,
			OwnerID: ownerID,
			Name:    "Old Name",
		}

		mockFactionRepo.On("FindByID", ctx, factionID).Return(existingFaction, nil).Once()

		updates := service.FactionUpdateInput{
			RequesterID: nonOwnerID,
			Name:        &newName,
		}

		faction, err := factionService.UpdateFaction(ctx, factionID, updates)
		assert.Error(t, err)
		assert.Nil(t, faction)
		assert.Contains(t, err.Error(), "unauthorized")

		mockFactionRepo.AssertExpectations(t)
	})
}

func TestFactionService_DeleteFaction(t *testing.T) {
	mockFactionRepo := new(mocks.MockFactionRepository)
	mockRankRepo := new(mocks.MockRankRepository)

	factionService := service.NewFactionService(
		mockFactionRepo,
		mockRankRepo,
		nil, nil, nil,
	)

	t.Run("Owner Can Delete - Success", func(t *testing.T) {
		ctx := context.Background()
		factionID := uuid.New()
		ownerID := uuid.New()

		existingFaction := &models.Faction{
			ID:      factionID,
			OwnerID: ownerID,
		}

		mockFactionRepo.On("FindByID", ctx, factionID).Return(existingFaction, nil).Once()
		mockFactionRepo.On("Delete", ctx, factionID).Return(nil).Once()

		err := factionService.DeleteFaction(ctx, factionID, ownerID)
		assert.NoError(t, err)

		mockFactionRepo.AssertExpectations(t)
	})

	t.Run("Non-Owner Cannot Delete - Unauthorized", func(t *testing.T) {
		ctx := context.Background()
		factionID := uuid.New()
		ownerID := uuid.New()
		nonOwnerID := uuid.New()

		existingFaction := &models.Faction{
			ID:      factionID,
			OwnerID: ownerID,
		}

		mockFactionRepo.On("FindByID", ctx, factionID).Return(existingFaction, nil).Once()

		err := factionService.DeleteFaction(ctx, factionID, nonOwnerID)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unauthorized")

		mockFactionRepo.AssertExpectations(t)
	})

	t.Run("Faction Not Found", func(t *testing.T) {
		ctx := context.Background()
		factionID := uuid.New()
		ownerID := uuid.New()

		mockFactionRepo.On("FindByID", ctx, factionID).Return(nil, nil).Once()

		err := factionService.DeleteFaction(ctx, factionID, ownerID)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "not found")

		mockFactionRepo.AssertExpectations(t)
	})
}
