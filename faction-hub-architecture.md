# Faction Hub — Project Architecture & Template Recommendations

## Architecture Overview

```
┌─────────────────┐     ┌─────────────────┐     ┌─────────────────┐
│   Next.js        │     │   Discord Bot    │     │   PostgreSQL    │
│   Dashboard      │     │   (TypeScript)   │     │   Database      │
│   (Frontend)     │     │                  │     │                 │
└────────┬────────┘     └────────┬────────┘     └────────┬────────┘
         │ JWT Auth               │ Service API Key       │
         │                        │                       │
         └────────┐  ┌───────────┘                       │
                   ▼  ▼                                   │
            ┌─────────────────┐                          │
            │   Go REST API    │◄─────────────────────────┘
            │   (Backend)      │   Only service with DB access
            │                  │   Env vars for credentials
            └─────────────────┘
```

**Security model**: The Go API is the ONLY service that touches the database. Both the
Discord bot and the Next.js frontend communicate exclusively through the Go API. Database
credentials live only in the Go backend's environment variables — never in any public repo.

---

## Monorepo Structure

```
faction-hub/
├── docker-compose.yml          # Orchestrates all services
├── docker-compose.dev.yml      # Dev overrides (hot reload, etc.)
├── .env.example                # Template for environment variables
├── .gitignore
├── README.md
│
├── apps/
│   ├── web/                    # Next.js frontend
│   ├── api/                    # Go REST API backend
│   └── bot/                    # Discord bot (TypeScript)
│
├── packages/                   # Shared code (if needed)
│   └── types/                  # Shared TypeScript types (bot ↔ web)
│
└── infra/
    ├── postgres/
    │   └── init.sql            # Initial DB schema / migrations
    └── nginx/                  # Reverse proxy config (optional)
```

---

## 1. Frontend — Next.js Dashboard

### Recommended Template

**Primary: `Kiranism/next-shadcn-dashboard-starter`**
- GitHub: https://github.com/Kiranism/next-shadcn-dashboard-starter
- Stack: Next.js 16 (App Router), TypeScript, Tailwind CSS v4, shadcn/ui
- Why this one:
  - Free & open source (MIT)
  - RBAC navigation system built-in (perfect for your rank-based permissions)
  - Pre-built data tables with server-side search, filter & pagination
  - Analytics overview page with charts (for your stats pages)
  - Dark/light theme support out of the box
  - Feature-based folder structure (scales well)
  - Uses Clerk for auth but easy to swap to NextAuth

**Runner-up: `arhamkhnz/next-shadcn-admin-dashboard`**
- GitHub: https://github.com/arhamkhnz/next-shadcn-admin-dashboard
- Same stack, more minimal — good if you want less to strip out

### Key Libraries to Add

| Purpose                  | Library                        |
|--------------------------|--------------------------------|
| Auth                     | NextAuth.js (Auth.js) v5       |
| Data fetching / caching  | TanStack Query (React Query)   |
| Forms                    | React Hook Form + Zod          |
| Tables                   | TanStack Table                 |
| Charts / Analytics       | Recharts                       |
| Discord embed preview    | Custom component (build it)    |
| State management         | Zustand (if needed)            |
| Date/time handling       | date-fns or dayjs              |
| Notifications/toasts     | sonner (already in shadcn)     |
| Billing/payments         | Stripe.js + @stripe/react      |

### Frontend File Tree

```
apps/web/
├── Dockerfile
├── Dockerfile.dev
├── next.config.ts
├── tailwind.config.ts
├── tsconfig.json
├── package.json
├── .env.local.example
│
├── public/
│   ├── favicon.ico
│   └── images/
│       └── logo.svg
│
├── src/
│   ├── app/                            # Next.js App Router
│   │   ├── layout.tsx                  # Root layout (providers, theme)
│   │   ├── page.tsx                    # Landing page / redirect
│   │   ├── globals.css                 # Tailwind + custom styles
│   │   │
│   │   ├── (auth)/                     # Auth route group (no sidebar)
│   │   │   ├── login/
│   │   │   │   └── page.tsx
│   │   │   ├── callback/
│   │   │   │   └── page.tsx            # Discord OAuth callback
│   │   │   └── layout.tsx              # Auth layout (centered card)
│   │   │
│   │   ├── (dashboard)/                # Dashboard route group (with sidebar)
│   │   │   ├── layout.tsx              # Dashboard shell (sidebar + header)
│   │   │   ├── page.tsx                # Dashboard home / overview
│   │   │   │
│   │   │   ├── faction/
│   │   │   │   ├── [factionId]/
│   │   │   │   │   ├── page.tsx        # Faction overview
│   │   │   │   │   ├── ranks/
│   │   │   │   │   │   └── page.tsx    # Rank management
│   │   │   │   │   ├── members/
│   │   │   │   │   │   └── page.tsx    # Member list + management
│   │   │   │   │   ├── events/
│   │   │   │   │   │   ├── page.tsx    # Event list
│   │   │   │   │   │   ├── [eventId]/
│   │   │   │   │   │   │   └── page.tsx
│   │   │   │   │   │   └── requests/
│   │   │   │   │   │       └── page.tsx
│   │   │   │   │   ├── templates/
│   │   │   │   │   │   ├── page.tsx    # Template overview
│   │   │   │   │   │   ├── embeds/
│   │   │   │   │   │   │   └── page.tsx
│   │   │   │   │   │   ├── containers/
│   │   │   │   │   │   │   └── page.tsx
│   │   │   │   │   │   └── text/
│   │   │   │   │   │       └── page.tsx
│   │   │   │   │   ├── moderation/
│   │   │   │   │   │   ├── page.tsx    # Punishments overview
│   │   │   │   │   │   ├── blacklist/
│   │   │   │   │   │   │   └── page.tsx
│   │   │   │   │   │   └── promolocks/
│   │   │   │   │   │       └── page.tsx
│   │   │   │   │   ├── stats/
│   │   │   │   │   │   └── page.tsx    # Analytics & stats
│   │   │   │   │   └── settings/
│   │   │   │   │       ├── page.tsx    # General faction settings
│   │   │   │   │       ├── welcome/
│   │   │   │   │       │   └── page.tsx
│   │   │   │   │       ├── events/
│   │   │   │   │       │   └── page.tsx # Event config
│   │   │   │   │       ├── permissions/
│   │   │   │   │       │   └── page.tsx
│   │   │   │   │       └── blacklist-config/
│   │   │   │   │           └── page.tsx
│   │   │   │   └── page.tsx            # Faction selector
│   │   │   │
│   │   │   ├── hub/
│   │   │   │   └── [hubId]/            # Same structure as faction
│   │   │   │       ├── page.tsx
│   │   │   │       ├── ranks/
│   │   │   │       ├── members/
│   │   │   │       ├── events/
│   │   │   │       ├── templates/
│   │   │   │       ├── moderation/
│   │   │   │       ├── stats/
│   │   │   │       └── settings/
│   │   │   │
│   │   │   ├── profile/
│   │   │   │   └── page.tsx            # User profile
│   │   │   │
│   │   │   └── billing/
│   │   │       └── page.tsx            # Stripe subscription page
│   │   │
│   │   └── api/                        # Next.js API routes
│   │       └── auth/
│   │           └── [...nextauth]/
│   │               └── route.ts        # NextAuth Discord provider
│   │
│   ├── components/
│   │   ├── ui/                         # shadcn/ui components
│   │   │   ├── button.tsx
│   │   │   ├── card.tsx
│   │   │   ├── dialog.tsx
│   │   │   ├── data-table.tsx
│   │   │   ├── dropdown-menu.tsx
│   │   │   └── ...
│   │   │
│   │   ├── layout/                     # Layout components
│   │   │   ├── sidebar.tsx
│   │   │   ├── header.tsx
│   │   │   ├── nav-item.tsx
│   │   │   ├── user-menu.tsx
│   │   │   └── theme-toggle.tsx
│   │   │
│   │   ├── discord-preview/            # Discord embed/container previewer
│   │   │   ├── embed-preview.tsx
│   │   │   ├── container-preview.tsx
│   │   │   ├── button-preview.tsx
│   │   │   └── discord-markdown.tsx
│   │   │
│   │   ├── ranks/
│   │   │   ├── rank-tree.tsx
│   │   │   ├── rank-card.tsx
│   │   │   ├── rank-form.tsx
│   │   │   └── promotion-path-editor.tsx
│   │   │
│   │   ├── events/
│   │   │   ├── event-card.tsx
│   │   │   ├── event-form.tsx
│   │   │   ├── event-calendar.tsx
│   │   │   └── rsvp-button-config.tsx
│   │   │
│   │   ├── templates/
│   │   │   ├── embed-builder.tsx       # Visual embed builder
│   │   │   ├── container-builder.tsx   # Visual container builder
│   │   │   ├── field-editor.tsx
│   │   │   └── json-import.tsx
│   │   │
│   │   ├── moderation/
│   │   │   ├── punishment-table.tsx
│   │   │   ├── blacklist-table.tsx
│   │   │   └── appeal-viewer.tsx
│   │   │
│   │   ├── stats/
│   │   │   ├── stats-card.tsx
│   │   │   ├── activity-chart.tsx
│   │   │   └── leaderboard.tsx
│   │   │
│   │   └── shared/
│   │       ├── loading.tsx
│   │       ├── error-boundary.tsx
│   │       ├── permission-gate.tsx     # RBAC wrapper component
│   │       ├── confirm-dialog.tsx
│   │       └── search-input.tsx
│   │
│   ├── lib/
│   │   ├── api-client.ts              # Axios/fetch wrapper for Go API
│   │   ├── auth.ts                    # NextAuth config
│   │   ├── utils.ts                   # General utilities
│   │   └── constants.ts               # App-wide constants
│   │
│   ├── hooks/
│   │   ├── use-faction.ts             # Faction data hooks
│   │   ├── use-ranks.ts
│   │   ├── use-events.ts
│   │   ├── use-stats.ts
│   │   ├── use-permissions.ts         # Permission checking
│   │   └── use-debounce.ts
│   │
│   ├── types/
│   │   ├── api.ts                     # API response types
│   │   ├── faction.ts
│   │   ├── user.ts
│   │   ├── rank.ts
│   │   ├── event.ts
│   │   ├── template.ts
│   │   └── stats.ts
│   │
│   ├── providers/
│   │   ├── auth-provider.tsx
│   │   ├── query-provider.tsx         # TanStack Query provider
│   │   └── theme-provider.tsx
│   │
│   └── config/
│       ├── nav.ts                     # Sidebar navigation config
│       ├── permissions.ts             # Permission definitions
│       └── site.ts                    # Site metadata
```

---

## 2. Backend — Go REST API

### Recommended Template

**Primary: `barekit/golang-boilerplate`**
- GitHub: https://github.com/barekit/golang-boilerplate
- Stack: Gin, GORM, PostgreSQL, JWT, Docker, Swagger
- Why this one:
  - Production-ready with clean architecture (handler → service → repository)
  - JWT auth middleware built-in (you'll validate NextAuth JWTs here)
  - RBAC middleware included
  - Docker + docker-compose ready
  - Swagger/OpenAPI documentation auto-generated
  - Uses Gin (fastest Go web framework, great community)
  - GORM for PostgreSQL (matches your schema well with uuid, JSONB)

**Runner-up: `vahiiiid/go-rest-api-boilerplate` (GRAB)**
- GitHub: https://github.com/vahiiiid/go-rest-api-boilerplate
- Same approach but includes Postman collection & deployment guides
- Good if you want more comprehensive documentation

**Alternative (no ORM): `alexmodrono/gin-restapi-template`**
- Uses raw pgx driver instead of GORM
- Better performance, more control, but more boilerplate per query
- Choose this if you want full SQL control

### Key Libraries

| Purpose                  | Library                         |
|--------------------------|----------------------------------|
| HTTP framework           | Gin                              |
| ORM                      | GORM (gorm.io/gorm)             |
| Database driver          | gorm.io/driver/postgres          |
| JWT validation           | golang-jwt/jwt/v5                |
| Config / env vars        | spf13/viper                      |
| API documentation        | swaggo/swag + gin-swagger        |
| Logging                  | uber-go/zap                      |
| Validation               | go-playground/validator          |
| Migrations               | golang-migrate/migrate           |
| Rate limiting            | ulule/limiter                    |
| CORS                     | gin-contrib/cors                 |
| Stripe billing           | stripe/stripe-go                 |
| Testing                  | stretchr/testify                 |

### Backend File Tree

```
apps/api/
├── Dockerfile
├── Dockerfile.dev
├── go.mod
├── go.sum
├── Makefile
├── .env.example
│
├── cmd/
│   └── server/
│       └── main.go                     # Entry point
│
├── docs/                               # Swagger generated docs
│   ├── docs.go
│   ├── swagger.json
│   └── swagger.yaml
│
├── internal/
│   ├── config/
│   │   └── config.go                   # Viper config loading
│   │
│   ├── database/
│   │   ├── database.go                 # DB connection & pool
│   │   └── migrations/
│   │       ├── 000001_create_users.up.sql
│   │       ├── 000001_create_users.down.sql
│   │       ├── 000002_create_factions.up.sql
│   │       ├── 000002_create_factions.down.sql
│   │       ├── 000003_create_faction_hubs.up.sql
│   │       ├── ...                     # One per table/feature
│   │       └── migrate.go             # Migration runner
│   │
│   ├── models/                         # GORM models (match your ERD)
│   │   ├── user.go                     # User
│   │   ├── faction.go                  # Faction
│   │   ├── faction_hub.go              # FactionHub
│   │   ├── faction_user.go             # FactionUser
│   │   ├── faction_hub_user.go         # FactionHubUser
│   │   ├── faction_hub_faction.go      # FactionHubFaction (join)
│   │   ├── rank.go                     # Rank
│   │   ├── rank_promotion.go           # RankPromotion
│   │   ├── rank_history.go             # RankHistory
│   │   ├── rank_permission.go          # RankPermission (join)
│   │   ├── permission.go               # Permission
│   │   ├── promo_lock.go               # PromoLock
│   │   ├── genre.go                    # Genre
│   │   ├── faction_genre.go            # FactionGenre
│   │   ├── faction_hub_genre.go        # FactionHubGenre
│   │   ├── user_stats.go              # UserStats
│   │   ├── user_daily_stats.go        # UserDailyStats
│   │   ├── faction_stats.go           # FactionStats
│   │   ├── faction_hub_stats.go       # FactionHubStats
│   │   ├── faction_hub_daily_stats.go # FactionHubDailyStats
│   │   ├── guild_daily_stats.go       # GuildDailyStats
│   │   ├── event.go                    # Event
│   │   ├── event_type.go              # EventType
│   │   ├── event_button.go            # EventButton
│   │   ├── event_rsvp.go             # EventRSVP
│   │   ├── event_log.go              # EventLog
│   │   ├── event_attendance.go        # EventAttendance
│   │   ├── event_request.go          # EventRequest
│   │   ├── embed_template.go          # EmbedTemplate
│   │   ├── text_template.go          # TextTemplate
│   │   ├── container_template.go      # ContainerTemplate
│   │   ├── welcome_config.go          # WelcomeConfig
│   │   ├── faction_config.go          # FactionConfig
│   │   ├── faction_hub_config.go      # FactionHubConfig
│   │   ├── pl5_blacklist.go           # PL5Blacklist
│   │   ├── pl5_blacklist_config.go    # PL5BlacklistConfig
│   │   ├── user_points.go            # UserPoints
│   │   ├── point_transaction.go       # PointTransaction
│   │   ├── promotion_threshold.go     # PromotionThreshold
│   │   ├── promotion_flag.go         # PromotionFlag
│   │   ├── punishment.go             # Punishment
│   │   ├── reaction_role.go          # ReactionRole
│   │   └── scheduled_message.go       # ScheduledMessage
│   │
│   ├── repository/                     # Data access layer
│   │   ├── user_repository.go
│   │   ├── faction_repository.go
│   │   ├── faction_hub_repository.go
│   │   ├── rank_repository.go
│   │   ├── event_repository.go
│   │   ├── template_repository.go
│   │   ├── stats_repository.go
│   │   ├── moderation_repository.go
│   │   ├── points_repository.go
│   │   └── billing_repository.go
│   │
│   ├── service/                        # Business logic layer
│   │   ├── auth_service.go            # JWT validation, Discord OAuth
│   │   ├── user_service.go
│   │   ├── faction_service.go
│   │   ├── faction_hub_service.go
│   │   ├── rank_service.go           # Promote, demote, lock logic
│   │   ├── event_service.go          # Event CRUD + logging
│   │   ├── template_service.go       # Embed/container/text templates
│   │   ├── stats_service.go          # Stats aggregation
│   │   ├── moderation_service.go     # Punishments, blacklists
│   │   ├── points_service.go         # Points + promotion flags
│   │   ├── welcome_service.go        # Welcome message config
│   │   ├── permission_service.go     # RBAC checks
│   │   └── billing_service.go        # Stripe integration
│   │
│   ├── handler/                        # HTTP handlers (controllers)
│   │   ├── auth_handler.go
│   │   ├── user_handler.go
│   │   ├── faction_handler.go
│   │   ├── faction_hub_handler.go
│   │   ├── rank_handler.go
│   │   ├── event_handler.go
│   │   ├── template_handler.go
│   │   ├── stats_handler.go
│   │   ├── moderation_handler.go
│   │   ├── points_handler.go
│   │   ├── welcome_handler.go
│   │   ├── billing_handler.go
│   │   └── health_handler.go
│   │
│   ├── middleware/
│   │   ├── auth.go                     # JWT validation middleware
│   │   ├── rbac.go                     # Role/permission checking
│   │   ├── cors.go                     # CORS config
│   │   ├── rate_limit.go              # Rate limiting
│   │   ├── logger.go                  # Request logging
│   │   ├── bot_auth.go                # Service API key auth (for bot)
│   │   └── recovery.go               # Panic recovery
│   │
│   ├── routes/
│   │   └── routes.go                  # All route definitions
│   │
│   └── dto/                           # Data Transfer Objects
│       ├── request/
│       │   ├── auth.go
│       │   ├── faction.go
│       │   ├── rank.go
│       │   ├── event.go
│       │   ├── template.go
│       │   └── moderation.go
│       └── response/
│           ├── auth.go
│           ├── faction.go
│           ├── rank.go
│           ├── event.go
│           ├── template.go
│           ├── stats.go
│           └── error.go
│
├── pkg/                                # Shared/public packages
│   ├── logger/
│   │   └── logger.go                  # Zap logger setup
│   ├── validator/
│   │   └── validator.go               # Custom validation rules
│   └── response/
│       └── response.go                # Standardized API responses
│
└── tests/
    ├── integration/
    │   ├── auth_test.go
    │   ├── faction_test.go
    │   └── event_test.go
    └── mocks/
        ├── user_repository_mock.go
        └── faction_repository_mock.go
```

---

## 3. API Route Design

```
# Authentication
POST   /api/v1/auth/discord          # Discord OAuth token exchange
POST   /api/v1/auth/refresh           # Refresh JWT token
GET    /api/v1/auth/me                # Get current user

# Users
GET    /api/v1/users/:userId
PATCH  /api/v1/users/:userId

# Factions
GET    /api/v1/factions               # List user's factions
POST   /api/v1/factions               # Create faction
GET    /api/v1/factions/:factionId
PATCH  /api/v1/factions/:factionId
DELETE /api/v1/factions/:factionId

# Faction Members
GET    /api/v1/factions/:factionId/members
GET    /api/v1/factions/:factionId/members/:userId
PATCH  /api/v1/factions/:factionId/members/:userId

# Ranks
GET    /api/v1/factions/:factionId/ranks
POST   /api/v1/factions/:factionId/ranks
PATCH  /api/v1/factions/:factionId/ranks/:rankId
DELETE /api/v1/factions/:factionId/ranks/:rankId
POST   /api/v1/factions/:factionId/ranks/promote    # Promote user
POST   /api/v1/factions/:factionId/ranks/demote      # Demote user

# Events
GET    /api/v1/factions/:factionId/events
POST   /api/v1/factions/:factionId/events
GET    /api/v1/factions/:factionId/events/:eventId
PATCH  /api/v1/factions/:factionId/events/:eventId
POST   /api/v1/factions/:factionId/events/:eventId/log    # /end-event
POST   /api/v1/factions/:factionId/events/:eventId/rsvp

# Event Requests
GET    /api/v1/factions/:factionId/event-requests
POST   /api/v1/factions/:factionId/event-requests
PATCH  /api/v1/factions/:factionId/event-requests/:requestId

# Templates
GET    /api/v1/factions/:factionId/templates/embeds
POST   /api/v1/factions/:factionId/templates/embeds
PATCH  /api/v1/factions/:factionId/templates/embeds/:id
DELETE /api/v1/factions/:factionId/templates/embeds/:id
# Same pattern for /templates/containers and /templates/text

# Config / Settings
GET    /api/v1/factions/:factionId/config
PATCH  /api/v1/factions/:factionId/config
GET    /api/v1/factions/:factionId/welcome
PATCH  /api/v1/factions/:factionId/welcome

# Moderation
GET    /api/v1/factions/:factionId/punishments
POST   /api/v1/factions/:factionId/punishments
GET    /api/v1/factions/:factionId/blacklist-config
PATCH  /api/v1/factions/:factionId/blacklist-config

# Points
GET    /api/v1/factions/:factionId/members/:userId/points
GET    /api/v1/factions/:factionId/promotion-flags

# Stats
GET    /api/v1/factions/:factionId/stats
GET    /api/v1/factions/:factionId/stats/daily

# Global (PL5 Blacklist)
GET    /api/v1/blacklist
POST   /api/v1/blacklist

# Billing
GET    /api/v1/billing/subscription
POST   /api/v1/billing/checkout
POST   /api/v1/billing/webhook         # Stripe webhook

# Hub routes mirror faction routes under /api/v1/hubs/:hubId/...

# Bot-only routes (service API key auth)
POST   /api/v1/bot/events/:eventId/log
POST   /api/v1/bot/stats/message
POST   /api/v1/bot/stats/voice
POST   /api/v1/bot/members/sync
```

---

## 4. Docker Compose

```yaml
# docker-compose.yml
version: '3.9'

services:
  postgres:
    image: postgres:16-alpine
    environment:
      POSTGRES_DB: factionhub
      POSTGRES_USER: ${DB_USER}
      POSTGRES_PASSWORD: ${DB_PASSWORD}
    ports:
      - "5432:5432"
    volumes:
      - pgdata:/var/lib/postgresql/data
      - ./infra/postgres/init.sql:/docker-entrypoint-initdb.d/init.sql

  api:
    build:
      context: ./apps/api
      dockerfile: Dockerfile
    environment:
      DB_HOST: postgres
      DB_PORT: 5432
      DB_USER: ${DB_USER}
      DB_PASSWORD: ${DB_PASSWORD}
      DB_NAME: factionhub
      JWT_SECRET: ${JWT_SECRET}
      BOT_API_KEY: ${BOT_API_KEY}
      STRIPE_SECRET_KEY: ${STRIPE_SECRET_KEY}
    ports:
      - "8080:8080"
    depends_on:
      - postgres

  web:
    build:
      context: ./apps/web
      dockerfile: Dockerfile
    environment:
      NEXT_PUBLIC_API_URL: http://api:8080
      NEXTAUTH_SECRET: ${NEXTAUTH_SECRET}
      DISCORD_CLIENT_ID: ${DISCORD_CLIENT_ID}
      DISCORD_CLIENT_SECRET: ${DISCORD_CLIENT_SECRET}
    ports:
      - "3000:3000"
    depends_on:
      - api

  bot:
    build:
      context: ./apps/bot
      dockerfile: Dockerfile
    environment:
      DISCORD_TOKEN: ${DISCORD_TOKEN}
      API_URL: http://api:8080
      BOT_API_KEY: ${BOT_API_KEY}
    depends_on:
      - api

volumes:
  pgdata:
```

---

## 5. Auth Flow

```
1. User clicks "Login with Discord" on Next.js dashboard
2. NextAuth redirects to Discord OAuth
3. Discord redirects back with auth code
4. NextAuth exchanges code for Discord tokens
5. NextAuth creates a session JWT containing:
   - Discord user ID
   - Discord username
   - Avatar URL
6. Frontend sends JWT in Authorization header to Go API
7. Go API validates JWT signature using shared secret
8. Go API looks up user in DB by Discord ID
9. Go API checks user's rank permissions for the requested action
10. Response sent back to frontend
```

**Bot auth is separate**: The Discord bot authenticates to the Go API using a static
service API key (set as `BOT_API_KEY` env var). This is checked by `bot_auth.go` middleware
on bot-only routes.

---

## 6. Summary of Recommendations

| Component    | Template / Starting Point                          | Key Tech                              |
|-------------|-----------------------------------------------------|---------------------------------------|
| Frontend    | Kiranism/next-shadcn-dashboard-starter              | Next.js 16, shadcn/ui, Tailwind, TS   |
| Backend     | barekit/golang-boilerplate                          | Gin, GORM, PostgreSQL, JWT, Docker     |
| Auth        | NextAuth.js v5 (Discord provider)                   | JWT tokens validated by Go API         |
| Bot → API   | HTTP calls with service API key                     | Axios/fetch with BOT_API_KEY header    |
| Database    | PostgreSQL 16 (your existing ERD)                   | GORM models + golang-migrate           |
| Billing     | Stripe Checkout + Customer Portal                   | stripe-go (backend), @stripe/react     |
| Deployment  | Docker Compose (all services)                       | Multi-stage builds for production      |
