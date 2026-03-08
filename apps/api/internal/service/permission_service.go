package service

import (
	"context"
	"fmt"

	"github.com/faction-hub/api/internal/models"
	"github.com/google/uuid"
)

type PermissionRepository interface {
	GetUserPermissionKeys(ctx context.Context, userID, factionID uuid.UUID) ([]string, error)
	GetUserPermissionKeysForHub(ctx context.Context, userID, hubID uuid.UUID) ([]string, error)
	GetUserRankLevel(ctx context.Context, userID, factionID uuid.UUID) (int, error)
	GetUserRankLevelForHub(ctx context.Context, userID, hubID uuid.UUID) (int, error)
	SeedPermissions(ctx context.Context, permissions []models.Permission) error
	FindByKey(ctx context.Context, key string) (*models.Permission, error)
	List(ctx context.Context) ([]models.Permission, error)
}

// PermissionService contains RBAC permission business logic.
type PermissionService interface {
	HasPermission(ctx context.Context, userID, factionID uuid.UUID, permissionKey string) (bool, error)
	HasAnyPermission(ctx context.Context, userID, factionID uuid.UUID, permissionKeys []string) (bool, error)
	GetUserPermissions(ctx context.Context, userID, factionID uuid.UUID) ([]string, error)
	GetUserRankLevel(ctx context.Context, userID, factionID uuid.UUID) (int, error)
	CanActOnUser(ctx context.Context, actorID, targetID, factionID uuid.UUID) (bool, error)
	SeedDefaultPermissions(ctx context.Context) error
	ListAllPermissions(ctx context.Context) ([]models.Permission, error)
}

type permissionService struct {
	permissionRepo PermissionRepository
}

func NewPermissionService(permissionRepo PermissionRepository) PermissionService {
	return &permissionService{permissionRepo: permissionRepo}
}

// HasPermission checks if a user has a specific permission in a faction
func (s *permissionService) HasPermission(ctx context.Context, userID, factionID uuid.UUID, permissionKey string) (bool, error) {
	if permissionKey == "" {
		return false, BadRequest("PERMISSION_KEY_REQUIRED", "permission key is required")
	}
	perms, err := s.permissionRepo.GetUserPermissionKeys(ctx, userID, factionID)
	if err != nil {
		return false, Internal("PERMISSION_GET_FAILED", fmt.Sprintf("get user permissions: %v", err))
	}
	for i := range perms {
		if perms[i] == permissionKey {
			return true, nil
		}
	}
	return false, nil
}

// HasAnyPermission checks if a user has any of the specified permissions in a faction
func (s *permissionService) HasAnyPermission(ctx context.Context, userID, factionID uuid.UUID, permissionKeys []string) (bool, error) {
	if len(permissionKeys) == 0 {
		return false, BadRequest("PERMISSION_KEYS_REQUIRED", "at least one permission key is required")
	}
	perms, err := s.permissionRepo.GetUserPermissionKeys(ctx, userID, factionID)
	if err != nil {
		return false, Internal("PERMISSION_GET_FAILED", fmt.Sprintf("get user permissions: %v", err))
	}
	
	// Build map for O(1) lookup
	userPerms := make(map[string]bool, len(perms))
	for i := range perms {
		userPerms[perms[i]] = true
	}
	
	// Check if user has any of the required permissions
	for _, key := range permissionKeys {
		if userPerms[key] {
			return true, nil
		}
	}
	return false, nil
}

// GetUserPermissions retrieves all permission keys for a user in a faction
func (s *permissionService) GetUserPermissions(ctx context.Context, userID, factionID uuid.UUID) ([]string, error) {
	perms, err := s.permissionRepo.GetUserPermissionKeys(ctx, userID, factionID)
	if err != nil {
		return nil, Internal("PERMISSION_GET_FAILED", fmt.Sprintf("get user permissions: %v", err))
	}
	return perms, nil
}

// GetUserRankLevel retrieves the rank level for a user in a faction
func (s *permissionService) GetUserRankLevel(ctx context.Context, userID, factionID uuid.UUID) (int, error) {
	level, err := s.permissionRepo.GetUserRankLevel(ctx, userID, factionID)
	if err != nil {
		return 0, Internal("RANK_LEVEL_GET_FAILED", fmt.Sprintf("get user rank level: %v", err))
	}
	return level, nil
}

// CanActOnUser checks if actor's rank level is strictly higher than target's rank level
// This prevents users from promoting/demoting/kicking users with equal or higher rank
func (s *permissionService) CanActOnUser(ctx context.Context, actorID, targetID, factionID uuid.UUID) (bool, error) {
	actorLevel, err := s.permissionRepo.GetUserRankLevel(ctx, actorID, factionID)
	if err != nil {
		return false, Internal("ACTOR_RANK_GET_FAILED", fmt.Sprintf("get actor rank level: %v", err))
	}
	
	targetLevel, err := s.permissionRepo.GetUserRankLevel(ctx, targetID, factionID)
	if err != nil {
		return false, Internal("TARGET_RANK_GET_FAILED", fmt.Sprintf("get target rank level: %v", err))
	}
	
	// Actor must have strictly higher level than target
	return actorLevel > targetLevel, nil
}

// ListAllPermissions retrieves all available permissions
func (s *permissionService) ListAllPermissions(ctx context.Context) ([]models.Permission, error) {
	permissions, err := s.permissionRepo.List(ctx)
	if err != nil {
		return nil, Internal("PERMISSION_LIST_FAILED", fmt.Sprintf("list permissions: %v", err))
	}
	return permissions, nil
}

// SeedDefaultPermissions seeds all permission keys into the database
func (s *permissionService) SeedDefaultPermissions(ctx context.Context) error {
	defaults := []models.Permission{
		// FACTION
		{ID: uuid.New(), Key: "faction.view", Category: "faction", Description: "View faction details"},
		{ID: uuid.New(), Key: "faction.edit", Category: "faction", Description: "Edit faction name, description, icon"},
		{ID: uuid.New(), Key: "faction.delete", Category: "faction", Description: "Delete the faction"},
		
		// MEMBERS
		{ID: uuid.New(), Key: "members.view", Category: "members", Description: "View member list"},
		{ID: uuid.New(), Key: "members.manage", Category: "members", Description: "Invite/remove members"},
		{ID: uuid.New(), Key: "members.promote", Category: "members", Description: "Promote members to higher ranks"},
		{ID: uuid.New(), Key: "members.demote", Category: "members", Description: "Demote members to lower ranks"},
		{ID: uuid.New(), Key: "members.kick", Category: "members", Description: "Kick members from faction"},
		
		// RANKS
		{ID: uuid.New(), Key: "ranks.view", Category: "ranks", Description: "View rank structure"},
		{ID: uuid.New(), Key: "ranks.manage", Category: "ranks", Description: "Create/edit/delete ranks"},
		{ID: uuid.New(), Key: "ranks.assign", Category: "ranks", Description: "Assign ranks to permissions"},
		
		// EVENTS
		{ID: uuid.New(), Key: "events.view", Category: "events", Description: "View events"},
		{ID: uuid.New(), Key: "events.create", Category: "events", Description: "Create events"},
		{ID: uuid.New(), Key: "events.manage", Category: "events", Description: "Edit/delete events"},
		{ID: uuid.New(), Key: "events.host", Category: "events", Description: "Host events"},
		{ID: uuid.New(), Key: "events.request", Category: "events", Description: "Request events"},
		
		// TEMPLATES
		{ID: uuid.New(), Key: "templates.view", Category: "templates", Description: "View templates"},
		{ID: uuid.New(), Key: "templates.create", Category: "templates", Description: "Create templates"},
		{ID: uuid.New(), Key: "templates.manage", Category: "templates", Description: "Edit/delete templates"},
		
		// MODERATION
		{ID: uuid.New(), Key: "moderation.view", Category: "moderation", Description: "View moderation cases"},
		{ID: uuid.New(), Key: "moderation.warn", Category: "moderation", Description: "Issue warnings"},
		{ID: uuid.New(), Key: "moderation.mute", Category: "moderation", Description: "Mute members"},
		{ID: uuid.New(), Key: "moderation.kick", Category: "moderation", Description: "Kick members"},
		{ID: uuid.New(), Key: "moderation.ban", Category: "moderation", Description: "Ban members"},
		{ID: uuid.New(), Key: "moderation.manage", Category: "moderation", Description: "Manage all moderation actions"},
		
		// SETTINGS
		{ID: uuid.New(), Key: "settings.view", Category: "settings", Description: "View faction settings"},
		{ID: uuid.New(), Key: "settings.edit", Category: "settings", Description: "Edit faction settings"},
		
		// STATS
		{ID: uuid.New(), Key: "stats.view", Category: "stats", Description: "View faction statistics"},
		
		// BILLING
		{ID: uuid.New(), Key: "billing.view", Category: "billing", Description: "View billing information"},
		{ID: uuid.New(), Key: "billing.manage", Category: "billing", Description: "Manage subscription and billing"},
	}
	if err := s.permissionRepo.SeedPermissions(ctx, defaults); err != nil {
		return Internal("PERMISSION_SEED_FAILED", fmt.Sprintf("seed permissions: %v", err))
	}
	return nil
}
