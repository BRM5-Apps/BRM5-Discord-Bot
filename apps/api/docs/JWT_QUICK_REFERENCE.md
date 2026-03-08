# JWT Authentication Quick Reference

## Configuration

### Environment Variables Required

```bash
# Shared secret with Next.js (MUST match NEXTAUTH_SECRET in Next.js .env)
NEXTAUTH_SECRET=your-nextauth-secret

# API token signing secret
JWT_SECRET=your-api-jwt-secret

# Bot API key for /api/v1/bot/* endpoints
BOT_API_KEY=your-bot-api-key

# Token expiration time (minutes)
API_TOKEN_EXPIRATION=15
```

### Generate Secure Secrets

```bash
# Generate a 32-byte random secret
openssl rand -hex 32

# Or use python
python3 -c "import secrets; print(secrets.token_hex(32))"
```

## Authentication Flow

### 1. Frontend Sends NextAuth JWT

```javascript
// In Next.js/React
const response = await fetch('http://localhost:8080/api/v1/auth/discord', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({
    code: nextAuthSession.accessToken // or the NextAuth JWT
  })
});

const { token, user } = await response.json();

// Store token in httpOnly cookie or secure storage
localStorage.setItem('api_token', token);
```

### 2. Use API Token for Subsequent Requests

```javascript
// All protected endpoints require Authorization header
const response = await fetch('http://localhost:8080/api/v1/users/me', {
  method: 'GET',
  headers: {
    'Authorization': `Bearer ${apiToken}`
  }
});
```

### 3. Refresh Expired Token

```javascript
// When token is about to expire
const response = await fetch('http://localhost:8080/api/v1/auth/refresh', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({
    token: oldToken
  })
});

const { token: newToken } = await response.json();
localStorage.setItem('api_token', newToken);
```

## GoAPI Endpoints

### POST /auth/discord
**Purpose:** Validate NextAuth JWT and issue API token

**Request:**
```json
{
  "code": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

**Response:**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "discord_id": "123456789",
    "username": "username",
    "avatar_url": "https://..."
  }
}
```

### POST /auth/refresh
**Purpose:** Refresh API token

**Request:**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

**Response:**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

### GET /auth/me
**Purpose:** Get current authenticated user

**Headers:**
```
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

**Response:**
```json
{
  "user": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "discord_id": "123456789",
    "username": "username",
    "avatar_url": "https://..."
  }
}
```

## Testing Authentication Locally

### 1. Start the API

```bash
cd apps/api
go run cmd/server/main.go
```

### 2. Create a NextAuth JWT for Testing

```bash
# Install jwt-cli
npm install -g jwt-cli

# Create test JWT
jwt encode -s "your-nextauth-secret" '{
  "sub": "test-discord-user-123",
  "name": "testuser",
  "picture": "https://example.com/avatar.jpg",
  "iat": '$(date +%s)',
  "exp": '$(($(date +%s) + 86400))'
}'
```

### 3. Test /auth/discord Endpoint

```bash
curl -X POST http://localhost:8080/api/v1/auth/discord \
  -H "Content-Type: application/json" \
  -d '{
    "code": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
  }'
```

### 4. Use Returned Token for Protected Endpoints

```bash
curl -X GET http://localhost:8080/api/v1/auth/me \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

## Code Examples

### AuthService Usage

```go
import "github.com/faction-hub/api/internal/service"

// Create service
authService := service.NewAuthService(
    userRepo,
    logger,
    jwtSecret,    // JWT_SECRET
    nextAuthSecret, // NEXTAUTH_SECRET
    botAPIKey,    // BOT_API_KEY
    15,           // token expiration minutes
)

// Validate NextAuth JWT from frontend
nextAuthClaims, err := authService.ValidateNextAuthJWT(token)
if err != nil {
    // Handle error
}

// Create or update user
user, err := authService.GetOrCreateUser(
    nextAuthClaims.Sub,
    nextAuthClaims.Name,
    nextAuthClaims.Picture,
)

// Issue API token
apiToken, err := authService.IssueAPIToken(user)

// Validate API token
claims, err := authService.ValidateJWT(apiToken)

// Refresh token
newToken, err := authService.RefreshToken(claims)
```

### Middleware Usage

```go
// In routes.go, protected endpoints use middleware
protected := v1.Group("")
protected.Use(middleware.Auth) // JWTAuthMiddleware

// Now all handlers in this group have:
// c.Get("user_id")    // User UUID
// c.Get("discord_id") // Discord user ID
// c.Get("username")   // Username
// c.Get("jwt_exp")    // Token expiration time
// c.Get("jwt_iat")    // Token issued at time
```

## Error Codes & HTTP Status

| Error Code | HTTP | Meaning | Action |
|-----------|------|---------|--------|
| `AUTH_NEXTAUTH_INVALID` | 401 | NextAuth JWT validation failed | Resend from frontend |
| `AUTH_TOKEN_INVALID` | 401 | API token validation failed | Refresh or re-authenticate |
| `AUTH_CLAIMS_INVALID` | 401 | Token claims are invalid | Re-authenticate |
| `BOT_API_KEY_INVALID` | 401 | Bot API key is wrong | Check environment variable |
| `USER_DISCORD_ID_REQUIRED` | 400 | Missing Discord ID in claims | Update NextAuth config |
| `AUTH_TOKEN_REQUIRED` | 401 | Missing Authorization header | Add Authorization header |
| `AUTH_BAD_REQUEST` | 400 | Invalid request body | Check JSON format |

## Security Checklist

- [ ] `NEXTAUTH_SECRET` matches Next.js .env value
- [ ] `JWT_SECRET` is a strong random string (32+ bytes)
- [ ] `BOT_API_KEY` is configured for bot endpoints
- [ ] API tokens have short expiration (15-60 minutes recommended)
- [ ] NextAuth is configured with Discord OAuth provider
- [ ] CORS is configured for allowed origins
- [ ] HTTPS is enforced in production
- [ ] Rate limiting is enabled on auth endpoints
- [ ] Request IDs are logged for debugging
- [ ] Token content is never logged

## Common Issues

### Token Always Invalid

1. Check `JWT_SECRET` is set and consistent
2. Verify token hasn't expired (check `exp` claim)
3. Confirm Authorization header format: `Authorization: Bearer <token>`

### NextAuth JWT Validation Fails

1. Verify `NEXTAUTH_SECRET` matches Next.js environment
2. Check NextAuth is using HS256 algorithm
3. Confirm NextAuth JWT has `sub`, `name`, `picture` claims
4. Check token hasn't expired

### User Not Created

1. Verify database connection is working
2. Check Discord ID is being extracted correctly
3. Review database migration was applied
4. Check user repository implementation

## Next Steps

1. Review [JWT_AUTH_FLOW.md](./JWT_AUTH_FLOW.md) for detailed architecture
2. Check [auth_handler_test.go](../internal/handler/auth_handler_test.go) for examples
3. Review [auth_service_test.go](../internal/service/auth_service_test.go) for test patterns
4. Update your Next.js frontend to send NextAuth JWT to /auth/discord endpoint
