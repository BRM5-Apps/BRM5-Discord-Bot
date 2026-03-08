# JWT Authentication Flow Implementation

## Architecture Overview

This implementation provides a **two-tier JWT authentication system**:

1. **NextAuth JWT Validation** - Validates JWTs from Next.js frontend (created by NextAuth.js Discord OAuth)
2. **API Token Issuance** - Issues short-lived API tokens for subsequent API calls

## Components

### 1. **Configuration** (`internal/config/config.go`)

Required environment variables:

```bash
# NextAuth JWT validation secret (from your Next.js .env)
NEXTAUTH_SECRET=your-nextauth-secret-key

# JWT signing secret for our API tokens
JWT_SECRET=your-api-jwt-secret-key

# Bot Discord API key for bot-only endpoints
BOT_API_KEY=your-bot-api-key

# API token expiration in minutes (default: 15)
API_TOKEN_EXPIRATION=15
```

### 2. **AuthService** (`internal/service/auth_service.go`)

Core authentication business logic:

```go
type AuthService interface {
    // Validate NextAuth JWT from frontend (Discord OAuth)
    ValidateNextAuthJWT(tokenString string) (*NextAuthClaims, error)
    
    // Validate our own API token
    ValidateJWT(tokenString string) (*Claims, error)
    
    // Validate bot API key
    ValidateBotAPIKey(key string) error
    
    // Create or update user in database
    GetOrCreateUser(discordID, username, avatarURL string) (*models.User, error)
    
    // Issue new API token for authenticated user
    IssueAPIToken(user *models.User) (string, error)
    
    // Refresh existing API token
    RefreshToken(claims *Claims) (string, error)
}
```

**Security Features:**
- Validates JWT signature using HMAC
- Prevents algorithm substitution attacks
- Uses constant-time comparison for API key validation
- Never logs token content (only logs validation failures)
- 10-second timeout on database operations

### 3. **JWT Middleware** (`internal/middleware/auth.go`)

Protects dashboard endpoints:

```go
// Usage in routes:
protected := v1.Group("")
protected.Use(middleware.Auth) // Our JWT middleware

protected.GET("/users/:userId", handlers.Users.GetUser)
protected.GET("/factions", handlers.Factions.ListUserFactions)
// ... other protected endpoints
```

**Flow:**
1. Extracts "Bearer <token>" from Authorization header
2. Validates token signature with JWT_SECRET
3. Ensures user exists in database (creates if needed)
4. Sets context values: user_id, discord_id, username, jwt_exp, jwt_iat
5. Returns 401 if validation fails

### 4. **Auth Handler** (`internal/handler/auth_handler.go`)

HTTP endpoints for token management:

#### POST `/auth/discord` - Initial Authentication
Validates NextAuth JWT from frontend and issues API token.

**Request:**
```json
{
  "code": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```
(The "code" field contains the NextAuth JWT)

**Response (200 OK):**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "discord_id": "123456789",
    "username": "testuser",
    "avatar_url": "https://cdn.discordapp.com/avatars/..."
  }
}
```

**Instance Errors:**
- `400 AUTH_BAD_REQUEST` - Invalid request body
- `401 AUTH_NEXTAUTH_INVALID` - NextAuth JWT validation failed
- `401 AUTH_USER_SYNC_FAILED` - Database sync failed
- `401 AUTH_TOKEN_ISSUE_FAILED` - Token generation failed

#### POST `/auth/refresh` - Refresh Token
Renews an expiring API token.

**Request:**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

**Response (200 OK):**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

#### GET `/auth/me` - Current User
Returns authenticated user profile.

**Headers:**
```
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

**Response (200 OK):**
```json
{
  "user": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "discord_id": "123456789",
    "username": "testuser",
    "avatar_url": "https://cdn.discordapp.com/avatars/..."
  }
}
```

## Authentication Flow Diagram

```
┌─────────────┐
│   Frontend  │ (Next.js + NextAuth.js)
└──────┬──────┘
       │
       │ 1. User logs in with Discord OAuth
       │    NextAuth creates JWT
       │
       ▼
  ┌─────────────────┐
  │ POST /auth/discord
  │ code: NextAuthJWT
  └────────┬────────┘
           │
           │ 2. Go API validates NextAuth JWT
           │    (using NEXTAUTH_SECRET)
           │
           ▼
    ┌──────────────────────┐
    │ AuthService validates │
    │ NextAuth JWT signature│
    └──────────┬───────────┘
               │
               │ 3. Extract claims (sub, name, picture)
               │
               ▼
    ┌──────────────────────┐
    │ GetOrCreateUser      │
    │ - Create or update   │
    │   user in database   │
    └──────────┬───────────┘
               │
               │ 4. IssueAPIToken
               │    - Sign JWT with JWT_SECRET
               │    - 15 min expiration
               │
               ▼
    ┌──────────────────────┐
    │ Return API Token &   │
    │ User Profile         │
    └──────────┬───────────┘
               │
               │ 5. Frontend stores token in
               │    Authorization header
               │
               ▼
    ┌──────────────────────┐
    │ Protected Endpoints  │
    │ (use JWT middleware) │
    │ - GET /factions      │
    │ - PATCH /settings    │
    │ - etc.               │
    └──────────┬───────────┘
               │
               │ 6. Validate API JWT
               │    - Verify signature
               │    - Check expiration
               │    - Ensure user exists
               │
               ▼
            Success
```

## Error Handling

All authentication errors return standardized JSON responses:

```json
{
  "code": "AUTH_TOKEN_INVALID",
  "message": "invalid or expired token",
  "http_status": 401
}
```

### Error Codes

| Code | HTTP | Meaning |
|------|------|---------|
| `AUTH_NEXTAUTH_REQUIRED` | 401 | NextAuth JWT is missing |
| `AUTH_NEXTAUTH_INVALID` | 401 | NextAuth JWT validation failed |
| `AUTH_ALGORITHM_INVALID` | 401 | JWT signed with invalid algorithm |
| `AUTH_TOKEN_REQUIRED` | 401 | API token is missing |
| `AUTH_TOKEN_INVALID` | 401 | API token validation failed |
| `AUTH_CLAIMS_INVALID` | 401 | JWT claims are invalid |
| `BOT_API_KEY_INVALID` | 401 | Discord bot API key is invalid |
| `USER_DISCORD_ID_REQUIRED` | 400 | Discord user ID is missing |
| `USER_LOOKUP_FAILED` | 500 | Database lookup error |
| `USER_CREATE_FAILED` | 500 | Database create error |
| `USER_UPDATE_FAILED` | 500 | Database update error |

## Security Considerations

### 1. Token Storage
- **Frontend:** Store API token in httpOnly cookie or secure storage (NOT localStorage for sensitive environments)
- **Backend:** Never log token content, only validation errors

### 2. Token Expiration
- **NextAuth JWT:** Typically 30 days (configured in Next.js)
- **API Token:** 15 minutes (configurable via `API_TOKEN_EXPIRATION`)
- Implement refresh token rotation if needed

### 3. CORS
Protected by `CORSMiddleware`:
```go
v1 := r.Group("/api/v1")
useIfNotNil(r, mw.CORS) // CORS applied globally
```

### 4. Rate Limiting
Authentication endpoints have stricter rate limits:
```go
auth := v1.Group("/auth")
useIfNotNil(auth, mw.RateLimit) // Rate limited
```

### 5. Bot Authentication
Separate authentication for Discord bot:
```go
bot := v1.Group("/bot")
useIfNotNil(bot, mw.BotAuth) // Uses API key validation
```

## Testing

### Run JWT Service Tests
```bash
cd apps/api
go test -v ./internal/service -run TestValidateNextAuthJWT
go test -v ./internal/service -run TestIssueAPIToken
go test -v ./internal/service -run TestValidateJWT
```

### Run Auth Handler Tests
```bash
go test -v ./internal/handler -run TestDiscordAuth
go test -v ./internal/handler -run TestRefreshToken
go test -v ./internal/handler -run TestMe
```

### Example Test
```go
func TestDiscordAuth_Success(t *testing.T) {
    mockAuth := new(MockAuthService)
    handler := NewAuthHandler(mockAuth)
    
    // Setup expectations
    mockAuth.On("ValidateNextAuthJWT", "valid_token").
        Return(&NextAuthClaims{...}, nil)
    mockAuth.On("GetOrCreateUser", ...).
        Return(&User{...}, nil)
    mockAuth.On("IssueAPIToken", ...).
        Return("new_api_token", nil)
    
    // Execute
    w := httptest.NewRecorder()
    c, _ := gin.CreateTestContext(w)
    // ... set request ...
    handler.DiscordAuth(c)
    
    // Assert
    assert.Equal(t, http.StatusOK, w.Code)
    assert.Contains(t, w.Body.String(), "new_api_token")
}
```

## Monitoring & Logging

### What Gets Logged
- ✅ Validation failures (no token content)
- ✅ Database operation errors
- ✅ User creation/update operations
- ✅ Request processing time

### What Never Gets Logged
- ❌ JWT token content
- ❌ API keys
- ❌ User passwords or sensitive claims
- ❌ Full error messages that might leak secrets

### Log Levels
```go
authService.log.Debug("nextauth jwt validation failed")      // No token details
authService.log.Error("failed to create user", zap.Error(err)) // Sanitized error
```

## Troubleshooting

### "Invalid or expired token"
1. Check `JWT_SECRET` matches between services
2. Verify token hasn't exceeded 15-minute expiration
3. Confirm Authorization header format: `Bearer <token>`

### "Invalid NextAuth JWT"
1. Verify `NEXTAUTH_SECRET` matches Next.js env
2. Confirm NextAuth is using HS256 algorithm
3. Check NextAuth claims include `sub`, `name`, `picture`

### "Unable to resolve authenticated user"
1. Verify user exists in database
2. Check Discord ID is being extracted correctly
3. Review database connectivity

### "Invalid authorization format"
Only accept: `Authorization: Bearer <token>`
Not: `Authorization: <token>` or `Authorization: Token <token>`

## Deployment Checklist

- [ ] Set `NEXTAUTH_SECRET` environment variable
- [ ] Set `JWT_SECRET` to strong random value
- [ ] Set `BOT_API_KEY` for Discord bot
- [ ] Configure `API_TOKEN_EXPIRATION` (recommend 15-60 minutes)
- [ ] Enable CORS for allowed frontend origins
- [ ] Review rate limiting settings
- [ ] Set up log aggregation (never store tokens)
- [ ] Test token refresh flow
- [ ] Test bot API key validation
- [ ] Document token expiration for frontend team
