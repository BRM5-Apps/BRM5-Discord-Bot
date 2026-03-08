package service

import (
	"context"
	"fmt"

	"github.com/faction-hub/api/internal/models"
	"github.com/google/uuid"
)

type WelcomeRepository interface {
	GetConfig(ctx context.Context, factionID uuid.UUID) (*models.WelcomeConfig, error)
	UpsertConfig(ctx context.Context, config *models.WelcomeConfig) (*models.WelcomeConfig, error)
}

type WelcomeMemberRepository interface {
	GetDefaultRank(ctx context.Context, factionID uuid.UUID) (*models.Rank, error)
	AssignRank(ctx context.Context, factionID, userID, rankID uuid.UUID) error
}

type WelcomeMessenger interface {
	SendWelcome(ctx context.Context, factionID, userID uuid.UUID, message string) error
}

// WelcomeService contains welcome-flow business logic.
type WelcomeService interface {
	GetConfig(ctx context.Context, factionID uuid.UUID) (*models.WelcomeConfig, error)
	UpdateConfig(ctx context.Context, config *models.WelcomeConfig) (*models.WelcomeConfig, error)
	ProcessNewMember(ctx context.Context, factionID, userID uuid.UUID) error
}

type welcomeService struct {
	welcomeRepo WelcomeRepository
	memberRepo  WelcomeMemberRepository
	messenger   WelcomeMessenger
}

func NewWelcomeService(welcomeRepo WelcomeRepository, memberRepo WelcomeMemberRepository, messenger WelcomeMessenger) WelcomeService {
	return &welcomeService{welcomeRepo: welcomeRepo, memberRepo: memberRepo, messenger: messenger}
}

func (s *welcomeService) GetConfig(ctx context.Context, factionID uuid.UUID) (*models.WelcomeConfig, error) {
	cfg, err := s.welcomeRepo.GetConfig(ctx, factionID)
	if err != nil {
		return nil, Internal("WELCOME_CONFIG_GET_FAILED", fmt.Sprintf("get welcome config: %v", err))
	}
	if cfg == nil {
		return nil, NotFound("WELCOME_CONFIG_NOT_FOUND", "welcome config not found")
	}
	return cfg, nil
}

func (s *welcomeService) UpdateConfig(ctx context.Context, config *models.WelcomeConfig) (*models.WelcomeConfig, error) {
	if config == nil {
		return nil, BadRequest("WELCOME_CONFIG_REQUIRED", "config is required")
	}
	updated, err := s.welcomeRepo.UpsertConfig(ctx, config)
	if err != nil {
		return nil, Internal("WELCOME_CONFIG_UPDATE_FAILED", fmt.Sprintf("upsert welcome config: %v", err))
	}
	return updated, nil
}

func (s *welcomeService) ProcessNewMember(ctx context.Context, factionID, userID uuid.UUID) error {
	cfg, err := s.welcomeRepo.GetConfig(ctx, factionID)
	if err != nil {
		return Internal("WELCOME_CONFIG_GET_FAILED", fmt.Sprintf("get welcome config: %v", err))
	}
	if cfg == nil || !cfg.Enabled {
		return nil
	}

	if s.memberRepo != nil {
		var rankID uuid.UUID
		if cfg.AssignRankID != nil {
			rankID = *cfg.AssignRankID
		} else {
			defaultRank, rankErr := s.memberRepo.GetDefaultRank(ctx, factionID)
			if rankErr != nil {
				return Internal("WELCOME_DEFAULT_RANK_GET_FAILED", fmt.Sprintf("get default rank: %v", rankErr))
			}
			if defaultRank != nil {
				rankID = defaultRank.ID
			}
		}
		if rankID != uuid.Nil {
			if assignErr := s.memberRepo.AssignRank(ctx, factionID, userID, rankID); assignErr != nil {
				return Internal("WELCOME_ASSIGN_RANK_FAILED", fmt.Sprintf("assign rank: %v", assignErr))
			}
		}
	}

	if s.messenger != nil {
		if err := s.messenger.SendWelcome(ctx, factionID, userID, cfg.MessageText); err != nil {
			return Internal("WELCOME_SEND_FAILED", fmt.Sprintf("send welcome message: %v", err))
		}
	}

	return nil
}
