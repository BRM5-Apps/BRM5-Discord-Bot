# Testing Guide - Faction Hub API

This document describes the comprehensive testing setup for the Faction Hub Go backend.

## Table of Contents

- [Overview](#overview)
- [Test Structure](#test-structure)
- [Running Tests](#running-tests)
- [Test Helpers](#test-helpers)
- [Writing Tests](#writing-tests)
- [Coverage](#coverage)
- [CI/CD](#cicd)

## Overview

The Faction Hub API has comprehensive test coverage across three layers:

1. **Unit Tests** - Test services in isolation with mocked dependencies
2. **Integration Tests** - Test HTTP endpoints with real database
3. **Build Tests** - Verify build and security compliance in CI

## Test Structure

```
apps/api/
├── internal/
│   └── service/
│       ├── auth_service.go
│       ├── auth_service_core_test.go       # Unit tests
│       ├── faction_service_core_test.go
│       ├── rank_service_core_test.go
│       ├── event_service_core_test.go
│       └── points_service_core_test.go
├── tests/
│   ├── helpers.go                          # Test fixtures and utilities
│   ├── mocks/                              # Repository mocks
│   │   ├── user_repository_mock.go
│   │   ├── faction_repository_mock.go
│   │   ├── rank_repository_mock.go
│   │   ├── event_repository_mock.go
│   │   └── rank_event_points_mock.go
│   └── integration/                        # HTTP-level tests
│       ├── auth_test.go
│       └── faction_test.go
├── Makefile                                # Test commands
├── docker-compose.test.yml                 # Test database
└── .github/workflows/api-tests.yml         # CI pipeline
```

## Running Tests

### Prerequisites

```bash
# Install Go 1.21+
go version

# Install Docker for integration tests
docker --version

# Install make (optional but recommended)
make --version
```

### Quick Start

```bash
# Run unit tests only (fast, no Docker required)
make test-unit

# Run integration tests (requires Docker)
make test-integration

# Run all tests
make test-all

# Generate coverage report
make coverage
```

### Manual Commands

```bash
# Unit tests with coverage
go test -v -race -coverprofile=coverage/coverage.out ./internal/service/...

# Integration tests with test database
TEST_DB_URL="postgres://test_user:test_pass@localhost:5433/test_db?sslmode=disable" \
  go test -v -race -timeout 10m ./tests/integration/...

# View coverage in terminal
go tool cover -func=coverage/coverage.out

# Generate HTML coverage report
go tool cover -html=coverage/coverage.out -o coverage/coverage.html
```

## Test Helpers

The `tests/helpers.go` file provides utilities for setting up test fixtures:

### Database Setup

```go
func SetupTestDB(t *testing.T) *gorm.DB
```

Creates an in-memory SQLite database (default) or PostgreSQL if `TEST_DB_URL` is set. Auto-migrates all models and registers cleanup.

### Router Setup

```go
func SetupTestRouter(db *gorm.DB, cfg *config.Config) *gin.Engine
```

Creates a complete Gin router with all handlers, middleware, and routes configured for testing.

### Fixture Creation

```go
// User fixtures
CreateTestUser(db, discordID, username) *models.User
CreateTestAdmin(db, discordID, username) *models.User

// Faction fixtures
CreateTestFaction(db, ownerID, guildID) *models.Faction
CreateTestFactionUser(db, factionID, userID, rankID) *models.FactionUser

// Event fixtures
CreateTestEvent(db, factionID, hostID, eventTypeID) *models.Event
CreateTestEventType(db, factionID, name, defaultPoints) *models.EventType

// Permission fixtures
CreateTestPermission(db, key, name, category) *models.Permission
AssignPermissionToRank(db, rankID, permissionID) error

// Points fixtures
CreateTestUserPoints(db, factionUserID, monthly, weekly, allTime) *models.UserPoints
```

### Auth Headers

```go
// JWT token for authenticated requests
AuthHeader(userID, discordID, username) string
// Returns: "Bearer <valid-jwt-token>"

// Bot API key for bot-protected routes
BotAuthHeader() map[string]string
// Returns: {"X-API-Key": "test-bot-api-key"}
```

### Database Cleanup

```go
func CleanupDB(db *gorm.DB) error
```

Truncates all tables in proper dependency order. Called automatically via `t.Cleanup()`.

## Writing Tests

### Unit Test Example

```go
package service_test

import (
    "testing"
    "github.com/faction-hub/api/tests/mocks"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
)

func TestFactionService_CreateFaction(t *testing.T) {
    // Setup mocks
    mockFactionRepo := new(mocks.MockFactionRepository)
    mockRankRepo := new(mocks.MockRankRepository)
    
    // Create service with mocked dependencies
    factionService := service.NewFactionService(
        mockFactionRepo, 
        mockRankRepo,
        // ... other mocks
    )
    
    t.Run("Happy Path", func(t *testing.T) {
        ctx := context.Background()
        
        // Configure mock expectations
        mockFactionRepo.On("Create", ctx, mock.AnythingOfType("*models.Faction")).
            Return(&models.Faction{ID: uuid.New()}, nil).Once()
        
        // Execute test
        faction, err := factionService.CreateFaction(ctx, input)
        
        // Assert results
        assert.NoError(t, err)
        assert.NotNil(t, faction)
        
        // Verify mock calls
        mockFactionRepo.AssertExpectations(t)
    })
}
```

### Integration Test Example

```go
package integration_test

import (
    "testing"
    "net/http/httptest"
    "github.com/faction-hub/api/tests"
)

func TestFactionEndpoints(t *testing.T) {
    // Setup test environment
    db := tests.SetupTestDB(t)
    cfg := tests.TestConfig()
    router := tests.SetupTestRouter(db, cfg)
    
    // Create fixtures
    user := tests.CreateTestUser(db, "123456789", "testuser")
    authHeader := tests.AuthHeader(user.ID, user.DiscordID, user.Username)
    
    t.Run("Create Faction", func(t *testing.T) {
        payload := `{"name":"Test","discord_guild_id":"111222333"}`
        req := httptest.NewRequest("POST", "/api/v1/factions", 
            strings.NewReader(payload))
        req.Header.Set("Authorization", authHeader)
        req.Header.Set("Content-Type", "application/json")
        
        w := httptest.NewRecorder()
        router.ServeHTTP(w, req)
        
        assert.Equal(t, http.StatusCreated, w.Code)
    })
}
```

## Coverage

### Viewing Coverage

```bash
# Generate and view HTML report
make coverage

# Show coverage by function
make coverage-func

# Show total coverage percentage
make coverage-total
```

### Coverage Goals

| Component | Target | Current |
|-----------|--------|---------|
| Services  | 80%+   | TBD     |
| Handlers  | 70%+   | TBD     |
| Overall   | 75%+   | TBD     |

## CI/CD

### GitHub Actions Workflow

The API has a comprehensive CI pipeline (`.github/workflows/api-tests.yml`) that runs:

1. **Lint** - golangci-lint with strict rules
2. **Unit Tests** - Fast tests with coverage reporting
3. **Integration Tests** - Full HTTP tests with PostgreSQL
4. **Security Scan** - gosec + govulncheck
5. **Build** - Verify binary compilation
6. **Docker** - Build and push image (main branch only)

### Triggering CI

```bash
# CI runs automatically on:
- Push to main/develop branches
- Pull requests to main/develop
- Manual workflow dispatch

# Skip CI (if needed)
git commit -m "docs: update README [skip ci]"
```

### CI Environment Variables

The CI uses these test secrets (configured in workflow):

```yaml
TEST_DB_URL: postgres://test_user:test_pass@localhost:5433/test_db?sslmode=disable
JWT_SECRET: test-jwt-secret-for-testing-only
NEXTAUTH_SECRET: test-nextauth-secret
BOT_API_KEY: test-bot-api-key
```

## Test Database

### Local PostgreSQL

```bash
# Start test database
docker-compose -f docker-compose.test.yml up -d postgres-test

# Run tests against PostgreSQL
TEST_DB_URL="postgres://test_user:test_pass@localhost:5433/test_db?sslmode=disable" \
  make test-integration

# Stop test database
docker-compose -f docker-compose.test.yml down
```

### Test Isolation

- Each test gets a fresh database (in-memory SQLite or isolated PostgreSQL)
- `t.Cleanup()` ensures resources are cleaned up
- `CleanupDB()` truncates tables between tests when needed
- No state leakage between test runs

## Debugging Tests

### Verbose Output

```bash
# See detailed test output
go test -v ./internal/service/...

# Show logs during tests
go test -v ./tests/integration/... -args -log=debug
```

### Running Single Test

```bash
# Run specific test function
go test -v ./internal/service/ -run TestAuthService_ValidateJWT

# Run all tests matching pattern
go test -v ./... -run TestAuth
```

### Test Timeouts

```bash
# Increase timeout for slow tests
go test -timeout 30m ./tests/integration/...
```

## Best Practices

### Service Tests (Unit)

- ✅ Mock all external dependencies (repositories, external APIs)
- ✅ Test happy path + error cases
- ✅ Verify mock expectations with `AssertExpectations(t)`
- ✅ Use subtests (`t.Run`) for multiple scenarios
- ❌ Don't access real database or external services

### Integration Tests

- ✅ Use `SetupTestDB()` for isolated database
- ✅ Use `SetupTestRouter()` for full middleware stack
- ✅ Test complete request/response cycle
- ✅ Verify HTTP status codes and response structure
- ✅ Test authentication and authorization
- ❌ Don't test business logic details (that's for unit tests)

### Test Data

- ✅ Use helper functions for fixtures
- ✅ Create minimal data needed for test
- ✅ Use meaningful test data (avoid `user1`, `faction1`)
- ❌ Don't hardcode UUIDs or timestamps
- ❌ Don't share mutable state between tests

## Troubleshooting

### "Port 5433 already in use"

```bash
# Stop existing test database
docker-compose -f docker-compose.test.yml down

# Or use different port
TEST_DB_URL="postgres://test_user:test_pass@localhost:5434/test_db?sslmode=disable" \
  make test-integration
```

### "No such table" errors

```bash
# Ensure auto-migration is enabled in SetupTestDB
# Check that models.AutoMigrate(db) is called
```

### Slow tests

```bash
# Use SQLite for faster unit tests (default)
make test-unit

# Use PostgreSQL only for integration tests
make test-integration
```

### Test flakes

- Check for race conditions: `go test -race`
- Ensure proper cleanup with `t.Cleanup()`
- Avoid time-dependent assertions
- Use `t.Parallel()` cautiously (database state conflicts)

## Resources

- [Go Testing Package](https://pkg.go.dev/testing)
- [Testify Framework](https://github.com/stretchr/testify)
- [GORM Testing](https://gorm.io/docs/testing.html)
- [Gin Testing](https://github.com/gin-gonic/gin#testing)

## Contributing

When adding new features:

1. Write unit tests for service logic
2. Add integration tests for new endpoints
3. Update mocks if new repositories added
4. Ensure `make test-all` passes
5. Verify CI workflow succeeds
6. Update this guide if needed

**Coverage requirement:** New code should maintain or improve overall coverage (target: 75%+).
