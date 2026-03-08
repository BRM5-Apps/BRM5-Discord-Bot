package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/faction-hub/api/internal/models"
	"github.com/faction-hub/api/internal/repository"
	"github.com/faction-hub/api/internal/service"
	"github.com/faction-hub/api/tests/mocks"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestPointsService_AwardPoints(t *testing.T) {
	mockPointsRepo := new(mocks.MockPointsRepository)
	mockMemberRepo := new(mocks.MockPointsMemberRepository)

	pointsService := service.NewPointsService(mockPointsRepo, mockMemberRepo)

	t.Run("Award Points to Existing Record", func(t *testing.T) {
		ctx := context.Background()
		factionUserID := uuid.New()
		amount := 50
		reason := "Event attendance"
		source := "event"

		existingPoints := &models.UserPoints{
			ID:            uuid.New(),
			FactionUserID: factionUserID,
			MonthlyPoints: 100,
			WeeklyPoints:  50,
			TotalPoints:   500,
		}

		mockPointsRepo.On("GetUserPoints", ctx, factionUserID).Return(existingPoints, nil).Once()
		mockPointsRepo.On("UpsertUserPoints", ctx, mock.MatchedBy(func(p *models.UserPoints) bool {
			return p.MonthlyPoints == 150 && p.WeeklyPoints == 100 && p.TotalPoints == 550
		})).Return(existingPoints, nil).Once()
		mockPointsRepo.On("CreateTransaction", ctx, mock.MatchedBy(func(t *models.PointTransaction) bool {
			return t.FactionUserID == factionUserID && t.Amount == amount && t.Reason == reason
		})).Return(&models.PointTransaction{}, nil).Once()

		err := pointsService.AwardPoints(ctx, factionUserID, amount, reason, source, nil)
		assert.NoError(t, err)

		mockPointsRepo.AssertExpectations(t)
	})

	t.Run("Award Points - Create New Record", func(t *testing.T) {
		ctx := context.Background()
		factionUserID := uuid.New()
		amount := 30
		reason := "First event"
		source := "event"

		mockPointsRepo.On("GetUserPoints", ctx, factionUserID).Return(nil, nil).Once()
		mockPointsRepo.On("UpsertUserPoints", ctx, mock.MatchedBy(func(p *models.UserPoints) bool {
			return p.FactionUserID == factionUserID && p.MonthlyPoints == amount
		})).Return(&models.UserPoints{}, nil).Once()
		mockPointsRepo.On("CreateTransaction", ctx, mock.MatchedBy(func(t *models.PointTransaction) bool {
			return t.Amount == amount && t.Reason == reason
		})).Return(&models.PointTransaction{}, nil).Once()

		err := pointsService.AwardPoints(ctx, factionUserID, amount, reason, source, nil)
		assert.NoError(t, err)

		mockPointsRepo.AssertExpectations(t)
	})

	t.Run("Award Points - Invalid Amount", func(t *testing.T) {
		ctx := context.Background()
		factionUserID := uuid.New()

		err := pointsService.AwardPoints(ctx, factionUserID, -10, "Invalid", "manual", nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "positive")
	})
}

func TestPointsService_DeductPoints(t *testing.T) {
	mockPointsRepo := new(mocks.MockPointsRepository)
	mockMemberRepo := new(mocks.MockPointsMemberRepository)

	pointsService := service.NewPointsService(mockPointsRepo, mockMemberRepo)

	t.Run("Deduct Points Successfully", func(t *testing.T) {
		ctx := context.Background()
		factionUserID := uuid.New()
		deduction := 20
		reason := "Missed event"

		existingPoints := &models.UserPoints{
			ID:            uuid.New(),
			FactionUserID: factionUserID,
			MonthlyPoints: 100,
			WeeklyPoints:  50,
			TotalPoints:   500,
		}

		mockPointsRepo.On("GetUserPoints", ctx, factionUserID).Return(existingPoints, nil).Once()
		mockPointsRepo.On("UpsertUserPoints", ctx, mock.MatchedBy(func(p *models.UserPoints) bool {
			return p.MonthlyPoints == 80 && p.WeeklyPoints == 30 && p.TotalPoints == 480
		})).Return(existingPoints, nil).Once()
		mockPointsRepo.On("CreateTransaction", ctx, mock.MatchedBy(func(t *models.PointTransaction) bool {
			return t.Amount == -deduction && t.Reason == reason
		})).Return(&models.PointTransaction{}, nil).Once()

		err := pointsService.DeductPoints(ctx, factionUserID, deduction, reason)
		assert.NoError(t, err)

		mockPointsRepo.AssertExpectations(t)
	})

	t.Run("Deduct Points - Invalid Amount", func(t *testing.T) {
		ctx := context.Background()
		factionUserID := uuid.New()

		err := pointsService.DeductPoints(ctx, factionUserID, -5, "Penalty")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "positive")
	})
}

func TestPointsService_CheckPromotionEligibility(t *testing.T) {
	mockPointsRepo := new(mocks.MockPointsRepository)
	mockMemberRepo := new(mocks.MockPointsMemberRepository)

	pointsService := service.NewPointsService(mockPointsRepo, mockMemberRepo)

	t.Run("User Meets Threshold - Eligible", func(t *testing.T) {
		ctx := context.Background()
		factionUserID := uuid.New()
		rankID := uuid.New()

		member := &models.FactionUser{
			ID:     factionUserID,
			RankID: &rankID,
		}

		threshold := &models.PromotionThreshold{
			ID:             uuid.New(),
			RankID:         rankID,
			RequiredPoints: 300,
		}

		userPoints := &models.UserPoints{
			ID:            uuid.New(),
			FactionUserID: factionUserID,
			TotalPoints:   500,
		}

		flag := &models.PromotionFlag{
			ID:            uuid.New(),
			FactionUserID: factionUserID,
			RankID:        rankID,
			Status:        "pending",
		}

		mockMemberRepo.On("GetFactionUserByID", ctx, factionUserID).Return(member, nil).Once()
		mockPointsRepo.On("GetPromotionThresholds", ctx, rankID).Return(threshold, nil).Once()
		mockPointsRepo.On("GetUserPoints", ctx, factionUserID).Return(userPoints, nil).Once()
		mockPointsRepo.On("CreatePromotionFlag", ctx, mock.AnythingOfType("*models.PromotionFlag")).Return(flag, nil).Once()

		result, err := pointsService.CheckPromotionEligibility(ctx, factionUserID)
		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, "pending", result.Status)

		mockMemberRepo.AssertExpectations(t)
		mockPointsRepo.AssertExpectations(t)
	})

	t.Run("User Below Threshold - Not Eligible", func(t *testing.T) {
		ctx := context.Background()
		factionUserID := uuid.New()
		rankID := uuid.New()

		member := &models.FactionUser{
			ID:     factionUserID,
			RankID: &rankID,
		}

		threshold := &models.PromotionThreshold{
			ID:             uuid.New(),
			RankID:         rankID,
			RequiredPoints: 300,
		}

		userPoints := &models.UserPoints{
			ID:            uuid.New(),
			FactionUserID: factionUserID,
			TotalPoints:   200, // Below 300 threshold
		}

		mockMemberRepo.On("GetFactionUserByID", ctx, factionUserID).Return(member, nil).Once()
		mockPointsRepo.On("GetPromotionThresholds", ctx, rankID).Return(threshold, nil).Once()
		mockPointsRepo.On("GetUserPoints", ctx, factionUserID).Return(userPoints, nil).Once()

		result, err := pointsService.CheckPromotionEligibility(ctx, factionUserID)
		assert.Error(t, err)
		assert.Nil(t, result)

		mockMemberRepo.AssertExpectations(t)
		mockPointsRepo.AssertExpectations(t)
	})

	t.Run("No Threshold Found", func(t *testing.T) {
		ctx := context.Background()
		factionUserID := uuid.New()
		rankID := uuid.New()

		member := &models.FactionUser{
			ID:     factionUserID,
			RankID: &rankID,
		}

		mockMemberRepo.On("GetFactionUserByID", ctx, factionUserID).Return(member, nil).Once()
		mockPointsRepo.On("GetPromotionThresholds", ctx, rankID).Return(nil, nil).Once()

		result, err := pointsService.CheckPromotionEligibility(ctx, factionUserID)
		assert.Error(t, err)
		assert.Nil(t, result)

		mockMemberRepo.AssertExpectations(t)
		mockPointsRepo.AssertExpectations(t)
	})
}

func TestPointsService_ResetPeriodPoints(t *testing.T) {
	mockPointsRepo := new(mocks.MockPointsRepository)

	pointsService := service.NewPointsService(mockPointsRepo, nil)

	t.Run("Reset Weekly Points", func(t *testing.T) {
		ctx := context.Background()

		mockPointsRepo.On("ResetWeeklyPoints", ctx).Return(nil).Once()

		err := pointsService.ResetPeriodPoints(ctx, "weekly")
		assert.NoError(t, err)

		mockPointsRepo.AssertExpectations(t)
	})

	t.Run("Reset Monthly Points", func(t *testing.T) {
		ctx := context.Background()

		mockPointsRepo.On("ResetMonthlyPoints", ctx).Return(nil).Once()

		err := pointsService.ResetPeriodPoints(ctx, "monthly")
		assert.NoError(t, err)

		mockPointsRepo.AssertExpectations(t)
	})

	t.Run("Invalid Period Type", func(t *testing.T) {
		ctx := context.Background()

		err := pointsService.ResetPeriodPoints(ctx, "yearly")
		assert.Error(t, err)
	})
}

func TestPointsService_ProcessPromotionFlag(t *testing.T) {
	mockPointsRepo := new(mocks.MockPointsRepository)
	mockMemberRepo := new(mocks.MockPointsMemberRepository)

	pointsService := service.NewPointsService(mockPointsRepo, mockMemberRepo)

	t.Run("Process Promotion Flag - Approve", func(t *testing.T) {
		ctx := context.Background()
		flagID := uuid.New()
		reviewerID := uuid.New()
		approve := true

		flag := models.PromotionFlag{
			ID:            flagID,
			FactionUserID: uuid.New(),
			RankID:        uuid.New(),
			Status:        "pending",
			FlaggedAt:     time.Now(),
		}

		updatedFlag := &models.PromotionFlag{
			ID:            flagID,
			FactionUserID: flag.FactionUserID,
			RankID:        flag.RankID,
			Status:        "approved",
			ReviewedByID:  &reviewerID,
			ReviewedAt:    timePtr(time.Now()),
		}

		mockPointsRepo.On("ListPromotionFlags", ctx, uuid.Nil, "", 1, 1000).Return([]models.PromotionFlag{flag}, (*repository.Pagination)(nil), nil).Once()
		mockPointsRepo.On("UpdatePromotionFlag", ctx, mock.MatchedBy(func(f *models.PromotionFlag) bool {
			return f.ID == flagID && f.Status == "approved"
		})).Return(updatedFlag, nil).Once()

		result, err := pointsService.ProcessPromotionFlag(ctx, flagID, reviewerID, approve)
		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, "approved", result.Status)

		mockPointsRepo.AssertExpectations(t)
	})

	t.Run("Process Promotion Flag - Reject", func(t *testing.T) {
		ctx := context.Background()
		flagID := uuid.New()
		reviewerID := uuid.New()
		approve := false

		flag := models.PromotionFlag{
			ID:            flagID,
			FactionUserID: uuid.New(),
			RankID:        uuid.New(),
			Status:        "pending",
		}

		updatedFlag := &models.PromotionFlag{
			ID:            flagID,
			FactionUserID: flag.FactionUserID,
			RankID:        flag.RankID,
			Status:        "denied",
			ReviewedByID:  &reviewerID,
			ReviewedAt:    timePtr(time.Now()),
		}

		mockPointsRepo.On("ListPromotionFlags", ctx, uuid.Nil, "", 1, 1000).Return([]models.PromotionFlag{flag}, (*repository.Pagination)(nil), nil).Once()
		mockPointsRepo.On("UpdatePromotionFlag", ctx, mock.MatchedBy(func(f *models.PromotionFlag) bool {
			return f.ID == flagID && f.Status == "denied"
		})).Return(updatedFlag, nil).Once()

		result, err := pointsService.ProcessPromotionFlag(ctx, flagID, reviewerID, approve)
		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, "denied", result.Status)

		mockPointsRepo.AssertExpectations(t)
	})

	t.Run("Flag Not Found", func(t *testing.T) {
		ctx := context.Background()
		flagID := uuid.New()
		reviewerID := uuid.New()

		mockPointsRepo.On("ListPromotionFlags", ctx, uuid.Nil, "", 1, 1000).Return([]models.PromotionFlag{}, (*repository.Pagination)(nil), nil).Once()

		result, err := pointsService.ProcessPromotionFlag(ctx, flagID, reviewerID, true)
		assert.Error(t, err)
		assert.Nil(t, result)

		mockPointsRepo.AssertExpectations(t)
	})
}

// Helper function to create time pointers
func timePtr(t time.Time) *time.Time {
	return &t
}
