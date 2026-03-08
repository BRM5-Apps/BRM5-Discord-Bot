package repository

import (
	"context"

	"github.com/faction-hub/api/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// PermissionRepository defines permission data access methods
type PermissionRepository interface {
	// GetUserPermissionKeys retrieves all permission keys for a user in a faction
	GetUserPermissionKeys(ctx context.Context, userID, factionID uuid.UUID) ([]string, error)
	
	// GetUserPermissionKeysForHub retrieves all permission keys for a user in a hub
	GetUserPermissionKeysForHub(ctx context.Context, userID, hubID uuid.UUID) ([]string, error)
	
	// GetUserRankLevel retrieves the rank level for a user in a faction (0 if not found)
	GetUserRankLevel(ctx context.Context, userID, factionID uuid.UUID) (int, error)
	
	// GetUserRankLevelForHub retrieves the rank level for a user in a hub (0 if not found)
	GetUserRankLevelForHub(ctx context.Context, userID, hubID uuid.UUID) (int, error)
	
	// SeedPermissions inserts permissions if they don't exist
	SeedPermissions(ctx context.Context, permissions []models.Permission) error
	
	// FindByKey retrieves a permission by its key
	FindByKey(ctx context.Context, key string) (*models.Permission, error)
	
	// List retrieves all permissions
	List(ctx context.Context) ([]models.Permission, error)
}

type permissionRepository struct {
	db *gorm.DB
}

// NewPermissionRepository creates a new permission repository
func NewPermissionRepository(db *gorm.DB) PermissionRepository {
	return &permissionRepository{db: db}
}

// GetUserPermissionKeys retrieves all permission keys for a user in a faction
func (r *permissionRepository) GetUserPermissionKeys(ctx context.Context, userID, factionID uuid.UUID) ([]string, error) {
	var keys []string
	
	// Query:
	// 1. Find the user's faction_user record -> get rank_id
	// 2. Find all permissions linked to that rank via rank_permissions
	// 3. Return the permission keys
	
	query := `
		SELECT DISTINCT p.key
		FROM permissions p
		INNER JOIN rank_permissions rp ON p.id = rp.permission_id
		INNER JOIN ranks r ON r.id = rp.rank_id
		INNER JOIN faction_users fu ON fu.rank_id = r.id
		WHERE fu.user_id = $1 
		  AND fu.faction_id = $2 
		  AND fu.is_active = true
		  AND r.deleted_at IS NULL
		  AND p.deleted_at IS NULL
		ORDER BY p.key
	`
	
	if err := r.db.WithContext(ctx).Raw(query, userID, factionID).Scan(&keys).Error; err != nil {
		return nil, err
	}
	
	return keys, nil
}

// GetUserPermissionKeysForHub retrieves all permission keys for a user in a hub
func (r *permissionRepository) GetUserPermissionKeysForHub(ctx context.Context, userID, hubID uuid.UUID) ([]string, error) {
	var keys []string
	
	query := `
		SELECT DISTINCT p.key
		FROM permissions p
		INNER JOIN rank_permissions rp ON p.id = rp.permission_id
		INNER JOIN ranks r ON r.id = rp.rank_id
		INNER JOIN faction_hub_users fhu ON fhu.rank_id = r.id
		WHERE fhu.user_id = $1 
		  AND fhu.faction_hub_id = $2
		  AND r.deleted_at IS NULL
		  AND p.deleted_at IS NULL
		ORDER BY p.key
	`
	
	if err := r.db.WithContext(ctx).Raw(query, userID, hubID).Scan(&keys).Error; err != nil {
		return nil, err
	}
	
	return keys, nil
}

// GetUserRankLevel retrieves the rank level for a user in a faction (0 if not found)
func (r *permissionRepository) GetUserRankLevel(ctx context.Context, userID, factionID uuid.UUID) (int, error) {
	var level int
	
	query := `
		SELECT COALESCE(r.level, 0) as level
		FROM faction_users fu
		LEFT JOIN ranks r ON r.id = fu.rank_id
		WHERE fu.user_id = $1 
		  AND fu.faction_id = $2
		  AND fu.is_active = true
		  AND (r.deleted_at IS NULL OR r.id IS NULL)
		LIMIT 1
	`
	
	if err := r.db.WithContext(ctx).Raw(query, userID, factionID).Scan(&level).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return 0, nil
		}
		return 0, err
	}
	
	return level, nil
}

// GetUserRankLevelForHub retrieves the rank level for a user in a hub (0 if not found)
func (r *permissionRepository) GetUserRankLevelForHub(ctx context.Context, userID, hubID uuid.UUID) (int, error) {
	var level int
	
	query := `
		SELECT COALESCE(r.level, 0) as level
		FROM faction_hub_users fhu
		LEFT JOIN ranks r ON r.id = fhu.rank_id
		WHERE fhu.user_id = $1 
		  AND fhu.faction_hub_id = $2
		  AND (r.deleted_at IS NULL OR r.id IS NULL)
		LIMIT 1
	`
	
	if err := r.db.WithContext(ctx).Raw(query, userID, hubID).Scan(&level).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return 0, nil
		}
		return 0, err
	}
	
	return level, nil
}

// SeedPermissions inserts permissions if they don't exist
func (r *permissionRepository) SeedPermissions(ctx context.Context, permissions []models.Permission) error {
	for _, perm := range permissions {
		// Use FirstOrCreate to avoid duplicates
		var existing models.Permission
		if err := r.db.WithContext(ctx).Where("key = ?", perm.Key).FirstOrCreate(&existing, perm).Error; err != nil {
			return err
		}
	}
	return nil
}

// FindByKey retrieves a permission by its key
func (r *permissionRepository) FindByKey(ctx context.Context, key string) (*models.Permission, error) {
	var permission models.Permission
	if err := r.db.WithContext(ctx).Where("key = ?", key).First(&permission).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &permission, nil
}

// List retrieves all permissions
func (r *permissionRepository) List(ctx context.Context) ([]models.Permission, error) {
	var permissions []models.Permission
	if err := r.db.WithContext(ctx).Order("category, key").Find(&permissions).Error; err != nil {
		return nil, err
	}
	return permissions, nil
}
