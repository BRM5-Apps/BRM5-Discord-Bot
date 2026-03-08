package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/faction-hub/api/internal/models"
	"github.com/faction-hub/api/internal/service"
	"github.com/faction-hub/api/tests/mocks"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestRankService_PromoteUser(t *testing.T) {
	mockRankRepo := new(mocks.MockRankRepository)
	mockMemberRepo := new(mocks.MockRankMembershipRepository)
	mockHistoryRepo := new(mocks.MockRankHistoryRepository)

	rankService := service.NewRankService(mockRankRepo, mockMemberRepo, mockHistoryRepo)

	t.Run("Successful Promotion", func(t *testing.T) {
		ctx := context.Background()
		factionID := uuid.New()
		targetUserID := uuid.New()
		promoterUserID := uuid.New()

		// Current rank: Level 1
		currentRankID := uuid.New()
		currentRank := &models.Rank{
			ID:        currentRankID,
			FactionID: &factionID,
			Name:      "Member",
			Level:     1,
		}

		// Next rank: Level 2
		nextRankID := uuid.New()
		nextRank := &models.Rank{
			ID:        nextRankID,
			FactionID: &factionID,
			Name:      "Officer",
			Level:     2,
		}

		// Promoter rank: Level 3 (can promote to level 2)
		promoterRankID := uuid.New()
		promoterRank := &models.Rank{
			ID:        promoterRankID,
			FactionID: &factionID,
			Name:      "Leader",
			Level:     3,
		}

		targetMember := &models.FactionUser{
			ID:        uuid.New(),
			FactionID: factionID,
			UserID:    targetUserID,
			RankID:    &currentRankID,
			IsActive:  true,
		}

		promoterMember := &models.FactionUser{
			ID:        uuid.New(),
			FactionID: factionID,
			UserID:    promoterUserID,
			RankID:    &promoterRankID,
			IsActive:  true,
		}

		// Setup mocks
		mockMemberRepo.On("FindFactionUser", ctx, factionID, targetUserID).Return(targetMember, nil).Once()
		mockMemberRepo.On("FindFactionUser", ctx, factionID, promoterUserID).Return(promoterMember, nil).Once()
		mockRankRepo.On("FindByID", ctx, currentRankID).Return(currentRank, nil).Once()
		mockRankRepo.On("FindByID", ctx, promoterRankID).Return(promoterRank, nil).Once()
		mockHistoryRepo.On("GetPromoLock", ctx, targetMember.ID).Return(nil, nil).Once()
		mockRankRepo.On("ListByFactionID", ctx, factionID).Return([]models.Rank{*currentRank, *nextRank, *promoterRank}, nil).Once()
		mockMemberRepo.On("UpdateFactionUser", ctx, mock.MatchedBy(func(m *models.FactionUser) bool {
			return m.ID == targetMember.ID && m.RankID != nil && *m.RankID == nextRankID
		})).Return(nil).Once()
		mockHistoryRepo.On("CreateRankHistory", ctx, mock.AnythingOfType("*models.RankHistory")).Return(nil).Once()

		err := rankService.PromoteUser(ctx, factionID, targetUserID, promoterUserID)
		assert.NoError(t, err)

		mockMemberRepo.AssertExpectations(t)
		mockRankRepo.AssertExpectations(t)
		mockHistoryRepo.AssertExpectations(t)
	})

	t.Run("Promotion Locked - Too Recent", func(t *testing.T) {
		ctx := context.Background()
		factionID := uuid.New()
		targetUserID := uuid.New()
		promoterUserID := uuid.New()

		currentRankID := uuid.New()
		promoterRankID := uuid.New()

		targetMember := &models.FactionUser{
			ID:        uuid.New(),
			FactionID: factionID,
			UserID:    targetUserID,
			RankID:    &currentRankID,
		}

		promoterMember := &models.FactionUser{
			ID:        uuid.New(),
			FactionID: factionID,
			UserID:    promoterUserID,
			RankID:    &promoterRankID,
		}

		currentRank := &models.Rank{
			ID:    currentRankID,
			Level: 1,
		}

		promoterRank := &models.Rank{
			ID:    promoterRankID,
			Level: 3,
		}

		// Promo lock active (promoted less than 7 days ago)
		expiresAt := time.Now().Add(5 * 24 * time.Hour)
		promoLock := &models.PromoLock{
			ID:            uuid.New(),
			FactionUserID: targetMember.ID,
			ExpiresAt:     &expiresAt, // 5 days remaining
		}

		mockMemberRepo.On("FindFactionUser", ctx, factionID, targetUserID).Return(targetMember, nil).Once()
		mockMemberRepo.On("FindFactionUser", ctx, factionID, promoterUserID).Return(promoterMember, nil).Once()
		mockRankRepo.On("FindByID", ctx, currentRankID).Return(currentRank, nil).Once()
		mockRankRepo.On("FindByID", ctx, promoterRankID).Return(promoterRank, nil).Once()
		mockHistoryRepo.On("GetPromoLock", ctx, targetMember.ID).Return(promoLock, nil).Once()

		err := rankService.PromoteUser(ctx, factionID, targetUserID, promoterUserID)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "promotion locked")

		mockMemberRepo.AssertExpectations(t)
		mockHistoryRepo.AssertExpectations(t)
	})

	t.Run("Promoter Insufficient Rank", func(t *testing.T) {
		ctx := context.Background()
		factionID := uuid.New()
		targetUserID := uuid.New()
		promoterUserID := uuid.New()

		currentRankID := uuid.New()
		promoterRankID := uuid.New()

		targetMember := &models.FactionUser{
			ID:        uuid.New(),
			FactionID: factionID,
			UserID:    targetUserID,
			RankID:    &currentRankID,
		}

		promoterMember := &models.FactionUser{
			ID:        uuid.New(),
			FactionID: factionID,
			UserID:    promoterUserID,
			RankID:    &promoterRankID,
		}

		currentRank := &models.Rank{
			ID:    currentRankID,
			Level: 1,
		}

		// Promoter rank is only level 2 (same as next rank level)
		promoterRank := &models.Rank{
			ID:    promoterRankID,
			Level: 2,
		}

		nextRank := &models.Rank{
			ID:    uuid.New(),
			Level: 2,
		}

		mockMemberRepo.On("FindFactionUser", ctx, factionID, targetUserID).Return(targetMember, nil).Once()
		mockMemberRepo.On("FindFactionUser", ctx, factionID, promoterUserID).Return(promoterMember, nil).Once()
		mockRankRepo.On("FindByID", ctx, currentRankID).Return(currentRank, nil).Once()
		mockRankRepo.On("FindByID", ctx, promoterRankID).Return(promoterRank, nil).Once()
		mockHistoryRepo.On("GetPromoLock", ctx, targetMember.ID).Return(nil, nil).Once()
		mockRankRepo.On("ListByFactionID", ctx, factionID).Return([]models.Rank{*currentRank, *nextRank, *promoterRank}, nil).Once()

		err := rankService.PromoteUser(ctx, factionID, targetUserID, promoterUserID)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "insufficient rank")

		mockMemberRepo.AssertExpectations(t)
		mockRankRepo.AssertExpectations(t)
	})
}

func TestRankService_DemoteUser(t *testing.T) {
	mockRankRepo := new(mocks.MockRankRepository)
	mockMemberRepo := new(mocks.MockRankMembershipRepository)
	mockHistoryRepo := new(mocks.MockRankHistoryRepository)

	rankService := service.NewRankService(mockRankRepo, mockMemberRepo, mockHistoryRepo)

	t.Run("Successful Demotion", func(t *testing.T) {
		ctx := context.Background()
		factionID := uuid.New()
		targetUserID := uuid.New()
		demoterUserID := uuid.New()

		// Current rank: Level 2
		currentRankID := uuid.New()
		currentRank := &models.Rank{
			ID:        currentRankID,
			FactionID: &factionID,
			Name:      "Officer",
			Level:     2,
		}

		// Previous rank: Level 1
		prevRankID := uuid.New()
		prevRank := &models.Rank{
			ID:        prevRankID,
			FactionID: &factionID,
			Name:      "Member",
			Level:     1,
		}

		// Demoter rank: Level 3 (can demote from level 2)
		demoterRankID := uuid.New()
		demoterRank := &models.Rank{
			ID:        demoterRankID,
			FactionID: &factionID,
			Name:      "Leader",
			Level:     3,
		}

		targetMember := &models.FactionUser{
			ID:        uuid.New(),
			FactionID: factionID,
			UserID:    targetUserID,
			RankID:    &currentRankID,
		}

		demoterMember := &models.FactionUser{
			ID:        uuid.New(),
			FactionID: factionID,
			UserID:    demoterUserID,
			RankID:    &demoterRankID,
		}

		mockMemberRepo.On("FindFactionUser", ctx, factionID, targetUserID).Return(targetMember, nil).Once()
		mockMemberRepo.On("FindFactionUser", ctx, factionID, demoterUserID).Return(demoterMember, nil).Once()
		mockRankRepo.On("FindByID", ctx, currentRankID).Return(currentRank, nil).Once()
		mockRankRepo.On("FindByID", ctx, demoterRankID).Return(demoterRank, nil).Once()
		mockRankRepo.On("ListByFactionID", ctx, factionID).Return([]models.Rank{*prevRank, *currentRank, *demoterRank}, nil).Once()
		mockMemberRepo.On("UpdateFactionUser", ctx, mock.MatchedBy(func(m *models.FactionUser) bool {
			return m.ID == targetMember.ID && m.RankID != nil && *m.RankID == prevRankID
		})).Return(nil).Once()
		mockHistoryRepo.On("CreateRankHistory", ctx, mock.AnythingOfType("*models.RankHistory")).Return(nil).Once()

		err := rankService.DemoteUser(ctx, factionID, targetUserID, demoterUserID)
		assert.NoError(t, err)

		mockMemberRepo.AssertExpectations(t)
		mockRankRepo.AssertExpectations(t)
		mockHistoryRepo.AssertExpectations(t)
	})

	t.Run("Already Lowest Rank", func(t *testing.T) {
		ctx := context.Background()
		factionID := uuid.New()
		targetUserID := uuid.New()
		demoterUserID := uuid.New()

		// Already at level 0 (lowest rank)
		currentRankID := uuid.New()
		currentRank := &models.Rank{
			ID:        currentRankID,
			FactionID: &factionID,
			Level:     0,
		}

		demoterRankID := uuid.New()
		demoterRank := &models.Rank{
			ID:        demoterRankID,
			FactionID: &factionID,
			Level:     3,
		}

		targetMember := &models.FactionUser{
			ID:        uuid.New(),
			FactionID: factionID,
			UserID:    targetUserID,
			RankID:    &currentRankID,
		}

		demoterMember := &models.FactionUser{
			ID:        uuid.New(),
			FactionID: factionID,
			UserID:    demoterUserID,
			RankID:    &demoterRankID,
		}

		mockMemberRepo.On("FindFactionUser", ctx, factionID, targetUserID).Return(targetMember, nil).Once()
		mockMemberRepo.On("FindFactionUser", ctx, factionID, demoterUserID).Return(demoterMember, nil).Once()
		mockRankRepo.On("FindByID", ctx, currentRankID).Return(currentRank, nil).Once()
		mockRankRepo.On("FindByID", ctx, demoterRankID).Return(demoterRank, nil).Once()
		mockRankRepo.On("ListByFactionID", ctx, factionID).Return([]models.Rank{*currentRank, *demoterRank}, nil).Once()

		err := rankService.DemoteUser(ctx, factionID, targetUserID, demoterUserID)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "already at lowest rank")

		mockMemberRepo.AssertExpectations(t)
		mockRankRepo.AssertExpectations(t)
	})
}

func TestRankService_CreateRank(t *testing.T) {
	mockRankRepo := new(mocks.MockRankRepository)

	rankService := service.NewRankService(mockRankRepo, nil, nil)

	t.Run("Create Rank with Permissions", func(t *testing.T) {
		ctx := context.Background()
		factionID := uuid.New()
		name := "Custom Rank"
		level := 5
		permissionIDs := []uuid.UUID{uuid.New(), uuid.New()}

		mockRankRepo.On("Create", ctx, mock.MatchedBy(func(r *models.Rank) bool {
			return r.Name == name && r.Level == level && *r.FactionID == factionID
		})).Return(&models.Rank{
			ID:        uuid.New(),
			FactionID: &factionID,
			Name:      name,
			Level:     level,
		}, nil).Once()

		mockRankRepo.On("SetPermissions", ctx, mock.AnythingOfType("uuid.UUID"), permissionIDs).Return(nil).Once()

		rank, err := rankService.CreateRank(ctx, factionID, name, level, permissionIDs)
		assert.NoError(t, err)
		assert.NotNil(t, rank)
		assert.Equal(t, name, rank.Name)
		assert.Equal(t, level, rank.Level)

		mockRankRepo.AssertExpectations(t)
	})

	t.Run("Invalid Rank Name - Empty", func(t *testing.T) {
		ctx := context.Background()
		factionID := uuid.New()

		rank, err := rankService.CreateRank(ctx, factionID, "", 1, nil)
		assert.Error(t, err)
		assert.Nil(t, rank)
	})
}

func TestRankService_UpdateRank(t *testing.T) {
	mockRankRepo := new(mocks.MockRankRepository)

	rankService := service.NewRankService(mockRankRepo, nil, nil)

	t.Run("Update Rank Name", func(t *testing.T) {
		ctx := context.Background()
		rankID := uuid.New()
		factionID := uuid.New()
		newName := "Updated Rank Name"

		existingRank := &models.Rank{
			ID:        rankID,
			FactionID: &factionID,
			Name:      "Old Name",
			Level:     2,
		}

		mockRankRepo.On("FindByID", ctx, rankID).Return(existingRank, nil).Once()
		mockRankRepo.On("Update", ctx, mock.MatchedBy(func(r *models.Rank) bool {
			return r.ID == rankID && r.Name == newName
		})).Return(&models.Rank{
			ID:        rankID,
			FactionID: &factionID,
			Name:      newName,
			Level:     2,
		}, nil).Once()

		updates := service.RankUpdateInput{
			Name: &newName,
		}

		rank, err := rankService.UpdateRank(ctx, rankID, updates)
		assert.NoError(t, err)
		assert.NotNil(t, rank)
		assert.Equal(t, newName, rank.Name)

		mockRankRepo.AssertExpectations(t)
	})

	t.Run("Update Rank Level", func(t *testing.T) {
		ctx := context.Background()
		rankID := uuid.New()
		factionID := uuid.New()
		newLevel := 5

		existingRank := &models.Rank{
			ID:        rankID,
			FactionID: &factionID,
			Name:      "Rank Name",
			Level:     2,
		}

		mockRankRepo.On("FindByID", ctx, rankID).Return(existingRank, nil).Once()
		mockRankRepo.On("Update", ctx, mock.MatchedBy(func(r *models.Rank) bool {
			return r.ID == rankID && r.Level == newLevel
		})).Return(&models.Rank{
			ID:        rankID,
			FactionID: &factionID,
			Name:      "Rank Name",
			Level:     newLevel,
		}, nil).Once()

		updates := service.RankUpdateInput{
			Level: &newLevel,
		}

		rank, err := rankService.UpdateRank(ctx, rankID, updates)
		assert.NoError(t, err)
		assert.NotNil(t, rank)
		assert.Equal(t, newLevel, rank.Level)

		mockRankRepo.AssertExpectations(t)
	})
}

func TestRankService_DeleteRank(t *testing.T) {
	mockRankRepo := new(mocks.MockRankRepository)
	mockMemberRepo := new(mocks.MockRankMembershipRepository)

	rankService := service.NewRankService(mockRankRepo, mockMemberRepo, nil)

	t.Run("Delete Unused Rank", func(t *testing.T) {
		ctx := context.Background()
		rankID := uuid.New()
		factionID := uuid.New()

		rank := &models.Rank{
			ID:        rankID,
			FactionID: &factionID,
			Name:      "Unused Rank",
		}

		mockRankRepo.On("FindByID", ctx, rankID).Return(rank, nil).Once()
		mockMemberRepo.On("ListFactionUsersByRank", ctx, factionID, rankID).Return([]models.FactionUser{}, nil).Once()
		mockRankRepo.On("Delete", ctx, rankID).Return(nil).Once()

		err := rankService.DeleteRank(ctx, rankID)
		assert.NoError(t, err)

		mockRankRepo.AssertExpectations(t)
		mockMemberRepo.AssertExpectations(t)
	})

	t.Run("Cannot Delete Rank In Use", func(t *testing.T) {
		ctx := context.Background()
		rankID := uuid.New()
		factionID := uuid.New()

		rank := &models.Rank{
			ID:        rankID,
			FactionID: &factionID,
			Name:      "Active Rank",
		}

		// Rank has members
		members := []models.FactionUser{
			{ID: uuid.New(), RankID: &rankID},
			{ID: uuid.New(), RankID: &rankID},
		}

		mockRankRepo.On("FindByID", ctx, rankID).Return(rank, nil).Once()
		mockMemberRepo.On("ListFactionUsersByRank", ctx, factionID, rankID).Return(members, nil).Once()

		err := rankService.DeleteRank(ctx, rankID)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "rank is in use")

		mockRankRepo.AssertExpectations(t)
		mockMemberRepo.AssertExpectations(t)
	})
}
