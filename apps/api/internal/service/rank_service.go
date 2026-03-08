package service

import (
	"context"
	"fmt"

	"github.com/faction-hub/api/internal/models"
	"github.com/faction-hub/api/internal/repository"
	"github.com/google/uuid"
)

type RankMembershipRepository interface {
	FindFactionUser(ctx context.Context, factionID, userID uuid.UUID) (*models.FactionUser, error)
	UpdateFactionUser(ctx context.Context, member *models.FactionUser) error
	ListFactionUsersByRank(ctx context.Context, factionID, rankID uuid.UUID) ([]models.FactionUser, error)
}

type RankHistoryRepository interface {
	CreateRankHistory(ctx context.Context, history *models.RankHistory) error
	GetPromoLock(ctx context.Context, factionUserID uuid.UUID) (*models.PromoLock, error)
}

type RankUpdateInput struct {
	Name      *string
	Level     *int
	Color     *string
	IconURL   *string
	IsDefault *bool
}

// RankService contains rank and promotion business logic.
type RankService interface {
	ListRanks(ctx context.Context, factionID uuid.UUID) ([]models.Rank, error)
	CreateRank(ctx context.Context, factionID uuid.UUID, name string, level int, permissionIDs []uuid.UUID) (*models.Rank, error)
	UpdateRank(ctx context.Context, rankID uuid.UUID, updates RankUpdateInput) (*models.Rank, error)
	DeleteRank(ctx context.Context, rankID uuid.UUID) error
	PromoteUser(ctx context.Context, factionID, targetUserID, promoterUserID uuid.UUID) error
	DemoteUser(ctx context.Context, factionID, targetUserID, demoterUserID uuid.UUID) error
	SetPermissions(ctx context.Context, rankID uuid.UUID, permissionIDs []uuid.UUID) (*models.Rank, error)
}

type rankService struct {
	rankRepo      repository.RankRepository
	memberRepo    RankMembershipRepository
	historyRepo   RankHistoryRepository
}

func NewRankService(rankRepo repository.RankRepository, memberRepo RankMembershipRepository, historyRepo RankHistoryRepository) RankService {
	return &rankService{rankRepo: rankRepo, memberRepo: memberRepo, historyRepo: historyRepo}
}

func (s *rankService) ListRanks(ctx context.Context, factionID uuid.UUID) ([]models.Rank, error) {
	ranks, err := s.rankRepo.ListByFactionID(ctx, factionID)
	if err != nil {
		return nil, Internal("RANK_LIST_FAILED", fmt.Sprintf("list ranks: %v", err))
	}
	return ranks, nil
}

func (s *rankService) CreateRank(ctx context.Context, factionID uuid.UUID, name string, level int, permissionIDs []uuid.UUID) (*models.Rank, error) {
	if name == "" {
		return nil, BadRequest("RANK_NAME_REQUIRED", "rank name is required")
	}

	ranks, err := s.rankRepo.ListByFactionID(ctx, factionID)
	if err != nil {
		return nil, Internal("RANK_LIST_FAILED", fmt.Sprintf("list ranks: %v", err))
	}
	for i := range ranks {
		if ranks[i].Level == level {
			return nil, BadRequest("RANK_LEVEL_CONFLICT", "rank level already exists")
		}
	}

	rank, err := s.rankRepo.Create(ctx, &models.Rank{ID: uuid.New(), FactionID: &factionID, Name: name, Level: level})
	if err != nil {
		return nil, Internal("RANK_CREATE_FAILED", fmt.Sprintf("create rank: %v", err))
	}

	if _, err = s.SetPermissions(ctx, rank.ID, permissionIDs); err != nil {
		return nil, err
	}

	return rank, nil
}

func (s *rankService) UpdateRank(ctx context.Context, rankID uuid.UUID, updates RankUpdateInput) (*models.Rank, error) {
	rank, err := s.rankRepo.FindByID(ctx, rankID)
	if err != nil {
		return nil, Internal("RANK_GET_FAILED", fmt.Sprintf("get rank: %v", err))
	}
	if rank == nil {
		return nil, NotFound("RANK_NOT_FOUND", "rank not found")
	}

	if updates.Level != nil {
		if rank.FactionID != nil {
			ranks, listErr := s.rankRepo.ListByFactionID(ctx, *rank.FactionID)
			if listErr != nil {
				return nil, Internal("RANK_LIST_FAILED", fmt.Sprintf("list ranks: %v", listErr))
			}
			for i := range ranks {
				if ranks[i].ID != rank.ID && ranks[i].Level == *updates.Level {
					return nil, BadRequest("RANK_LEVEL_CONFLICT", "rank level already exists")
				}
			}
		}
		rank.Level = *updates.Level
	}
	if updates.Name != nil && *updates.Name != "" {
		rank.Name = *updates.Name
	}
	if updates.Color != nil {
		rank.Color = *updates.Color
	}
	if updates.IconURL != nil {
		rank.IconURL = *updates.IconURL
	}
	if updates.IsDefault != nil {
		rank.IsDefault = *updates.IsDefault
	}

	updated, err := s.rankRepo.Update(ctx, rank)
	if err != nil {
		return nil, Internal("RANK_UPDATE_FAILED", fmt.Sprintf("update rank: %v", err))
	}
	return updated, nil
}

func (s *rankService) DeleteRank(ctx context.Context, rankID uuid.UUID) error {
	rank, err := s.rankRepo.FindByID(ctx, rankID)
	if err != nil {
		return Internal("RANK_GET_FAILED", fmt.Sprintf("get rank: %v", err))
	}
	if rank == nil {
		return NotFound("RANK_NOT_FOUND", "rank not found")
	}
	if rank.FactionID == nil {
		return BadRequest("RANK_SCOPE_INVALID", "rank is not faction-scoped")
	}

	defaultRank, err := s.rankRepo.FindDefaultByFactionID(ctx, *rank.FactionID)
	if err != nil {
		return Internal("RANK_DEFAULT_GET_FAILED", fmt.Sprintf("get default rank: %v", err))
	}
	if defaultRank == nil {
		return BadRequest("RANK_DEFAULT_MISSING", "default rank not found")
	}

	if s.memberRepo != nil {
		members, listErr := s.memberRepo.ListFactionUsersByRank(ctx, *rank.FactionID, rank.ID)
		if listErr != nil {
			return Internal("RANK_MEMBER_LIST_FAILED", fmt.Sprintf("list members by rank: %v", listErr))
		}
		for i := range members {
			members[i].RankID = &defaultRank.ID
			if updateErr := s.memberRepo.UpdateFactionUser(ctx, &members[i]); updateErr != nil {
				return Internal("RANK_MEMBER_REASSIGN_FAILED", fmt.Sprintf("reassign member rank: %v", updateErr))
			}
		}
	}

	if err := s.rankRepo.Delete(ctx, rankID); err != nil {
		return Internal("RANK_DELETE_FAILED", fmt.Sprintf("delete rank: %v", err))
	}
	return nil
}

func (s *rankService) PromoteUser(ctx context.Context, factionID, targetUserID, promoterUserID uuid.UUID) error {
	return s.changeRankDirection(ctx, factionID, targetUserID, promoterUserID, true)
}

func (s *rankService) DemoteUser(ctx context.Context, factionID, targetUserID, demoterUserID uuid.UUID) error {
	return s.changeRankDirection(ctx, factionID, targetUserID, demoterUserID, false)
}

func (s *rankService) SetPermissions(ctx context.Context, rankID uuid.UUID, _ []uuid.UUID) (*models.Rank, error) {
	rank, err := s.rankRepo.GetWithPermissions(ctx, rankID)
	if err != nil {
		return nil, Internal("RANK_PERMISSION_GET_FAILED", fmt.Sprintf("get rank permissions: %v", err))
	}
	if rank == nil {
		return nil, NotFound("RANK_NOT_FOUND", "rank not found")
	}

	updated, err := s.rankRepo.Update(ctx, rank)
	if err != nil {
		return nil, Internal("RANK_PERMISSION_SET_FAILED", fmt.Sprintf("set permissions: %v", err))
	}
	return updated, nil
}

func (s *rankService) changeRankDirection(ctx context.Context, factionID, targetUserID, actorUserID uuid.UUID, promote bool) error {
	if s.memberRepo == nil {
		return Internal("RANK_MEMBER_REPO_MISSING", "membership repository is not configured")
	}

	targetMember, err := s.memberRepo.FindFactionUser(ctx, factionID, targetUserID)
	if err != nil {
		return Internal("RANK_TARGET_MEMBER_GET_FAILED", fmt.Sprintf("get target member: %v", err))
	}
	if targetMember == nil || targetMember.RankID == nil {
		return NotFound("RANK_TARGET_MEMBER_NOT_FOUND", "target member or rank not found")
	}

	actorMember, err := s.memberRepo.FindFactionUser(ctx, factionID, actorUserID)
	if err != nil {
		return Internal("RANK_ACTOR_MEMBER_GET_FAILED", fmt.Sprintf("get actor member: %v", err))
	}
	if actorMember == nil || actorMember.RankID == nil {
		return Forbidden("RANK_ACTOR_INVALID", "actor is not authorized")
	}

	targetRank, err := s.rankRepo.FindByID(ctx, *targetMember.RankID)
	if err != nil || targetRank == nil {
		return Internal("RANK_TARGET_GET_FAILED", "target rank not found")
	}
	actorRank, err := s.rankRepo.FindByID(ctx, *actorMember.RankID)
	if err != nil || actorRank == nil {
		return Internal("RANK_ACTOR_GET_FAILED", "actor rank not found")
	}

	if actorRank.Level <= targetRank.Level {
		return Forbidden("RANK_AUTHORITY_INSUFFICIENT", "actor rank must be higher than target")
	}

	if s.historyRepo != nil {
		lock, lockErr := s.historyRepo.GetPromoLock(ctx, targetMember.ID)
		if lockErr != nil {
			return Internal("RANK_PROMO_LOCK_FAILED", fmt.Sprintf("check promo lock: %v", lockErr))
		}
		if lock != nil {
			return Forbidden("RANK_PROMOTION_LOCKED", "target user has active promotion lock")
		}
	}

	nextLevel := targetRank.Level + 1
	if !promote {
		nextLevel = targetRank.Level - 1
	}
	factionRanks, listErr := s.rankRepo.ListByFactionID(ctx, factionID)
	if listErr != nil {
		return Internal("RANK_LIST_FAILED", fmt.Sprintf("list faction ranks: %v", listErr))
	}

	var nextRank *models.Rank
	for i := range factionRanks {
		if factionRanks[i].Level == nextLevel {
			nextRank = &factionRanks[i]
			break
		}
	}
	if nextRank == nil {
		return BadRequest("RANK_STEP_INVALID", "no adjacent rank available")
	}

	oldRankID := targetRank.ID
	targetMember.RankID = &nextRank.ID
	if err := s.memberRepo.UpdateFactionUser(ctx, targetMember); err != nil {
		return Internal("RANK_MEMBER_UPDATE_FAILED", fmt.Sprintf("update member rank: %v", err))
	}

	if s.historyRepo != nil {
		if err := s.historyRepo.CreateRankHistory(ctx, &models.RankHistory{ID: uuid.New(), FactionUserID: targetMember.ID, OldRankID: &oldRankID, NewRankID: &nextRank.ID, ChangedByID: actorUserID}); err != nil {
			return Internal("RANK_HISTORY_CREATE_FAILED", fmt.Sprintf("create rank history: %v", err))
		}
	}

	return nil
}
