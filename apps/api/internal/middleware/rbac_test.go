package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/faction-hub/api/internal/models"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to connect to test db: %v", err)
	}

	// Auto-migrate test schema
	if err := db.AutoMigrate(
		&models.User{},
		&models.Faction{},
		&models.Rank{},
		&models.Permission{},
		&models.RankPermission{},
		&models.FactionUser{},
	); err != nil {
		t.Fatalf("failed to migrate test schema: %v", err)
	}

	return db
}

func seedTestData(t *testing.T, db *gorm.DB) (uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID) {
	// Create user
	user := models.User{
		ID:        uuid.New(),
		DiscordID: "123456789",
		Username:  "testuser",
	}
	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	// Create target user
	targetUser := models.User{
		ID:        uuid.New(),
		DiscordID: "987654321",
		Username:  "targetuser",
	}
	if err := db.Create(&targetUser).Error; err != nil {
		t.Fatalf("failed to create target user: %v", err)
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

	// Create high rank (officer)
	highRank := models.Rank{
		ID:        uuid.New(),
		FactionID: &faction.ID,
		Name:      "Officer",
		Level:     75,
	}
	if err := db.Create(&highRank).Error; err != nil {
		t.Fatalf("failed to create high rank: %v", err)
	}

	// Create low rank (member)
	lowRank := models.Rank{
		ID:        uuid.New(),
		FactionID: &faction.ID,
		Name:      "Member",
		Level:     10,
	}
	if err := db.Create(&lowRank).Error; err != nil {
		t.Fatalf("failed to create low rank: %v", err)
	}

	// Create permission
	perm := models.Permission{
		ID:       uuid.New(),
		Key:      "events.create",
		Category: "events",
	}
	if err := db.Create(&perm).Error; err != nil {
		t.Fatalf("failed to create permission: %v", err)
	}

	// Link permission to high rank
	rankPerm := models.RankPermission{
		RankID:       highRank.ID,
		PermissionID: perm.ID,
	}
	if err := db.Create(&rankPerm).Error; err != nil {
		t.Fatalf("failed to create rank permission: %v", err)
	}

	// Add user to faction with high rank
	factionUser := models.FactionUser{
		ID:        uuid.New(),
		FactionID: faction.ID,
		UserID:    user.ID,
		RankID:    &highRank.ID,
		IsActive:  true,
	}
	if err := db.Create(&factionUser).Error; err != nil {
		t.Fatalf("failed to create faction user: %v", err)
	}

	// Add target user to faction with low rank
	targetMember := models.FactionUser{
		ID:        uuid.New(),
		FactionID: faction.ID,
		UserID:    targetUser.ID,
		RankID:    &lowRank.ID,
		IsActive:  true,
	}
	if err := db.Create(&targetMember).Error; err != nil {
		t.Fatalf("failed to create target member: %v", err)
	}

	return user.ID, faction.ID, highRank.ID, lowRank.ID, targetUser.ID
}

func TestRBACMiddleware_RequirePermission_Success(t *testing.T) {
	db := setupTestDB(t)
	userID, factionID, _, _, _ := seedTestData(t, db)

	rbac := NewRBACMiddleware(db)
	handler := rbac.RequirePermission("events.create")

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/test", nil)
	c.Set("user_id", userID.String())
	c.Params = gin.Params{{Key: "factionId", Value: factionID.String()}}

	handler(c)

	assert.False(t, c.IsAborted())
}

func TestRBACMiddleware_RequirePermission_NoPermission(t *testing.T) {
	db := setupTestDB(t)
	userID, factionID, _, _, _ := seedTestData(t, db)

	rbac := NewRBACMiddleware(db)
	handler := rbac.RequirePermission("members.promote") // User doesn't have this

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/test", nil)
	c.Set("user_id", userID.String())
	c.Params = gin.Params{{Key: "factionId", Value: factionID.String()}}

	handler(c)

	assert.True(t, c.IsAborted())
	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestRBACMiddleware_RequirePermission_BotBypass(t *testing.T) {
	db := setupTestDB(t)

	rbac := NewRBACMiddleware(db)
	handler := rbac.RequirePermission("members.promote")

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/test", nil)
	c.Set("is_bot", true)

	handler(c)

	assert.False(t, c.IsAborted())
}

func TestRBACMiddleware_RequireAnyPermission_Success(t *testing.T) {
	db := setupTestDB(t)
	userID, factionID, _, _, _ := seedTestData(t, db)

	rbac := NewRBACMiddleware(db)
	handler := rbac.RequireAnyPermission("members.promote", "events.create", "events.manage")

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/test", nil)
	c.Set("user_id", userID.String())
	c.Params = gin.Params{{Key: "factionId", Value: factionID.String()}}

	handler(c)

	assert.False(t, c.IsAborted())
}

func TestRBACMiddleware_RequireAnyPermission_NoMatch(t *testing.T) {
	db := setupTestDB(t)
	userID, factionID, _, _, _ := seedTestData(t, db)

	rbac := NewRBACMiddleware(db)
	handler := rbac.RequireAnyPermission("members.promote", "members.kick")

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/test", nil)
	c.Set("user_id", userID.String())
	c.Params = gin.Params{{Key: "factionId", Value: factionID.String()}}

	handler(c)

	assert.True(t, c.IsAborted())
	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestRBACMiddleware_RequireMinRankLevel_Success(t *testing.T) {
	db := setupTestDB(t)
	userID, factionID, _, _, _ := seedTestData(t, db)

	rbac := NewRBACMiddleware(db)
	handler := rbac.RequireMinRankLevel(50)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/test", nil)
	c.Set("user_id", userID.String())
	c.Params = gin.Params{{Key: "factionId", Value: factionID.String()}}

	handler(c)

	assert.False(t, c.IsAborted())
}

func TestRBACMiddleware_RequireMinRankLevel_Insufficient(t *testing.T) {
	db := setupTestDB(t)
	userID, factionID, _, _, _ := seedTestData(t, db)

	rbac := NewRBACMiddleware(db)
	handler := rbac.RequireMinRankLevel(100) // User has 75

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/test", nil)
	c.Set("user_id", userID.String())
	c.Params = gin.Params{{Key: "factionId", Value: factionID.String()}}

	handler(c)

	assert.True(t, c.IsAborted())
	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestRBACMiddleware_RequireOwner_Success(t *testing.T) {
	db := setupTestDB(t)
	userID, factionID, _, _, _ := seedTestData(t, db)

	rbac := NewRBACMiddleware(db)
	handler := rbac.RequireOwner()

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/test", nil)
	c.Set("user_id", userID.String())
	c.Params = gin.Params{{Key: "factionId", Value: factionID.String()}}

	handler(c)

	assert.False(t, c.IsAborted())
}

func TestRBACMiddleware_RequireOwner_NotOwner(t *testing.T) {
	db := setupTestDB(t)
	_, factionID, _, _, targetUserID := seedTestData(t, db)

	rbac := NewRBACMiddleware(db)
	handler := rbac.RequireOwner()

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/test", nil)
	c.Set("user_id", targetUserID.String()) // Different user
	c.Params = gin.Params{{Key: "factionId", Value: factionID.String()}}

	handler(c)

	assert.True(t, c.IsAborted())
	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestRBACMiddleware_RequireHigherRank_Success(t *testing.T) {
	db := setupTestDB(t)
	userID, factionID, _, _, targetUserID := seedTestData(t, db)

	rbac := NewRBACMiddleware(db)
	handler := rbac.RequireHigherRank("targetUserId")

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/test", nil)
	c.Set("user_id", userID.String())
	c.Params = gin.Params{
		{Key: "factionId", Value: factionID.String()},
		{Key: "targetUserId", Value: targetUserID.String()},
	}

	handler(c)

	assert.False(t, c.IsAborted())
}

func TestRBACMiddleware_RequireHigherRank_EqualRank(t *testing.T) {
	db := setupTestDB(t)
	
	// Create two users with equal rank
	user1 := models.User{ID: uuid.New(), DiscordID: "111111", Username: "user1"}
	user2 := models.User{ID: uuid.New(), DiscordID: "222222", Username: "user2"}
	db.Create(&user1)
	db.Create(&user2)

	faction := models.Faction{ID: uuid.New(), Name: "Test", DiscordGuildID: "333333", OwnerID: user1.ID}
	db.Create(&faction)

	rank := models.Rank{ID: uuid.New(), FactionID: &faction.ID, Name: "Officer", Level: 50}
	db.Create(&rank)

	db.Create(&models.FactionUser{ID: uuid.New(), FactionID: faction.ID, UserID: user1.ID, RankID: &rank.ID, IsActive: true})
	db.Create(&models.FactionUser{ID: uuid.New(), FactionID: faction.ID, UserID: user2.ID, RankID: &rank.ID, IsActive: true})

	rbac := NewRBACMiddleware(db)
	handler := rbac.RequireHigherRank("targetUserId")

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/test", nil)
	c.Set("user_id", user1.ID.String())
	c.Params = gin.Params{
		{Key: "factionId", Value: faction.ID.String()},
		{Key: "targetUserId", Value: user2.ID.String()},
	}

	handler(c)

	assert.True(t, c.IsAborted())
	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestRBACMiddleware_RequireHigherRank_ActorLower(t *testing.T) {
	db := setupTestDB(t)
	_, factionID, _, _, targetUserID := seedTestData(t, db)
	
	// Swap: target has higher rank than actor
	userID := targetUserID // This user has low rank (10)

	rbac := NewRBACMiddleware(db)
	handler := rbac.RequireHigherRank("targetUserId")

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/test", nil)
	c.Set("user_id", userID.String())
	c.Params = gin.Params{
		{Key: "factionId", Value: factionID.String()},
		{Key: "targetUserId", Value: uuid.New().String()}, // Would need to be the high-rank user
	}

	handler(c)

	assert.True(t, c.IsAborted())
	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestRBACMiddleware_RequireHigherRank_ActingOnSelf(t *testing.T) {
	db := setupTestDB(t)
	userID, factionID, _, _, _ := seedTestData(t, db)

	rbac := NewRBACMiddleware(db)
	handler := rbac.RequireHigherRank("targetUserId")

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/test", nil)
	c.Set("user_id", userID.String())
	c.Params = gin.Params{
		{Key: "factionId", Value: factionID.String()},
		{Key: "targetUserId", Value: userID.String()}, // Same as actor
	}

	handler(c)

	assert.True(t, c.IsAborted())
	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestRBACMiddleware_RequireHigherRank_MissingTargetID(t *testing.T) {
	db := setupTestDB(t)
	userID, factionID, _, _, _ := seedTestData(t, db)

	rbac := NewRBACMiddleware(db)
	handler := rbac.RequireHigherRank("targetUserId")

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/test", nil)
	c.Set("user_id", userID.String())
	c.Params = gin.Params{
		{Key: "factionId", Value: factionID.String()},
		// Missing targetUserId
	}

	handler(c)

	assert.True(t, c.IsAborted())
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestRBACMiddleware_ParseUserAndFaction_NoAuth(t *testing.T) {
	db := setupTestDB(t)

	rbac := NewRBACMiddleware(db)
	handler := rbac.RequirePermission("events.create")

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/test", nil)
	// No user_id in context

	handler(c)

	assert.True(t, c.IsAborted())
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestRBACMiddleware_ParseUserAndFaction_InvalidFactionID(t *testing.T) {
	db := setupTestDB(t)
	userID, _, _, _, _ := seedTestData(t, db)

	rbac := NewRBACMiddleware(db)
	handler := rbac.RequirePermission("events.create")

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/test", nil)
	c.Set("user_id", userID.String())
	c.Params = gin.Params{{Key: "factionId", Value: "not-a-uuid"}}

	handler(c)

	assert.True(t, c.IsAborted())
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
