package repository

import (
	"context"
	"testing"

	"github.com/faction-hub/api/internal/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupPermissionTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to connect to test db: %v", err)
	}

	// Auto-migrate test schema
	if err := db.AutoMigrate(
		&models.User{},
		&models.Faction{},
		&models.FactionHub{},
		&models.Rank{},
		&models.Permission{},
		&models.RankPermission{},
		&models.FactionUser{},
		&models.FactionHubUser{},
	); err != nil {
		t.Fatalf("failed to migrate test schema: %v", err)
	}

	return db
}

func seedPermissionTestData(t *testing.T, db *gorm.DB) (uuid.UUID, uuid.UUID, []models.Permission) {
	// Create permissions
	perms := []models.Permission{
		{ID: uuid.New(), Key: "events.create", Category: "events", Description: "Create events"},
		{ID: uuid.New(), Key: "events.manage", Category: "events", Description: "Manage events"},
		{ID: uuid.New(), Key: "members.promote", Category: "members", Description: "Promote members"},
		{ID: uuid.New(), Key: "faction.view", Category: "faction", Description: "View faction"},
	}
	for i := range perms {
		if err := db.Create(&perms[i]).Error; err != nil {
			t.Fatalf("failed to create permission: %v", err)
		}
	}

	// Create user
	user := models.User{
		ID:        uuid.New(),
		DiscordID: "123456789",
		Username:  "testuser",
	}
	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	// Create faction
	faction := models.Faction{
		ID:             uuid.New(),
		Name:           "Test Faction",
		DiscordGuildID: "111222333",
		OwnerID:        user.ID,
	}
	if err := db.Create(&faction).Error; err != nil {
		t.Fatalf("failed to create faction: %v", err)
	}

	// Create rank with level 50
	rank := models.Rank{
		ID:        uuid.New(),
		FactionID: &faction.ID,
		Name:      "Officer",
		Level:     50,
	}
	if err := db.Create(&rank).Error; err != nil {
		t.Fatalf("failed to create rank: %v", err)
	}

	// Link permissions to rank (first 3)
	for i := 0; i < 3; i++ {
		rankPerm := models.RankPermission{
			RankID:       rank.ID,
			PermissionID: perms[i].ID,
		}
		if err := db.Create(&rankPerm).Error; err != nil {
			t.Fatalf("failed to create rank permission: %v", err)
		}
	}

	// Add user to faction with rank
	factionUser := models.FactionUser{
		ID:        uuid.New(),
		FactionID: faction.ID,
		UserID:    user.ID,
		RankID:    &rank.ID,
		IsActive:  true,
	}
	if err := db.Create(&factionUser).Error; err != nil {
		t.Fatalf("failed to create faction user: %v", err)
	}

	return user.ID, faction.ID, perms
}

func TestPermissionRepository_GetUserPermissionKeys_Success(t *testing.T) {
	db := setupPermissionTestDB(t)
	repo := NewPermissionRepository(db)

	userID, factionID, _ := seedPermissionTestData(t, db)

	keys, err := repo.GetUserPermissionKeys(context.Background(), userID, factionID)

	assert.NoError(t, err)
	assert.Len(t, keys, 3)
	assert.Contains(t, keys, "events.create")
	assert.Contains(t, keys, "events.manage")
	assert.Contains(t, keys, "members.promote")
	assert.NotContains(t, keys, "faction.view") // Not assigned to rank
}

func TestPermissionRepository_GetUserPermissionKeys_NoMembership(t *testing.T) {
	db := setupPermissionTestDB(t)
	repo := NewPermissionRepository(db)

	userID := uuid.New() // Not a member
	factionID := uuid.New()

	keys, err := repo.GetUserPermissionKeys(context.Background(), userID, factionID)

	assert.NoError(t, err)
	assert.Empty(t, keys)
}

func TestPermissionRepository_GetUserRankLevel_Success(t *testing.T) {
	db := setupPermissionTestDB(t)
	repo := NewPermissionRepository(db)

	userID, factionID, _ := seedPermissionTestData(t, db)

	level, err := repo.GetUserRankLevel(context.Background(), userID, factionID)

	assert.NoError(t, err)
	assert.Equal(t, 50, level)
}

func TestPermissionRepository_GetUserRankLevel_NoMembership(t *testing.T) {
	db := setupPermissionTestDB(t)
	repo := NewPermissionRepository(db)

	userID := uuid.New()
	factionID := uuid.New()

	level, err := repo.GetUserRankLevel(context.Background(), userID, factionID)

	assert.NoError(t, err)
	assert.Equal(t, 0, level)
}

func TestPermissionRepository_SeedPermissions_Success(t *testing.T) {
	db := setupPermissionTestDB(t)
	repo := NewPermissionRepository(db)

	newPerms := []models.Permission{
		{ID: uuid.New(), Key: "settings.view", Category: "settings", Description: "View settings"},
		{ID: uuid.New(), Key: "settings.edit", Category: "settings", Description: "Edit settings"},
	}

	err := repo.SeedPermissions(context.Background(), newPerms)

	assert.NoError(t, err)

	// Verify they were inserted
	var count int64
	db.Model(&models.Permission{}).Where("category = ?", "settings").Count(&count)
	assert.Equal(t, int64(2), count)
}

func TestPermissionRepository_SeedPermissions_Idempotent(t *testing.T) {
	db := setupPermissionTestDB(t)
	repo := NewPermissionRepository(db)

	newPerms := []models.Permission{
		{ID: uuid.New(), Key: "stats.view", Category: "stats", Description: "View stats"},
	}

	// Seed twice
	err1 := repo.SeedPermissions(context.Background(), newPerms)
	err2 := repo.SeedPermissions(context.Background(), newPerms)

	assert.NoError(t, err1)
	assert.NoError(t, err2)

	// Verify only one record exists
	var count int64
	db.Model(&models.Permission{}).Where("key = ?", "stats.view").Count(&count)
	assert.Equal(t, int64(1), count)
}

func TestPermissionRepository_FindByKey_Success(t *testing.T) {
	db := setupPermissionTestDB(t)
	repo := NewPermissionRepository(db)

	_, _, perms := seedPermissionTestData(t, db)

	perm, err := repo.FindByKey(context.Background(), "events.create")

	assert.NoError(t, err)
	assert.NotNil(t, perm)
	assert.Equal(t, "events.create", perm.Key)
	assert.Equal(t, perms[0].ID, perm.ID)
}

func TestPermissionRepository_FindByKey_NotFound(t *testing.T) {
	db := setupPermissionTestDB(t)
	repo := NewPermissionRepository(db)

	perm, err := repo.FindByKey(context.Background(), "nonexistent.permission")

	assert.NoError(t, err)
	assert.Nil(t, perm)
}

func TestPermissionRepository_List_Success(t *testing.T) {
	db := setupPermissionTestDB(t)
	repo := NewPermissionRepository(db)

	_, _, _ = seedPermissionTestData(t, db)

	perms, err := repo.List(context.Background())

	assert.NoError(t, err)
	assert.Len(t, perms, 4)
	// Verify ordering by category, key
	assert.Equal(t, "events", perms[0].Category)
}
