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

	// Punishment Notifications
	ListPunishmentNotifications(ctx context.Context, factionID uuid.UUID, status string, page, pageSize int) ([]models.PunishmentNotification, *repository.Pagination, error)
	ReviewPunishmentNotification(ctx context.Context, notificationID, reviewerID uuid.UUID, status, reviewNote string) (*models.PunishmentNotification, error)
	GetPunishmentNotificationConfig(ctx context.Context, factionID uuid.UUID) (*models.PunishmentNotificationConfig, error)
	UpdatePunishmentNotificationConfig(ctx context.Context, config *models.PunishmentNotificationConfig) (*models.PunishmentNotificationConfig, error)

	// Auto Moderation Config
	GetAutoModerationConfig(ctx context.Context, factionID uuid.UUID) (*models.AutoModerationConfig, error)
	UpdateAutoModerationConfig(ctx context.Context, config *models.AutoModerationConfig) (*models.AutoModerationConfig, error)

	// Cross Faction Checks
	ListCrossFactionChecks(ctx context.Context, factionID uuid.UUID, page, pageSize int) ([]models.CrossFactionCheck, *repository.Pagination, error)

	// Punishment Appeals
	CreatePunishmentAppeal(ctx context.Context, punishmentID, userID uuid.UUID, appealText string) (*models.PunishmentAppeal, error)
	ListPunishmentAppeals(ctx context.Context, factionID *uuid.UUID, status string, page, pageSize int) ([]models.PunishmentAppeal, *repository.Pagination, error)
	ReviewPunishmentAppeal(ctx context.Context, appealID, reviewerID uuid.UUID, status, reviewNote string) (*models.PunishmentAppeal, error)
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

// --- Punishment Notification Methods ---

func (s *moderationService) ListPunishmentNotifications(ctx context.Context, factionID uuid.UUID, status string, page, pageSize int) ([]models.PunishmentNotification, *repository.Pagination, error) {
	notifications, pagination, err := s.moderationRepo.ListPunishmentNotifications(ctx, factionID, status, page, pageSize)
	if err != nil {
		return nil, nil, Internal("NOTIFICATION_LIST_FAILED", fmt.Sprintf("list punishment notifications: %v", err))
	}
	return notifications, pagination, nil
}

func (s *moderationService) ReviewPunishmentNotification(ctx context.Context, notificationID, reviewerID uuid.UUID, status, reviewNote string) (*models.PunishmentNotification, error) {
	notification, err := s.moderationRepo.GetPunishmentNotification(ctx, notificationID)
	if err != nil {
		return nil, Internal("NOTIFICATION_GET_FAILED", fmt.Sprintf("get notification: %v", err))
	}
	if notification == nil {
		return nil, NotFound("NOTIFICATION_NOT_FOUND", "punishment notification not found")
	}
	if notification.Status != "pending" {
		return nil, BadRequest("NOTIFICATION_ALREADY_REVIEWED", "notification has already been reviewed")
	}

	now := time.Now()
	notification.Status = status
	notification.ReviewedByID = &reviewerID
	notification.ReviewedAt = &now
	notification.ReviewNote = reviewNote

	updated, err := s.moderationRepo.UpdatePunishmentNotification(ctx, notification)
	if err != nil {
		return nil, Internal("NOTIFICATION_UPDATE_FAILED", fmt.Sprintf("update notification: %v", err))
	}
	return updated, nil
}

func (s *moderationService) GetPunishmentNotificationConfig(ctx context.Context, factionID uuid.UUID) (*models.PunishmentNotificationConfig, error) {
	cfg, err := s.moderationRepo.GetPunishmentNotificationConfig(ctx, factionID)
	if err != nil {
		return nil, Internal("NOTIFICATION_CONFIG_GET_FAILED", fmt.Sprintf("get notification config: %v", err))
	}
	return cfg, nil
}

func (s *moderationService) UpdatePunishmentNotificationConfig(ctx context.Context, config *models.PunishmentNotificationConfig) (*models.PunishmentNotificationConfig, error) {
	if config == nil {
		return nil, BadRequest("NOTIFICATION_CONFIG_REQUIRED", "config is required")
	}
	updated, err := s.moderationRepo.UpsertPunishmentNotificationConfig(ctx, config)
	if err != nil {
		return nil, Internal("NOTIFICATION_CONFIG_UPDATE_FAILED", fmt.Sprintf("upsert notification config: %v", err))
	}
	return updated, nil
}

// --- Auto Moderation Config Methods ---

func (s *moderationService) GetAutoModerationConfig(ctx context.Context, factionID uuid.UUID) (*models.AutoModerationConfig, error) {
	cfg, err := s.moderationRepo.GetAutoModerationConfig(ctx, factionID)
	if err != nil {
		return nil, Internal("AUTOMOD_CONFIG_GET_FAILED", fmt.Sprintf("get auto moderation config: %v", err))
	}
	return cfg, nil
}

func (s *moderationService) UpdateAutoModerationConfig(ctx context.Context, config *models.AutoModerationConfig) (*models.AutoModerationConfig, error) {
	if config == nil {
		return nil, BadRequest("AUTOMOD_CONFIG_REQUIRED", "config is required")
	}
	updated, err := s.moderationRepo.UpsertAutoModerationConfig(ctx, config)
	if err != nil {
		return nil, Internal("AUTOMOD_CONFIG_UPDATE_FAILED", fmt.Sprintf("upsert auto moderation config: %v", err))
	}
	return updated, nil
}

// --- Cross Faction Check Methods ---

func (s *moderationService) ListCrossFactionChecks(ctx context.Context, factionID uuid.UUID, page, pageSize int) ([]models.CrossFactionCheck, *repository.Pagination, error) {
	checks, pagination, err := s.moderationRepo.ListCrossFactionChecks(ctx, factionID, page, pageSize)
	if err != nil {
		return nil, nil, Internal("CROSS_FACTION_LIST_FAILED", fmt.Sprintf("list cross faction checks: %v", err))
	}
	return checks, pagination, nil
}

// --- Punishment Appeal Methods ---

func (s *moderationService) CreatePunishmentAppeal(ctx context.Context, punishmentID, userID uuid.UUID, appealText string) (*models.PunishmentAppeal, error) {
	if appealText == "" {
		return nil, BadRequest("APPEAL_TEXT_REQUIRED", "appeal text is required")
	}

	appeal, err := s.moderationRepo.CreatePunishmentAppeal(ctx, &models.PunishmentAppeal{
		ID:           uuid.New(),
		PunishmentID: punishmentID,
		UserID:       userID,
		AppealText:   appealText,
		Status:       "pending",
	})
	if err != nil {
		return nil, Internal("APPEAL_CREATE_FAILED", fmt.Sprintf("create appeal: %v", err))
	}
	return appeal, nil
}

func (s *moderationService) ListPunishmentAppeals(ctx context.Context, factionID *uuid.UUID, status string, page, pageSize int) ([]models.PunishmentAppeal, *repository.Pagination, error) {
	appeals, pagination, err := s.moderationRepo.ListPunishmentAppeals(ctx, factionID, status, page, pageSize)
	if err != nil {
		return nil, nil, Internal("APPEAL_LIST_FAILED", fmt.Sprintf("list appeals: %v", err))
	}
	return appeals, pagination, nil
}

func (s *moderationService) ReviewPunishmentAppeal(ctx context.Context, appealID, reviewerID uuid.UUID, status, reviewNote string) (*models.PunishmentAppeal, error) {
	appeal, err := s.moderationRepo.GetPunishmentAppeal(ctx, appealID)
	if err != nil {
		return nil, Internal("APPEAL_GET_FAILED", fmt.Sprintf("get appeal: %v", err))
	}
	if appeal == nil {
		return nil, NotFound("APPEAL_NOT_FOUND", "punishment appeal not found")
	}
	if appeal.Status != "pending" {
		return nil, BadRequest("APPEAL_ALREADY_REVIEWED", "appeal has already been reviewed")
	}

	now := time.Now()
	appeal.Status = status
	appeal.ReviewedByID = &reviewerID
	appeal.ReviewedAt = &now
	appeal.ReviewNote = reviewNote

	updated, err := s.moderationRepo.UpdatePunishmentAppeal(ctx, appeal)
	if err != nil {
		return nil, Internal("APPEAL_UPDATE_FAILED", fmt.Sprintf("update appeal: %v", err))
	}
	return updated, nil
}
