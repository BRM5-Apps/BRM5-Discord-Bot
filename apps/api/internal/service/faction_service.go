package service

import (
	"context"
	"fmt"

	"github.com/faction-hub/api/internal/models"
	"github.com/faction-hub/api/internal/repository"
	"github.com/google/uuid"
)

type FactionMemberRepository interface {
	AddMember(ctx context.Context, member *models.FactionUser) error
	FindMember(ctx context.Context, factionID, userID uuid.UUID) (*models.FactionUser, error)
	CountMembers(ctx context.Context, factionID uuid.UUID) (int64, error)
}

type FactionConfigRepository interface {
	CreateDefaultConfig(ctx context.Context, factionID uuid.UUID) error
}

// FactionPermissionRepository provides permission lookup for seeding default ranks
type FactionPermissionRepository interface {
	FindByKey(ctx context.Context, key string) (*models.Permission, error)
}

type FactionUpdateInput struct {
	RequesterID uuid.UUID
	Name        *string
	Description *string
	IconURL     *string
}

type FactionWithMeta struct {
	Faction     *models.Faction `json:"faction"`
	MemberCount int64           `json:"member_count"`
}

type UserFactionView struct {
	Faction *models.Faction `json:"faction"`
	RankID  *uuid.UUID      `json:"rank_id"`
}

// FactionService contains faction business logic.
type FactionService interface {
	CreateFaction(ctx context.Context, ownerID uuid.UUID, name, guildID string) (*models.Faction, error)
	GetFaction(ctx context.Context, factionID uuid.UUID) (*FactionWithMeta, error)
	UpdateFaction(ctx context.Context, factionID uuid.UUID, updates FactionUpdateInput) (*models.Faction, error)
	DeleteFaction(ctx context.Context, factionID, requesterID uuid.UUID) error
	ListUserFactions(ctx context.Context, userID uuid.UUID) ([]UserFactionView, error)
}

type factionService struct {
	factionRepo       repository.FactionRepository
	rankRepo          repository.RankRepository
	memberRepo        FactionMemberRepository
	factionConfigRepo FactionConfigRepository
	permissionRepo    FactionPermissionRepository
}

func NewFactionService(
	factionRepo repository.FactionRepository,
	rankRepo repository.RankRepository,
	memberRepo FactionMemberRepository,
	factionConfigRepo FactionConfigRepository,
	permissionRepo FactionPermissionRepository,
) FactionService {
	return &factionService{
		factionRepo:       factionRepo,
		rankRepo:          rankRepo,
		memberRepo:        memberRepo,
		factionConfigRepo: factionConfigRepo,
		permissionRepo:    permissionRepo,
	}
}

func (s *factionService) CreateFaction(ctx context.Context, ownerID uuid.UUID, name, guildID string) (*models.Faction, error) {
	if name == "" || guildID == "" {
		return nil, BadRequest("FACTION_INPUT_INVALID", "name and guild_id are required")
	}

	existing, err := s.factionRepo.FindByGuildID(ctx, guildID)
	if err != nil {
		return nil, Internal("FACTION_LOOKUP_FAILED", fmt.Sprintf("lookup by guild id: %v", err))
	}
	if existing != nil {
		return nil, BadRequest("FACTION_GUILD_EXISTS", "a faction already exists for this guild")
	}

	faction, err := s.factionRepo.Create(ctx, &models.Faction{
		ID:               uuid.New(),
		Name:             name,
		DiscordGuildID:   guildID,
		OwnerID:          ownerID,
		SubscriptionTier: "free",
	})
	if err != nil {
		return nil, Internal("FACTION_CREATE_FAILED", fmt.Sprintf("create faction: %v", err))
	}

	// Seed default ranks with permissions
	leaderRank, err := s.seedDefaultRanks(ctx, faction.ID)
	if err != nil {
		return nil, err
	}

	if s.factionConfigRepo != nil {
		if err := s.factionConfigRepo.CreateDefaultConfig(ctx, faction.ID); err != nil {
			return nil, Internal("FACTION_CONFIG_CREATE_FAILED", fmt.Sprintf("create default config: %v", err))
		}
	}

	if s.memberRepo != nil {
		leaderRankID := leaderRank.ID
		if err := s.memberRepo.AddMember(ctx, &models.FactionUser{ID: uuid.New(), FactionID: faction.ID, UserID: ownerID, RankID: &leaderRankID, IsActive: true}); err != nil {
			return nil, Internal("FACTION_OWNER_ADD_FAILED", fmt.Sprintf("add owner membership: %v", err))
		}
	}

	return faction, nil
}

func (s *factionService) GetFaction(ctx context.Context, factionID uuid.UUID) (*FactionWithMeta, error) {
	faction, err := s.factionRepo.FindByID(ctx, factionID)
	if err != nil {
		return nil, Internal("FACTION_GET_FAILED", fmt.Sprintf("get faction: %v", err))
	}
	if faction == nil {
		return nil, NotFound("FACTION_NOT_FOUND", "faction not found")
	}

	var memberCount int64
	if s.memberRepo != nil {
		memberCount, err = s.memberRepo.CountMembers(ctx, factionID)
		if err != nil {
			return nil, Internal("FACTION_MEMBER_COUNT_FAILED", fmt.Sprintf("count members: %v", err))
		}
	}

	return &FactionWithMeta{Faction: faction, MemberCount: memberCount}, nil
}

func (s *factionService) UpdateFaction(ctx context.Context, factionID uuid.UUID, updates FactionUpdateInput) (*models.Faction, error) {
	faction, err := s.factionRepo.FindByID(ctx, factionID)
	if err != nil {
		return nil, Internal("FACTION_GET_FAILED", fmt.Sprintf("get faction: %v", err))
	}
	if faction == nil {
		return nil, NotFound("FACTION_NOT_FOUND", "faction not found")
	}
	if updates.RequesterID != faction.OwnerID {
		return nil, Forbidden("FACTION_FORBIDDEN", "only owner can update faction")
	}

	if updates.Name != nil && *updates.Name != "" {
		faction.Name = *updates.Name
	}
	if updates.Description != nil {
		faction.Description = *updates.Description
	}
	if updates.IconURL != nil {
		faction.IconURL = *updates.IconURL
	}

	updated, err := s.factionRepo.Update(ctx, faction)
	if err != nil {
		return nil, Internal("FACTION_UPDATE_FAILED", fmt.Sprintf("update faction: %v", err))
	}
	return updated, nil
}

func (s *factionService) DeleteFaction(ctx context.Context, factionID, requesterID uuid.UUID) error {
	faction, err := s.factionRepo.FindByID(ctx, factionID)
	if err != nil {
		return Internal("FACTION_GET_FAILED", fmt.Sprintf("get faction: %v", err))
	}
	if faction == nil {
		return NotFound("FACTION_NOT_FOUND", "faction not found")
	}
	if faction.OwnerID != requesterID {
		return Forbidden("FACTION_FORBIDDEN", "only owner can delete faction")
	}
	if err := s.factionRepo.Delete(ctx, factionID); err != nil {
		return Internal("FACTION_DELETE_FAILED", fmt.Sprintf("delete faction: %v", err))
	}
	return nil
}

func (s *factionService) ListUserFactions(ctx context.Context, userID uuid.UUID) ([]UserFactionView, error) {
	factions, _, err := s.factionRepo.ListByUserID(ctx, userID, 1, 100)
	if err != nil {
		return nil, Internal("FACTIONS_LIST_FAILED", fmt.Sprintf("list user factions: %v", err))
	}

	views := make([]UserFactionView, 0, len(factions))
	for i := range factions {
		views = append(views, UserFactionView{Faction: &factions[i], RankID: nil})
	}
	return views, nil
}

// seedDefaultRanks creates the default rank structure for a new faction
// Returns the Leader rank (for assigning to the owner)
func (s *factionService) seedDefaultRanks(ctx context.Context, factionID uuid.UUID) (*models.Rank, error) {
	if s.permissionRepo == nil {
		// Fallback: create simple ranks without permissions if permission repo not available
		leaderRank, err := s.rankRepo.Create(ctx, &models.Rank{
			ID:        uuid.New(),
			FactionID: &factionID,
			Name:      "Leader",
			Level:     100,
			IsDefault: false,
		})
		if err != nil {
			return nil, Internal("RANK_LEADER_CREATE_FAILED", fmt.Sprintf("create leader rank: %v", err))
		}
		
		_, err = s.rankRepo.Create(ctx, &models.Rank{
			ID:        uuid.New(),
			FactionID: &factionID,
			Name:      "Recruit",
			Level:     1,
			IsDefault: true,
		})
		if err != nil {
			return nil, Internal("RANK_RECRUIT_CREATE_FAILED", fmt.Sprintf("create recruit rank: %v", err))
		}
		
		return leaderRank, nil
	}

	// Helper to get permission IDs by keys
	getPermissionIDs := func(keys []string) ([]uuid.UUID, error) {
		ids := make([]uuid.UUID, 0, len(keys))
		for _, key := range keys {
			perm, err := s.permissionRepo.FindByKey(ctx, key)
			if err != nil {
				return nil, fmt.Errorf("find permission %s: %w", key, err)
			}
			if perm != nil {
				ids = append(ids, perm.ID)
			}
		}
		return ids, nil
	}

	// 1. Leader (level 100, all permissions)
	leaderPermKeys := []string{
		"faction.view", "faction.edit", "faction.delete",
		"members.view", "members.manage", "members.promote", "members.demote", "members.kick",
		"ranks.view", "ranks.manage", "ranks.assign",
		"events.view", "events.create", "events.manage", "events.host", "events.request",
		"templates.view", "templates.create", "templates.manage",
		"moderation.view", "moderation.warn", "moderation.mute", "moderation.kick", "moderation.ban", "moderation.manage",
		"settings.view", "settings.edit",
		"stats.view",
		"billing.view", "billing.manage",
	}
	leaderPermIDs, err := getPermissionIDs(leaderPermKeys)
	if err != nil {
		return nil, Internal("PERMISSION_LOOKUP_FAILED", fmt.Sprintf("lookup leader permissions: %v", err))
	}

	leaderRank, err := s.rankRepo.Create(ctx, &models.Rank{
		ID:        uuid.New(),
		FactionID: &factionID,
		Name:      "Leader",
		Level:     100,
		IsDefault: false,
	})
	if err != nil {
		return nil, Internal("RANK_LEADER_CREATE_FAILED", fmt.Sprintf("create leader rank: %v", err))
	}
	if err := s.rankRepo.AddPermissions(ctx, leaderRank.ID, leaderPermIDs); err != nil {
		return nil, Internal("RANK_LEADER_PERMS_FAILED", fmt.Sprintf("add leader permissions: %v", err))
	}

	// 2. Officer (level 75, most permissions except billing/delete)
	officerPermKeys := []string{
		"faction.view", "faction.edit",
		"members.view", "members.manage", "members.promote", "members.demote", "members.kick",
		"ranks.view", "ranks.manage", "ranks.assign",
		"events.view", "events.create", "events.manage", "events.host", "events.request",
		"templates.view", "templates.create", "templates.manage",
		"moderation.view", "moderation.warn", "moderation.mute", "moderation.kick", "moderation.ban", "moderation.manage",
		"settings.view", "settings.edit",
		"stats.view",
	}
	officerPermIDs, err := getPermissionIDs(officerPermKeys)
	if err != nil {
		return nil, Internal("PERMISSION_LOOKUP_FAILED", fmt.Sprintf("lookup officer permissions: %v", err))
	}

	officerRank, err := s.rankRepo.Create(ctx, &models.Rank{
		ID:        uuid.New(),
		FactionID: &factionID,
		Name:      "Officer",
		Level:     75,
		IsDefault: false,
	})
	if err != nil {
		return nil, Internal("RANK_OFFICER_CREATE_FAILED", fmt.Sprintf("create officer rank: %v", err))
	}
	if err := s.rankRepo.AddPermissions(ctx, officerRank.ID, officerPermIDs); err != nil {
		return nil, Internal("RANK_OFFICER_PERMS_FAILED", fmt.Sprintf("add officer permissions: %v", err))
	}

	// 3. Moderator (level 50, moderation + events + templates)
	moderatorPermKeys := []string{
		"faction.view",
		"members.view",
		"ranks.view",
		"events.view", "events.create", "events.manage", "events.host", "events.request",
		"templates.view", "templates.create", "templates.manage",
		"moderation.view", "moderation.warn", "moderation.mute", "moderation.kick", "moderation.ban", "moderation.manage",
		"settings.view",
		"stats.view",
	}
	moderatorPermIDs, err := getPermissionIDs(moderatorPermKeys)
	if err != nil {
		return nil, Internal("PERMISSION_LOOKUP_FAILED", fmt.Sprintf("lookup moderator permissions: %v", err))
	}

	moderatorRank, err := s.rankRepo.Create(ctx, &models.Rank{
		ID:        uuid.New(),
		FactionID: &factionID,
		Name:      "Moderator",
		Level:     50,
		IsDefault: false,
	})
	if err != nil {
		return nil, Internal("RANK_MODERATOR_CREATE_FAILED", fmt.Sprintf("create moderator rank: %v", err))
	}
	if err := s.rankRepo.AddPermissions(ctx, moderatorRank.ID, moderatorPermIDs); err != nil {
		return nil, Internal("RANK_MODERATOR_PERMS_FAILED", fmt.Sprintf("add moderator permissions: %v", err))
	}

	// 4. Member (level 10, view permissions + events.create + events.request)
	memberPermKeys := []string{
		"faction.view",
		"members.view",
		"ranks.view",
		"events.view", "events.create", "events.request",
		"templates.view",
		"moderation.view",
		"settings.view",
		"stats.view",
	}
	memberPermIDs, err := getPermissionIDs(memberPermKeys)
	if err != nil {
		return nil, Internal("PERMISSION_LOOKUP_FAILED", fmt.Sprintf("lookup member permissions: %v", err))
	}

	memberRank, err := s.rankRepo.Create(ctx, &models.Rank{
		ID:        uuid.New(),
		FactionID: &factionID,
		Name:      "Member",
		Level:     10,
		IsDefault: false,
	})
	if err != nil {
		return nil, Internal("RANK_MEMBER_CREATE_FAILED", fmt.Sprintf("create member rank: %v", err))
	}
	if err := s.rankRepo.AddPermissions(ctx, memberRank.ID, memberPermIDs); err != nil {
		return nil, Internal("RANK_MEMBER_PERMS_FAILED", fmt.Sprintf("add member permissions: %v", err))
	}

	// 5. Recruit (level 1, view-only, marked as default)
	recruitPermKeys := []string{
		"faction.view",
		"members.view",
		"ranks.view",
		"events.view",
		"templates.view",
		"moderation.view",
		"settings.view",
		"stats.view",
	}
	recruitPermIDs, err := getPermissionIDs(recruitPermKeys)
	if err != nil {
		return nil, Internal("PERMISSION_LOOKUP_FAILED", fmt.Sprintf("lookup recruit permissions: %v", err))
	}

	recruitRank, err := s.rankRepo.Create(ctx, &models.Rank{
		ID:        uuid.New(),
		FactionID: &factionID,
		Name:      "Recruit",
		Level:     1,
		IsDefault: true,
	})
	if err != nil {
		return nil, Internal("RANK_RECRUIT_CREATE_FAILED", fmt.Sprintf("create recruit rank: %v", err))
	}
	if err := s.rankRepo.AddPermissions(ctx, recruitRank.ID, recruitPermIDs); err != nil {
		return nil, Internal("RANK_RECRUIT_PERMS_FAILED", fmt.Sprintf("add recruit permissions: %v", err))
	}

	return leaderRank, nil
}
