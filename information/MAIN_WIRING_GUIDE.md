# Main Service Wiring Guide

## Overview

This guide explains how to properly initialize and wire the Stripe billing services (BillingService and FeatureGate) into the dependency injection container in `internal/routes/routes.go`.

## Current Issue

The `InitDependencies()` function in `routes.go` currently initializes BillingService with an **incorrect signature**:

```go
// ❌ WRONG - Missing parameters
billingService := service.NewBillingService(billingRepo, cfg.StripeWebhook)
```

The actual constructor requires:

```go
// ✅ CORRECT - All required parameters
billingService := service.NewBillingService(billingRepo, factionRepo, cfg)
```

And **FeatureGate is not initialized at all**.

## Step-by-Step Wiring

### 1. Update BillingService Initialization

**Location**: `internal/routes/routes.go`, line ~268

**Before**:
```go
billingService := service.NewBillingService(billingRepo, cfg.StripeWebhook)
```

**After**:
```go
billingService := service.NewBillingService(billingRepo, factionRepo, cfg)
```

**Why**: The BillingService needs:
- `billingRepo` for database access
- `factionRepo` for faction lookup during checkout
- `cfg` for Stripe API key, price IDs, and webhook secret

### 2. Add FeatureGate Initialization

**Location**: `internal/routes/routes.go`, after BillingService initialization (line ~268)

**Add this line**:
```go
featureGate := service.NewFeatureGate(billingRepo)
```

**Why**: FeatureGate is a separate service that reads subscription data via BillingRepository and provides tier-based access control to other services.

### 3. Update BillingHandler Initialization

**Location**: `internal/routes/routes.go`, in Handlers struct initialization (line ~289)

**Before**:
```go
Billing: handler.NewBillingHandler(billingService),
```

**After**:
```go
Billing: handler.NewBillingHandler(billingService, log),
```

**Why**: BillingHandler now requires both service and logger for structured logging in webhook processing.

### 4. Inject FeatureGate into Services That Need It

Update services that enforce tier limits to accept and use FeatureGate:

#### For Member Service
If you have a service that adds members, update it like:

```go
// Before
memberService := service.NewFactionUserService(memberRepo)

// After
memberService := service.NewFactionUserService(memberRepo, featureGate)
```

Then in the service, call:
```go
func (s *FactionUserService) AddMember(ctx context.Context, factionID, userID uuid.UUID) error {
    count, _ := s.repo.Count(ctx, factionID)
    if err := s.featureGate.CheckMemberLimit(ctx, factionID, count); err != nil {
        return err
    }
    return s.repo.AddMember(ctx, factionID, userID)
}
```

#### For Event Type Service
```go
// Before
eventTypeService := service.NewEventTypeService(repo)

// After
eventTypeService := service.NewEventTypeService(repo, featureGate)
```

#### For Hub Service
```go
// Before
hubService := service.NewFactionHubService(hubRepo)

// After
hubService := service.NewFactionHubService(hubRepo, featureGate)
```

#### For Template Service
```go
// Before
templateService := service.NewTemplateService(repo)

// After
templateService := service.NewTemplateService(repo, featureGate)
```

## Complete InitDependencies Example

Here's what the relevant section of `InitDependencies()` should look like:

```go
func InitDependencies(db *gorm.DB, cfg *config.Config) (*Handlers, *Middleware) {
    if cfg.BotAPIKey != "" {
        _ = os.Setenv("BOT_API_KEY", cfg.BotAPIKey)
    }

    log, err := applogger.New(cfg.Environment)
    if err != nil {
        log = zap.NewNop()
    }

    // ===== Repository Initialization =====
    userRepo := repository.NewUserRepository(db)
    factionRepo := repository.NewFactionRepository(db)
    factionHubRepo := repository.NewFactionHubRepository(db)
    rankRepo := repository.NewRankRepository(db)
    permissionRepo := repository.NewPermissionRepository(db)
    eventRepo := repository.NewEventRepository(db)
    eventRequestRepo := repository.NewEventRequestRepository(db)
    templateRepo := repository.NewTemplateRepository(db)
    statsRepo := repository.NewStatsRepository(db)
    moderationRepo := repository.NewModerationRepository(db)
    pointsRepo := repository.NewPointsRepository(db)
    billingRepo := repository.NewBillingRepository(db)

    members := &memberStore{db: db}
    factionConfigs := &factionConfigStore{db: db}
    welcomes := &welcomeStore{db: db}

    // ===== Service Initialization =====
    authService := service.NewAuthService(
        userRepo,
        log,
        cfg.JWTSecret,
        cfg.NextAuthSecret,
        cfg.BotAPIKey,
        cfg.APITokenExpiration,
    )
    userService := service.NewUserService(userRepo, factionRepo)
    permissionService := service.NewPermissionService(permissionRepo)
    factionService := service.NewFactionService(factionRepo, rankRepo, members, factionConfigs, permissionRepo)
    
    // ✅ BILLING SERVICE WIRING (CORRECTED)
    // NOTE: Must pass billingRepo, factionRepo, and cfg (not just webhook secret)
    billingService := service.NewBillingService(billingRepo, factionRepo, cfg)
    
    // ✅ FEATURE GATE INITIALIZATION (NEW)
    // NOTE: Used by member/event/hub/template services to enforce tier limits
    featureGate := service.NewFeatureGate(billingRepo)

    // ===== Other Services (Updated with FeatureGate) =====
    rankService := service.NewRankService(rankRepo, members, members)
    pointsService := service.NewPointsService(pointsRepo, members)
    eventService := service.NewEventService(eventRepo, templateRepo, pointsService)
    eventRequestService := service.NewEventRequestService(eventRequestRepo, eventRepo)
    templateService := service.NewTemplateService(templateRepo, featureGate) // ← Add featureGate
    statsService := service.NewStatsService(statsRepo, members)
    moderationService := service.NewModerationService(moderationRepo)
    welcomeService := service.NewWelcomeService(welcomes, members, nil)

    // Seed default permissions on startup
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()
    if err := permissionService.SeedDefaultPermissions(ctx); err != nil {
        log.Warn("Failed to seed default permissions", zap.Error(err))
    }

    // ===== Handlers Initialization =====
    handlers := &Handlers{
        Health:       handler.NewHealthHandler(cfg.Environment),
        Auth:         handler.NewAuthHandler(authService),
        Users:        handler.NewUserHandler(userService),
        Factions:     handler.NewFactionHandler(factionService),
        Ranks:        handler.NewRankHandler(rankService),
        Events:       handler.NewEventHandler(eventService),
        EventRequest: handler.NewEventRequestHandler(eventRequestService),
        Templates:    handler.NewTemplateHandler(templateService),
        Stats:        handler.NewStatsHandler(statsService),
        Moderation:   handler.NewModerationHandler(moderationService),
        Points:       handler.NewPointsHandler(pointsService),
        Welcome:      handler.NewWelcomeHandler(welcomeService),
        Billing:      handler.NewBillingHandler(billingService, log), // ← Add log parameter
        Bot:          handler.NewBotHandler(eventService, statsService),
    }

    // ===== Middleware Initialization =====
    authMiddleware := middleware.NewAuthMiddleware(authService)
    rbacMiddleware := middleware.NewRBACMiddleware(db)

    middlewares := &Middleware{
        RequestID:            middleware.RequestIDMiddleware(),
        Logger:               middleware.LoggerMiddleware(log),
        Recovery:             middleware.RecoveryMiddleware(log, cfg.Environment),
        CORS:                 middleware.CORSMiddleware(cfg),
        RateLimit:            middleware.RateLimitMiddleware(),
        Auth:                 authMiddleware.Handler(),
        BotAuth:              middleware.BotAuthMiddleware(),
        RequireOwner:         rbacMiddleware.RequireOwner(),
        RequirePermission:    rbacMiddleware.RequirePermission,
        RequireAnyPermission: rbacMiddleware.RequireAnyPermission,
        RequireMinRank:       rbacMiddleware.RequireMinRankLevel,
        RequireHigherRank:    rbacMiddleware.RequireHigherRank,
        RequireAdmin:         requireAdminRole(db),
    }

    return handlers, middlewares
}
```

## Dependencies Summary

```
┌─────────────────────────────────────────────────────────┐
│                    main.go                              │
│              InitDependencies() call                     │
└──────────────────────────┬────────────────────────────────┘
                           │
                           ▼
┌─────────────────────────────────────────────────────────┐
│           DATABASE REPOSITORIES (READ LAYER)            │
├─────────────────────────────────────────────────────────┤
│ • BillingRepository    (subscriptions, data access)     │
│ • FactionRepository    (faction lookup)                 │
│ • UserRepository       (user lookups)                   │
│ • TemplateRepository   (template count checks)          │
└──────────────────────────┬────────────────────────────────┘
                           │
          ┌────────────────┼────────────────┐
          ▼                ▼                ▼
    ┌──────────┐      ┌──────────┐    ┌──────────┐
    │ Billing  │      │ Feature  │    │   Auth   │
    │ Service  │      │   Gate   │    │ Service  │
    │ (Create  │      │ (Enforce │    │(Validate │
    │ checkout,│      │ limits)  │    │ JWT)     │
    │ webhooks)│      │          │    │          │
    └────┬─────┘      └────┬─────┘    └────┬─────┘
         │                 │              │
         │    ┌────────────┴──────────────┤
         │    │                          │
         ▼    ▼                          ▼
    ┌────────────────────────────────────────────┐
    │          HTTP HANDLERS                     │
    ├────────────────────────────────────────────┤
    │ • BillingHandler (checkout, webhook)       │
    │ • MemberHandler  (with CheckMemberLimit)   │
    │ • EventHandler   (with CheckEventLimit)    │
    │ • HubHandler     (with CheckHubAccess)     │
    │ • TemplateHandler(with CheckTemplate)      │
    └────────────────────────────────────────────┘
         │
         ▼
    ┌────────────────┐
    │  HTTP Requests │
    │  from Frontend │
    └────────────────┘
```

## Testing the Wiring

After updating the initialization, test that services are properly wired by checking:

1. **BillingHandler logs correctly**:
   - POST `/api/v1/billing/checkout` should return proper error messages
   - POST `/api/v1/billing/webhook` should log events

2. **FeatureGate enforces limits** (placeholder until integrated):
   - Check member limit before adding members
   - Check event type limit before creating events
   - Check hub access before creating hubs

3. **No compile errors**:
   ```bash
   go build ./cmd/server
   ```

## Common Mistakes to Avoid

1. ❌ **Wrong BillingService signature**:
   ```go
   // DON'T DO THIS
   billingService := service.NewBillingService(billingRepo, "webhook_secret")
   ```

2. ❌ **Missing FeatureGate initialization**:
   ```go
   // DON'T DO THIS - FeatureGate won't exist at runtime
   // (services that need it will panic)
   ```

3. ❌ **Not passing logger to BillingHandler**:
   ```go
   // DON'T DO THIS - Handler won't have logger for structured logging
   Billing: handler.NewBillingHandler(billingService),
   ```

4. ❌ **Forgetting FeatureGate in service constructors**:
   ```go
   // DON'T DO THIS - Service won't enforce tier limits
   templateService := service.NewTemplateService(templateRepo)
   ```

## Next Steps

After wiring:

1. ✅ Run `go build ./cmd/server` to verify compilation
2. ✅ Test billing checkout endpoint: `POST /api/v1/billing/checkout`
3. ✅ Test billing webhook: `POST /api/v1/billing/webhook` with test data
4. ✅ Integrate FeatureGate checks into member/event/hub/template services
5. ✅ Update database with subscription table (run migrations)
6. ✅ Configure Stripe environment variables (STRIPE_SECRET_KEY, STRIPE_WEBHOOK_SECRET, STRIPE_PRICE_PRO, STRIPE_PRICE_ENTERPRISE)

See [STRIPE_INTEGRATION_CHECKLIST.md](STRIPE_INTEGRATION_CHECKLIST.md) for full pre-deployment steps.
