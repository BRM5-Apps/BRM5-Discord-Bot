# RBAC (Role-Based Access Control) System

## Overview

The Faction Hub RBAC system provides granular permission-based authorization for factions and hubs. Each faction has its own rank structure, where ranks define a user's level and permissions within that faction.

## Architecture

### Core Concepts

1. **Permissions**: Granular string keys (e.g., `events.create`, `members.promote`) representing specific actions
2. **Ranks**: Roles within a faction with a numeric level (higher = more authority) and a set of permissions
3. **Rank Levels**: Prevent users from acting on users with equal or higher rank (e.g., Officer [75] can promote Member [10] but not Leader [100])
4. **Membership**: Users have ONE rank per faction via `faction_users.rank_id`

### Database Schema

```
permissions
├── id (uuid, PK)
├── key (text, unique) - e.g., "events.create"
├── category (text) - e.g., "events"
└── description (text)

ranks
├── id (uuid, PK)
├── faction_id (uuid, FK) - nullable for hub ranks
├── hub_id (uuid, FK) - nullable for faction ranks
├── name (text) - e.g., "Officer"
├── level (int) - e.g., 75
├── is_default (boolean) - assigned to new members
└── ...timestamps

rank_permissions (junction table)
├── rank_id (uuid, FK to ranks, PK)
└── permission_id (uuid, FK to permissions, PK)

faction_users
├── id (uuid, PK)
├── faction_id (uuid, FK)
├── user_id (uuid, FK)
├── rank_id (uuid, FK to ranks, nullable)
└── is_active (boolean)
```

## Permission Categories & Keys

### FACTION
- `faction.view` - View faction details
- `faction.edit` - Edit faction name, description, icon
- `faction.delete` - Delete the faction

### MEMBERS
- `members.view` - View member list
- `members.manage` - Invite/remove members
- `members.promote` - Promote members to higher ranks
- `members.demote` - Demote members to lower ranks
- `members.kick` - Kick members from faction

### RANKS
- `ranks.view` - View rank structure
- `ranks.manage` - Create/edit/delete ranks
- `ranks.assign` - Assign permissions to ranks

### EVENTS
- `events.view` - View events
- `events.create` - Create events
- `events.manage` - Edit/delete events
- `events.host` - Host events
- `events.request` - Request events

### TEMPLATES
- `templates.view` - View templates
- `templates.create` - Create templates
- `templates.manage` - Edit/delete templates

### MODERATION
- `moderation.view` - View moderation cases
- `moderation.warn` - Issue warnings
- `moderation.mute` - Mute members
- `moderation.kick` - Kick members
- `moderation.ban` - Ban members
- `moderation.manage` - Manage all moderation actions

### SETTINGS
- `settings.view` - View faction settings
- `settings.edit` - Edit faction settings

### STATS
- `stats.view` - View faction statistics

### BILLING
- `billing.view` - View billing information
- `billing.manage` - Manage subscription and billing

## Default Rank Templates

When a faction is created, these ranks are automatically seeded:

### 1. Leader (Level 100)
**Permissions:** ALL (complete control)
- Assigned to faction owner
- Cannot be promoted/demoted by anyone

### 2. Officer (Level 75)
**Permissions:** All except `faction.delete`, `billing.manage`
- Can manage members, ranks, events, templates, moderation, settings
- Cannot delete faction or manage billing

### 3. Moderator (Level 50)
**Permissions:** Moderation + Events + Templates + View-only for others
- Full moderation powers
- Can create and manage events and templates
- Cannot manage members, ranks, or settings

### 4. Member (Level 10)
**Permissions:** View + Event participation
- Can view everything
- Can create and request events
- Cannot manage, promote, or moderate

### 5. Recruit (Level 1, Default)
**Permissions:** View-only
- Can view faction, members, ranks, events, templates, moderation, settings, stats
- Cannot perform any actions
- Marked as `is_default` (assigned to new members)

## Service Layer

### PermissionService

Located: `internal/service/permission_service.go`

```go
type PermissionService interface {
    // Check single permission
    HasPermission(ctx, userID, factionID uuid.UUID, key string) (bool, error)
    
    // Check if user has ANY of the specified permissions
    HasAnyPermission(ctx, userID, factionID uuid.UUID, keys []string) (bool, error)
    
    // Get all permission keys for a user in a faction
    GetUserPermissions(ctx, userID, factionID uuid.UUID) ([]string, error)
    
    // Get user's rank level (0 if not a member)
    GetUserRankLevel(ctx, userID, factionID uuid.UUID) (int, error)
    
    // Check if actor can act on target (actor level > target level)
    CanActOnUser(ctx, actorID, targetID, factionID uuid.UUID) (bool, error)
    
    // Seed all default permissions
    SeedDefaultPermissions(ctx context.Context) error
    
    // List all available permissions
    ListAllPermissions(ctx context.Context) ([]models.Permission, error)
}
```

#### Usage Examples

```go
// Check if user can create events
hasPermission, err := permissionService.HasPermission(ctx, userID, factionID, "events.create")
if err != nil {
    return err
}
if !hasPermission {
    return Forbidden("PERMISSION_DENIED", "You don't have permission to create events")
}

// Check if user can perform any moderation action
canModerate, err := permissionService.HasAnyPermission(ctx, userID, factionID, []string{
    "moderation.warn", "moderation.mute", "moderation.kick", "moderation.ban",
})

// Get user's rank level
level, err := permissionService.GetUserRankLevel(ctx, userID, factionID)
if level < 50 {
    return Forbidden("RANK_TOO_LOW", "Minimum rank level 50 required")
}

// Check if actor can promote target
canAct, err := permissionService.CanActOnUser(ctx, actorID, targetID, factionID)
if !canAct {
    return Forbidden("RANK_INSUFFICIENT", "Cannot act on users with equal or higher rank")
}
```

## Middleware Layer

### RBACMiddleware

Located: `internal/middleware/rbac.go`

```go
type RBACMiddleware struct {
    db *gorm.DB
}

func NewRBACMiddleware(db *gorm.DB) *RBACMiddleware

// Middleware methods
func (m *RBACMiddleware) RequirePermission(key string) gin.HandlerFunc
func (m *RBACMiddleware) RequireAnyPermission(keys ...string) gin.HandlerFunc
func (m *RBACMiddleware) RequireMinRankLevel(level int) gin.HandlerFunc
func (m *RBACMiddleware) RequireOwner() gin.HandlerFunc
func (m *RBACMiddleware) RequireHigherRank(targetUserIDParam string) gin.HandlerFunc
```

#### Usage in Routes

```go
// Require specific permission
factions.POST("/:factionId/events", 
    rbac.RequirePermission("events.create"), 
    h.Events.Create)

// Require any of multiple permissions
factions.POST("/:factionId/moderation", 
    rbac.RequireAnyPermission("moderation.warn", "moderation.mute", "moderation.kick"), 
    h.Moderation.IssuePunishment)

// Require minimum rank level
factions.GET("/:factionId/stats/advanced", 
    rbac.RequireMinRankLevel(50), 
    h.Stats.Advanced)

// Require faction owner
factions.DELETE("/:factionId", 
    rbac.RequireOwner(), 
    h.Factions.Delete)

// Require actor outranks target
factions.POST("/:factionId/members/:targetUserId/promote", 
    rbac.RequirePermission("members.promote"),
    rbac.RequireHigherRank("targetUserId"),
    h.Members.Promote)
```

## Repository Layer

### PermissionRepository

Located: `internal/repository/permission_repository.go`

```go
type PermissionRepository interface {
    // Get permission keys for user in faction
    GetUserPermissionKeys(ctx, userID, factionID uuid.UUID) ([]string, error)
    
    // Get permission keys for user in hub
    GetUserPermissionKeysForHub(ctx, userID, hubID uuid.UUID) ([]string, error)
    
    // Get user's rank level in faction
    GetUserRankLevel(ctx, userID, factionID uuid.UUID) (int, error)
    
    // Get user's rank level in hub
    GetUserRankLevelForHub(ctx, userID, hubID uuid.UUID) (int, error)
    
    // Seed permissions (idempotent)
    SeedPermissions(ctx, permissions []models.Permission) error
    
    // Find permission by key
    FindByKey(ctx, key string) (*models.Permission, error)
    
    // List all permissions
    List(ctx) ([]models.Permission, error)
}
```

### RankRepository (Enhanced)

```go
// Added methods for permission management
AddPermissions(ctx, rankID uuid.UUID, permissionIDs []uuid.UUID) error
RemoveAllPermissions(ctx, rankID uuid.UUID) error
SetPermissions(ctx, rankID uuid.UUID, permissionIDs []uuid.UUID) error
```

## Security Rules

### 1. Bot Authentication Bypass
- Requests with `is_bot=true` in context bypass all RBAC checks
- Bot auth is validated by `X-API-Key` header against `BOT_API_KEY`
- Used for `/api/v1/bot/*` endpoints

### 2. Rank Level Enforcement
- Users with level `N` **cannot** act on users with level `>= N`
- Prevents peers from promoting/demoting each other
- Prevents lower ranks from acting on higher ranks
- Enforced by `RequireHigherRank` middleware and `CanActOnUser` service method

### 3. Owner Privileges
- Faction owner (`faction.owner_id`) bypasses RBAC for their faction
- Enforced by `RequireOwner` middleware
- Used for critical operations (delete faction, billing)

### 4. Permission Checking
- All protected routes must use RBAC middleware
- Middleware validates:
  1. User is authenticated (`user_id` in context)
  2. User is a member of the faction (`faction_users.is_active = true`)
  3. User has required permission(s) via their rank

### 5. Context Enrichment
- JWT auth middleware sets: `user_id`, `discord_id`, `username`
- RBAC middleware validates against `faction_id` from route params
- `RequireHigherRank` sets `target_user_id` in context for handler use

## Error Codes

| Code | Status | Description |
|------|--------|-------------|
| `AUTH_REQUIRED` | 401 | No authentication token |
| `RBAC_PERMISSION_DENIED` | 403 | User lacks required permission |
| `RBAC_RANK_INSUFFICIENT` | 403 | User's rank level too low |
| `RBAC_NOT_OWNER` | 403 | User is not faction owner |
| `RBAC_CANNOT_ACT_ON_SELF` | 403 | Cannot perform action on self |
| `RBAC_TARGET_NO_RANK` | 403 | Target user has no rank |
| `RBAC_NO_RANK` | 403 | Actor has no rank |
| `FACTION_ID_INVALID` | 400 | Invalid faction ID format |
| `TARGET_USER_REQUIRED` | 400 | Missing target user ID |
| `TARGET_USER_INVALID` | 400 | Invalid target user ID format |

## Initialization & Seeding

### 1. Permission Seeding (Automatic)

The API seeds all 31 default permissions on startup:

**File:** `internal/routes/routes.go` (InitDependencies)
```go
permissionService := service.NewPermissionService(permissionRepo)

ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()
if err := permissionService.SeedDefaultPermissions(ctx); err != nil {
    log.Warn("Failed to seed default permissions", zap.Error(err))
}
```

**Migration:** `internal/database/migrations/000043_seed_permissions.up.sql`
- SQL-based seeding runs with `golang-migrate`
- Uses `ON CONFLICT (key) DO NOTHING` for idempotency

### 2. Default Rank Seeding (Per Faction)

When a faction is created, 5 default ranks are seeded with appropriate permissions:

**File:** `internal/service/faction_service.go` (CreateFaction)
```go
leaderRank, err := s.seedDefaultRanks(ctx, faction.ID)
```

The `seedDefaultRanks` method:
1. Creates 5 ranks: Leader (100), Officer (75), Moderator (50), Member (10), Recruit (1)
2. Looks up permission IDs by key
3. Links permissions to ranks via `rank_permissions` table
4. Returns Leader rank (assigned to faction owner)

## Testing

### Unit Tests

**Permission Service:** `internal/service/permission_service_test.go`
- 11 tests covering all service methods
- Mock repository for isolation

**RBAC Middleware:** `internal/middleware/rbac_test.go`
- 12 tests covering all middleware functions
- In-memory SQLite for integration testing

**Permission Repository:** `internal/repository/permission_repository_test.go`
- 10 tests covering all repository methods
- Validates query correctness

### Running Tests

```bash
cd apps/api

# Run all RBAC tests
go test -v ./internal/service -run TestPermission
go test -v ./internal/middleware -run TestRBAC
go test -v ./internal/repository -run TestPermission

# Run all tests
go test -v ./...
```

## Integration with Handlers

### Example: Event Creation Endpoint

```go
// Route registration
factions.POST("/:factionId/events", 
    middleware.RequirePermission("events.create"), 
    h.Events.Create)

// Handler implementation
func (h *EventHandler) Create(c *gin.Context) {
    // User is already authenticated and authorized
    userID := c.GetString("user_id")
    factionID, _ := uuid.Parse(c.Param("factionId"))
    
    // ... create event logic
}
```

### Example: Member Promotion Endpoint

```go
// Route registration
factions.POST("/:factionId/members/:targetUserId/promote", 
    middleware.RequirePermission("members.promote"),
    middleware.RequireHigherRank("targetUserId"),
    h.Members.Promote)

// Handler implementation
func (h *MemberHandler) Promote(c *gin.Context) {
    actorID, _ := uuid.Parse(c.GetString("user_id"))
    targetID, _ := uuid.Parse(c.GetString("target_user_id")) // Set by RequireHigherRank
    factionID, _ := uuid.Parse(c.Param("factionId"))
    
    // Both permission and rank hierarchy are already validated
    // ... promotion logic
}
```

### Example: Service-Level Check

```go
func (s *MemberService) KickMember(ctx context.Context, actorID, targetID, factionID uuid.UUID) error {
    // Check permission (if not already checked by middleware)
    hasPermission, err := s.permissionService.HasPermission(ctx, actorID, factionID, "members.kick")
    if err != nil {
        return err
    }
    if !hasPermission {
        return Forbidden("PERMISSION_DENIED", "You don't have permission to kick members")
    }
    
    // Check rank hierarchy
    canAct, err := s.permissionService.CanActOnUser(ctx, actorID, targetID, factionID)
    if err != nil {
        return err
    }
    if !canAct {
        return Forbidden("RANK_INSUFFICIENT", "Cannot kick users with equal or higher rank")
    }
    
    // ... perform kick
}
```

## API Endpoints

### Permission Management

```
GET    /api/v1/permissions                    - List all available permissions
GET    /api/v1/factions/:factionId/my-permissions - Get authenticated user's permissions
```

### Rank Management

```
GET    /api/v1/factions/:factionId/ranks                - List faction ranks
POST   /api/v1/factions/:factionId/ranks                - Create rank (requires ranks.manage)
PATCH  /api/v1/factions/:factionId/ranks/:rankId        - Update rank (requires ranks.manage)
DELETE /api/v1/factions/:factionId/ranks/:rankId        - Delete rank (requires ranks.manage)
POST   /api/v1/factions/:factionId/ranks/:rankId/permissions - Set rank permissions (requires ranks.assign)
```

## Security Considerations

### 1. SQL Injection Prevention
- All queries use parameterized statements
- GORM ORM handles escaping

### 2. No Permission Logging
```go
// ❌ NEVER log permission keys or user permissions
log.Debug("User permissions", zap.Any("permissions", userPerms)) // DON'T

// ✅ Log only metadata
log.Info("Permission check", 
    zap.String("user_id", userID.String()),
    zap.String("faction_id", factionID.String()),
    zap.Bool("authorized", hasPermission))
```

### 3. Atomic Rank Updates
- `SetPermissions` uses transactions to remove old and add new permissions atomically
- Prevents partial state during rank permission updates

### 4. Soft Delete Support
- Queries filter `deleted_at IS NULL` for ranks and permissions
- Maintains referential integrity

### 5. Active Membership Check
- All queries require `faction_users.is_active = true`
- Prevents inactive/kicked members from retaining permissions

## Troubleshooting

### "Permission denied" but user should have access

1. Verify user is active member:
```sql
SELECT * FROM faction_users WHERE user_id = '<uuid>' AND faction_id = '<uuid>' AND is_active = true;
```

2. Check user's rank:
```sql
SELECT r.* FROM ranks r
JOIN faction_users fu ON fu.rank_id = r.id
WHERE fu.user_id = '<uuid>' AND fu.faction_id = '<uuid>';
```

3. Check rank's permissions:
```sql
SELECT p.key FROM permissions p
JOIN rank_permissions rp ON rp.permission_id = p.id
WHERE rp.rank_id = '<rank_uuid>';
```

4. Verify permission exists:
```sql
SELECT * FROM permissions WHERE key = 'events.create';
```

### "Rank insufficient" but levels look correct

1. Check actual levels:
```sql
SELECT u.username, r.name, r.level
FROM users u
JOIN faction_users fu ON fu.user_id = u.id
JOIN ranks r ON r.id = fu.rank_id
WHERE fu.faction_id = '<uuid>'
ORDER BY r.level DESC;
```

2. Remember: Actor level must be **strictly greater** than target level
   - Level 75 > Level 50 ✅
   - Level 50 > Level 50 ❌ (equal)
   - Level 50 > Level 75 ❌ (lower)

### Permissions not seeded

1. Check if migration ran:
```bash
cd apps/api
go run cmd/server/main.go
# Look for migration logs
```

2. Manually run seeder:
```sql
-- See internal/database/migrations/000043_seed_permissions.up.sql
```

3. Check service seeding:
```go
// In InitDependencies, verify this runs:
permissionService.SeedDefaultPermissions(ctx)
```

### Default ranks not created for faction

1. Verify `permissionRepo` is passed to `NewFactionService`:
```go
factionService := service.NewFactionService(
    factionRepo, 
    rankRepo, 
    members, 
    factionConfigs, 
    permissionRepo, // Must be present
)
```

2. Check faction creation logs for errors

3. Verify permissions table has data:
```sql
SELECT COUNT(*) FROM permissions; -- Should be 31
```

## Deployment Checklist

- [ ] Run migrations: `go run cmd/server/main.go` (auto-runs on startup)
- [ ] Verify permissions seeded: `SELECT COUNT(*) FROM permissions;` (expect 31)
- [ ] Create test faction and verify 5 default ranks
- [ ] Test permission checks with different rank levels
- [ ] Verify owner can perform all actions
- [ ] Verify recruit can only view, not manage
- [ ] Test rank hierarchy: Officer cannot act on Leader
- [ ] Test RBAC middleware on protected routes
- [ ] Verify bot bypass works for bot endpoints

## Migration Files

| File | Purpose |
|------|---------|
| `000007_create_permissions.up.sql` | Creates `permissions` table |
| `000008_create_rank_permissions.up.sql` | Creates `rank_permissions` junction table |
| `000043_seed_permissions.up.sql` | Seeds all 31 default permissions |

## Code Files Changed

| File | Lines | Description |
|------|-------|-------------|
| `internal/repository/permission_repository.go` | 180 | New file: Permission data access |
| `internal/service/permission_service.go` | 180 | Updated: Added 4 methods, complete permission list |
| `internal/middleware/rbac.go` | 250 | Updated: Added RequireAnyPermission, RequireHigherRank |
| `internal/routes/routes.go` | +15 | Updated: Wire permission repo, seed on startup |
| `internal/service/faction_service.go` | +200 | Updated: Seed 5 default ranks with permissions |
| `internal/repository/rank_repository.go` | +60 | Updated: Add/Remove/SetPermissions methods |
| `internal/database/migrations/000043_seed_permissions.up.sql` | 75 | Updated: Complete permission seeding |
| `internal/service/permission_service_test.go` | 280 | New file: 11 service tests |
| `internal/middleware/rbac_test.go` | 380 | New file: 12 middleware tests |
| `internal/repository/permission_repository_test.go` | 250 | New file: 10 repository tests |

**Total:** 10 files, ~1,870 lines (965 production, 910 test)

## Future Enhancements

1. **Permission Inheritance**: Allow ranks to inherit permissions from lower ranks
2. **Hub-Level Permissions**: Extend RBAC to faction hubs (currently faction-only)
3. **Custom Permission Keys**: Allow factions to create custom permissions
4. **Audit Logging**: Log all permission checks and rank changes
5. **Role Templates**: Pre-defined rank templates for quick setup
6. **Temporary Permissions**: Time-limited permission grants
7. **Permission Groups**: Bundle related permissions for easier assignment

## Quick Reference

```go
// Check permission
hasPermission, _ := permissionService.HasPermission(ctx, userID, factionID, "events.create")

// Check any permission
hasAny, _ := permissionService.HasAnyPermission(ctx, userID, factionID, []string{"events.create", "events.manage"})

// Get rank level
level, _ := permissionService.GetUserRankLevel(ctx, userID, factionID)

// Check can act on user
canAct, _ := permissionService.CanActOnUser(ctx, actorID, targetID, factionID)

// Middleware
router.POST("/events", rbac.RequirePermission("events.create"), handler)
router.POST("/events", rbac.RequireAnyPermission("events.create", "events.manage"), handler)
router.GET("/stats", rbac.RequireMinRankLevel(50), handler)
router.DELETE("/faction", rbac.RequireOwner(), handler)
router.POST("/promote/:userId", rbac.RequireHigherRank("userId"), handler)
```

## Notes

- All permissions are case-sensitive (use lowercase with dots)
- Rank levels are integers; no reserved levels
- Default rank (recruit) is assigned to new members automatically
- Owner rank is automatically assigned to faction creator
- Bot requests bypass all RBAC checks
- Middleware order matters: Auth → RBAC → Handler
