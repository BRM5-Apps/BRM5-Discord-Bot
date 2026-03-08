package service

import (
	"context"
	"fmt"
	"time"

	"github.com/faction-hub/api/internal/models"
	"github.com/faction-hub/api/internal/repository"
	"github.com/google/uuid"
)

// PointsService contains points and promotion business logic.
type PointsService interface {
	GetUserPoints(ctx context.Context, factionUserID uuid.UUID) (*models.UserPoints, error)
	AwardPoints(ctx context.Context, factionUserID uuid.UUID, amount int, reason, source string, referenceID *uuid.UUID) error
	DeductPoints(ctx context.Context, factionUserID uuid.UUID, amount int, reason string) error
	CheckPromotionEligibility(ctx context.Context, factionUserID uuid.UUID) (*models.PromotionFlag, error)
	ProcessPromotionFlag(ctx context.Context, flagID, reviewerID uuid.UUID, approved bool) (*models.PromotionFlag, error)
	ResetPeriodPoints(ctx context.Context, period string) error
	ResolveFactionUserID(ctx context.Context, factionID, userID uuid.UUID) (*uuid.UUID, error)
}

type PointsMemberRepository interface {
	GetFactionUserByID(ctx context.Context, id uuid.UUID) (*models.FactionUser, error)
	GetFactionUserByUserAndFaction(ctx context.Context, factionID, userID uuid.UUID) (*models.FactionUser, error)
}

type pointsService struct {
	pointsRepo  repository.PointsRepository
	memberRepo  PointsMemberRepository
}

func NewPointsService(pointsRepo repository.PointsRepository, memberRepo PointsMemberRepository) PointsService {
	return &pointsService{pointsRepo: pointsRepo, memberRepo: memberRepo}
}

func (s *pointsService) GetUserPoints(ctx context.Context, factionUserID uuid.UUID) (*models.UserPoints, error) {
	points, err := s.pointsRepo.GetUserPoints(ctx, factionUserID)
	if err != nil {
		return nil, Internal("POINTS_GET_FAILED", fmt.Sprintf("get points: %v", err))
	}
	if points == nil {
		return nil, NotFound("POINTS_NOT_FOUND", "user points not found")
	}
	return points, nil
}

func (s *pointsService) AwardPoints(ctx context.Context, factionUserID uuid.UUID, amount int, reason, source string, referenceID *uuid.UUID) error {
	if amount <= 0 {
		return BadRequest("POINTS_AMOUNT_INVALID", "award amount must be positive")
	}
	if reason == "" {
		return BadRequest("POINTS_REASON_REQUIRED", "reason is required")
	}

	points, err := s.pointsRepo.GetUserPoints(ctx, factionUserID)
	if err != nil {
		return Internal("POINTS_GET_FAILED", fmt.Sprintf("get points: %v", err))
	}
	if points == nil {
		points = &models.UserPoints{ID: uuid.New(), FactionUserID: factionUserID}
	}

	points.TotalPoints += amount
	points.WeeklyPoints += amount
	points.MonthlyPoints += amount
	if _, err := s.pointsRepo.UpsertUserPoints(ctx, points); err != nil {
		return Internal("POINTS_UPDATE_FAILED", fmt.Sprintf("update points: %v", err))
	}

	if _, err := s.pointsRepo.CreateTransaction(ctx, &models.PointTransaction{ID: uuid.New(), FactionUserID: factionUserID, Amount: amount, Reason: reason, Source: source, ReferenceID: referenceID}); err != nil {
		return Internal("POINTS_TRANSACTION_CREATE_FAILED", fmt.Sprintf("create transaction: %v", err))
	}
	return nil
}

func (s *pointsService) DeductPoints(ctx context.Context, factionUserID uuid.UUID, amount int, reason string) error {
	if amount <= 0 {
		return BadRequest("POINTS_AMOUNT_INVALID", "deduct amount must be positive")
	}
	if reason == "" {
		return BadRequest("POINTS_REASON_REQUIRED", "reason is required")
	}

	points, err := s.pointsRepo.GetUserPoints(ctx, factionUserID)
	if err != nil {
		return Internal("POINTS_GET_FAILED", fmt.Sprintf("get points: %v", err))
	}
	if points == nil {
		points = &models.UserPoints{ID: uuid.New(), FactionUserID: factionUserID}
	}

	points.TotalPoints -= amount
	points.WeeklyPoints -= amount
	points.MonthlyPoints -= amount
	if _, err := s.pointsRepo.UpsertUserPoints(ctx, points); err != nil {
		return Internal("POINTS_UPDATE_FAILED", fmt.Sprintf("update points: %v", err))
	}

	if _, err := s.pointsRepo.CreateTransaction(ctx, &models.PointTransaction{ID: uuid.New(), FactionUserID: factionUserID, Amount: -amount, Reason: reason, Source: "deduction"}); err != nil {
		return Internal("POINTS_TRANSACTION_CREATE_FAILED", fmt.Sprintf("create transaction: %v", err))
	}
	return nil
}

func (s *pointsService) CheckPromotionEligibility(ctx context.Context, factionUserID uuid.UUID) (*models.PromotionFlag, error) {
	if s.memberRepo == nil {
		return nil, Internal("POINTS_MEMBER_REPO_MISSING", "member repository not configured")
	}

	member, err := s.memberRepo.GetFactionUserByID(ctx, factionUserID)
	if err != nil {
		return nil, Internal("POINTS_MEMBER_GET_FAILED", fmt.Sprintf("get faction member: %v", err))
	}
	if member == nil || member.RankID == nil {
		return nil, NotFound("POINTS_MEMBER_NOT_FOUND", "faction membership not found")
	}

	threshold, err := s.pointsRepo.GetPromotionThresholds(ctx, *member.RankID)
	if err != nil {
		return nil, Internal("POINTS_THRESHOLD_GET_FAILED", fmt.Sprintf("get promotion threshold: %v", err))
	}
	if threshold == nil {
		return nil, NotFound("POINTS_THRESHOLD_NOT_FOUND", "promotion threshold not found")
	}

	points, err := s.pointsRepo.GetUserPoints(ctx, factionUserID)
	if err != nil {
		return nil, Internal("POINTS_GET_FAILED", fmt.Sprintf("get user points: %v", err))
	}
	if points == nil || points.TotalPoints < threshold.RequiredPoints {
		return nil, BadRequest("POINTS_INSUFFICIENT", "user has not met promotion threshold")
	}

	flag, err := s.pointsRepo.CreatePromotionFlag(ctx, &models.PromotionFlag{ID: uuid.New(), FactionUserID: factionUserID, RankID: threshold.RankID, Status: "pending", FlaggedAt: time.Now()})
	if err != nil {
		return nil, Internal("POINTS_FLAG_CREATE_FAILED", fmt.Sprintf("create promotion flag: %v", err))
	}
	return flag, nil
}

func (s *pointsService) ProcessPromotionFlag(ctx context.Context, flagID, reviewerID uuid.UUID, approved bool) (*models.PromotionFlag, error) {
	flags, _, err := s.pointsRepo.ListPromotionFlags(ctx, uuid.Nil, "", 1, 1000)
	if err != nil {
		return nil, Internal("POINTS_FLAG_LIST_FAILED", fmt.Sprintf("list promotion flags: %v", err))
	}

	for i := range flags {
		if flags[i].ID == flagID {
			if approved {
				flags[i].Status = "approved"
			} else {
				flags[i].Status = "denied"
			}
			flags[i].ReviewedByID = &reviewerID
			now := time.Now()
			flags[i].ReviewedAt = &now

			updated, updateErr := s.pointsRepo.UpdatePromotionFlag(ctx, &flags[i])
			if updateErr != nil {
				return nil, Internal("POINTS_FLAG_UPDATE_FAILED", fmt.Sprintf("update promotion flag: %v", updateErr))
			}
			return updated, nil
		}
	}

	return nil, NotFound("POINTS_FLAG_NOT_FOUND", "promotion flag not found")
}

func (s *pointsService) ResetPeriodPoints(ctx context.Context, period string) error {
	switch period {
	case "weekly":
		if err := s.pointsRepo.ResetWeeklyPoints(ctx); err != nil {
			return Internal("POINTS_WEEKLY_RESET_FAILED", fmt.Sprintf("reset weekly points: %v", err))
		}
	case "monthly":
		if err := s.pointsRepo.ResetMonthlyPoints(ctx); err != nil {
			return Internal("POINTS_MONTHLY_RESET_FAILED", fmt.Sprintf("reset monthly points: %v", err))
		}
	default:
		return BadRequest("POINTS_PERIOD_INVALID", "period must be weekly or monthly")
	}
	return nil
}

func (s *pointsService) ResolveFactionUserID(ctx context.Context, factionID, userID uuid.UUID) (*uuid.UUID, error) {
	if s.memberRepo == nil {
		return nil, Internal("POINTS_MEMBER_REPO_MISSING", "member repository not configured")
	}
	member, err := s.memberRepo.GetFactionUserByUserAndFaction(ctx, factionID, userID)
	if err != nil {
		return nil, Internal("POINTS_MEMBER_RESOLVE_FAILED", fmt.Sprintf("resolve faction user id: %v", err))
	}
	if member == nil {
		return nil, nil
	}
	id := member.ID
	return &id, nil
}
