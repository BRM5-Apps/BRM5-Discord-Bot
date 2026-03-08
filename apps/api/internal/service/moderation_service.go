package service

import (
	"context"
	"fmt"
	"time"

	"github.com/faction-hub/api/internal/models"
	"github.com/faction-hub/api/internal/repository"
	"github.com/google/uuid"
)

// ModerationService contains moderation and blacklist business logic.
type ModerationService interface {
	IssuePunishment(ctx context.Context, factionID, targetUserID, issuerID uuid.UUID, punishmentType, reason string, duration *time.Duration) (*models.Punishment, error)
	RevokePunishment(ctx context.Context, punishmentID, revokerID uuid.UUID) error
	CheckBlacklist(ctx context.Context, discordID string) (*models.PL5Blacklist, error)
	AddToBlacklist(ctx context.Context, discordID, reason string, adderID uuid.UUID) (*models.PL5Blacklist, error)
	RemoveFromBlacklist(ctx context.Context, discordID string) error
	GetBlacklistConfig(ctx context.Context, factionID uuid.UUID) (*models.PL5BlacklistConfig, error)
	UpdateBlacklistConfig(ctx context.Context, config *models.PL5BlacklistConfig) (*models.PL5BlacklistConfig, error)
}

type moderationService struct {
	moderationRepo repository.ModerationRepository
}

func NewModerationService(moderationRepo repository.ModerationRepository) ModerationService {
	return &moderationService{moderationRepo: moderationRepo}
}

func (s *moderationService) IssuePunishment(ctx context.Context, factionID, targetUserID, issuerID uuid.UUID, punishmentType, reason string, duration *time.Duration) (*models.Punishment, error) {
	if punishmentType == "" || reason == "" {
		return nil, BadRequest("PUNISHMENT_INPUT_INVALID", "type and reason are required")
	}

	var expiresAt *time.Time
	if duration != nil && *duration > 0 {
		t := time.Now().Add(*duration)
		expiresAt = &t
	}

	punishment, err := s.moderationRepo.CreatePunishment(ctx, &models.Punishment{
		ID:         uuid.New(),
		FactionID:  factionID,
		UserID:     targetUserID,
		IssuedByID: issuerID,
		Type:       punishmentType,
		Reason:     reason,
		ExpiresAt:  expiresAt,
		IsActive:   true,
	})
	if err != nil {
		return nil, Internal("PUNISHMENT_CREATE_FAILED", fmt.Sprintf("create punishment: %v", err))
	}
	return punishment, nil
}

func (s *moderationService) RevokePunishment(ctx context.Context, punishmentID, _ uuid.UUID) error {
	if err := s.moderationRepo.DeactivatePunishment(ctx, punishmentID); err != nil {
		return Internal("PUNISHMENT_REVOKE_FAILED", fmt.Sprintf("revoke punishment: %v", err))
	}
	return nil
}

func (s *moderationService) CheckBlacklist(ctx context.Context, discordID string) (*models.PL5Blacklist, error) {
	entry, err := s.moderationRepo.GetBlacklistEntry(ctx, discordID)
	if err != nil {
		return nil, Internal("BLACKLIST_GET_FAILED", fmt.Sprintf("get blacklist entry: %v", err))
	}
	return entry, nil
}

func (s *moderationService) AddToBlacklist(ctx context.Context, discordID, reason string, adderID uuid.UUID) (*models.PL5Blacklist, error) {
	if discordID == "" || reason == "" {
		return nil, BadRequest("BLACKLIST_INPUT_INVALID", "discord_id and reason are required")
	}

	existing, err := s.moderationRepo.GetBlacklistEntry(ctx, discordID)
	if err != nil {
		return nil, Internal("BLACKLIST_GET_FAILED", fmt.Sprintf("lookup blacklist entry: %v", err))
	}
	if existing != nil {
		return nil, BadRequest("BLACKLIST_ALREADY_EXISTS", "discord id is already blacklisted")
	}

	entry, err := s.moderationRepo.AddToBlacklist(ctx, &models.PL5Blacklist{
		ID:        uuid.New(),
		DiscordID: discordID,
		Reason:    reason,
		AddedByID: adderID,
	})
	if err != nil {
		return nil, Internal("BLACKLIST_ADD_FAILED", fmt.Sprintf("add blacklist entry: %v", err))
	}
	return entry, nil
}

func (s *moderationService) RemoveFromBlacklist(ctx context.Context, discordID string) error {
	if err := s.moderationRepo.RemoveFromBlacklist(ctx, discordID); err != nil {
		return Internal("BLACKLIST_REMOVE_FAILED", fmt.Sprintf("remove blacklist entry: %v", err))
	}
	return nil
}

func (s *moderationService) GetBlacklistConfig(ctx context.Context, factionID uuid.UUID) (*models.PL5BlacklistConfig, error) {
	cfg, err := s.moderationRepo.GetBlacklistConfig(ctx, factionID)
	if err != nil {
		return nil, Internal("BLACKLIST_CONFIG_GET_FAILED", fmt.Sprintf("get blacklist config: %v", err))
	}
	if cfg == nil {
		return nil, NotFound("BLACKLIST_CONFIG_NOT_FOUND", "blacklist config not found")
	}
	return cfg, nil
}

func (s *moderationService) UpdateBlacklistConfig(ctx context.Context, config *models.PL5BlacklistConfig) (*models.PL5BlacklistConfig, error) {
	if config == nil {
		return nil, BadRequest("BLACKLIST_CONFIG_REQUIRED", "config is required")
	}
	updated, err := s.moderationRepo.UpsertBlacklistConfig(ctx, config)
	if err != nil {
		return nil, Internal("BLACKLIST_CONFIG_UPDATE_FAILED", fmt.Sprintf("upsert blacklist config: %v", err))
	}
	return updated, nil
}
