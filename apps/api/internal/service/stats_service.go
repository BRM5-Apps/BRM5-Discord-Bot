package service

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/faction-hub/api/internal/models"
	"github.com/faction-hub/api/internal/repository"
	"github.com/google/uuid"
)

type DateRange struct {
	Start time.Time
	End   time.Time
}

type FactionOverview struct {
	FactionStats *models.FactionStats      `json:"faction_stats"`
	DailyStats   []models.GuildDailyStats  `json:"daily_stats"`
}

type LeaderboardEntry struct {
	FactionUserID uuid.UUID `json:"faction_user_id"`
	Value         int       `json:"value"`
}

type StatsMemberRepository interface {
	ResolveFactionUserID(ctx context.Context, factionID, userID uuid.UUID) (*uuid.UUID, error)
	ListFactionUserIDs(ctx context.Context, factionID uuid.UUID) ([]uuid.UUID, error)
}

// StatsService contains dashboard/statistics business logic.
type StatsService interface {
	GetFactionOverview(ctx context.Context, factionID uuid.UUID) (*FactionOverview, error)
	GetMemberActivity(ctx context.Context, factionID uuid.UUID, dateRange DateRange) ([]models.GuildDailyStats, error)
	GetLeaderboard(ctx context.Context, factionID uuid.UUID, metric string, limit int) ([]LeaderboardEntry, error)
	RecordMessage(ctx context.Context, factionID, userID uuid.UUID) error
	RecordVoiceMinutes(ctx context.Context, factionID, userID uuid.UUID, minutes int) error
	GetHubStats(ctx context.Context, hubID uuid.UUID) (*models.FactionHubStats, error)
}

type statsService struct {
	statsRepo  repository.StatsRepository
	memberRepo StatsMemberRepository
}

func NewStatsService(statsRepo repository.StatsRepository, memberRepo StatsMemberRepository) StatsService {
	return &statsService{statsRepo: statsRepo, memberRepo: memberRepo}
}

func (s *statsService) GetFactionOverview(ctx context.Context, factionID uuid.UUID) (*FactionOverview, error) {
	stats, err := s.statsRepo.GetFactionStats(ctx, factionID)
	if err != nil {
		return nil, Internal("STATS_FACTION_GET_FAILED", fmt.Sprintf("get faction stats: %v", err))
	}
	if stats == nil {
		return nil, NotFound("STATS_FACTION_NOT_FOUND", "faction stats not found")
	}

	daily, err := s.statsRepo.GetGuildDailyStats(ctx, factionID, time.Now().AddDate(0, 0, -30), time.Now())
	if err != nil {
		return nil, Internal("STATS_DAILY_GET_FAILED", fmt.Sprintf("get daily stats: %v", err))
	}

	return &FactionOverview{FactionStats: stats, DailyStats: daily}, nil
}

func (s *statsService) GetMemberActivity(ctx context.Context, factionID uuid.UUID, dateRange DateRange) ([]models.GuildDailyStats, error) {
	stats, err := s.statsRepo.GetGuildDailyStats(ctx, factionID, dateRange.Start, dateRange.End)
	if err != nil {
		return nil, Internal("STATS_MEMBER_ACTIVITY_FAILED", fmt.Sprintf("get member activity: %v", err))
	}
	return stats, nil
}

func (s *statsService) GetLeaderboard(ctx context.Context, factionID uuid.UUID, metric string, limit int) ([]LeaderboardEntry, error) {
	if s.memberRepo == nil {
		return nil, Internal("STATS_MEMBER_REPO_MISSING", "member repository not configured")
	}
	if metric != "messages" && metric != "voice" && metric != "events" {
		return nil, BadRequest("STATS_METRIC_INVALID", "metric must be messages, voice, or events")
	}

	memberIDs, err := s.memberRepo.ListFactionUserIDs(ctx, factionID)
	if err != nil {
		return nil, Internal("STATS_MEMBER_LIST_FAILED", fmt.Sprintf("list faction members: %v", err))
	}

	entries := make([]LeaderboardEntry, 0, len(memberIDs))
	for i := range memberIDs {
		stats, getErr := s.statsRepo.GetUserStats(ctx, memberIDs[i])
		if getErr != nil || stats == nil {
			continue
		}
		value := stats.MessagesSent
		if metric == "voice" {
			value = stats.VoiceMinutes
		}
		if metric == "events" {
			value = stats.EventsAttended
		}
		entries = append(entries, LeaderboardEntry{FactionUserID: memberIDs[i], Value: value})
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Value > entries[j].Value
	})
	if limit > 0 && len(entries) > limit {
		entries = entries[:limit]
	}
	return entries, nil
}

func (s *statsService) RecordMessage(ctx context.Context, factionID, userID uuid.UUID) error {
	if s.memberRepo == nil {
		return Internal("STATS_MEMBER_REPO_MISSING", "member repository not configured")
	}
	memberID, err := s.memberRepo.ResolveFactionUserID(ctx, factionID, userID)
	if err != nil {
		return Internal("STATS_MEMBER_RESOLVE_FAILED", fmt.Sprintf("resolve faction user: %v", err))
	}
	if memberID == nil {
		return NotFound("STATS_MEMBER_NOT_FOUND", "faction membership not found")
	}
	if err := s.statsRepo.IncrementMessageCount(ctx, *memberID); err != nil {
		return Internal("STATS_MESSAGE_INCREMENT_FAILED", fmt.Sprintf("increment message count: %v", err))
	}
	return nil
}

func (s *statsService) RecordVoiceMinutes(ctx context.Context, factionID, userID uuid.UUID, minutes int) error {
	if minutes <= 0 {
		return BadRequest("STATS_MINUTES_INVALID", "minutes must be greater than zero")
	}
	if s.memberRepo == nil {
		return Internal("STATS_MEMBER_REPO_MISSING", "member repository not configured")
	}
	memberID, err := s.memberRepo.ResolveFactionUserID(ctx, factionID, userID)
	if err != nil {
		return Internal("STATS_MEMBER_RESOLVE_FAILED", fmt.Sprintf("resolve faction user: %v", err))
	}
	if memberID == nil {
		return NotFound("STATS_MEMBER_NOT_FOUND", "faction membership not found")
	}
	if err := s.statsRepo.IncrementVoiceMinutes(ctx, *memberID, minutes); err != nil {
		return Internal("STATS_VOICE_INCREMENT_FAILED", fmt.Sprintf("increment voice minutes: %v", err))
	}
	return nil
}

func (s *statsService) GetHubStats(ctx context.Context, hubID uuid.UUID) (*models.FactionHubStats, error) {
	stats, err := s.statsRepo.GetHubStats(ctx, hubID)
	if err != nil {
		return nil, Internal("STATS_HUB_GET_FAILED", fmt.Sprintf("get hub stats: %v", err))
	}
	if stats == nil {
		return nil, NotFound("STATS_HUB_NOT_FOUND", "hub stats not found")
	}
	return stats, nil
}
