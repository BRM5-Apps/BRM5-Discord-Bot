# Bot API Quick Reference

## Overview
9 bot-facing REST API endpoints under `/api/v1/bot/` for event tracking, stats recording, member management, and configuration access.

**Status**: ✅ COMPLETE  
**Authentication**: X-API-Key header  
**Rate Limit**: 100 req/min  

---

## Endpoints (9 Total)

### 1️⃣ Event Logging
```
POST /api/v1/bot/events/:eventId/log
```
**Actions**: `start`, `end`, `cancel`  
**Use**: Report event state changes with attendance  
**Request**: eventId (URL), action + attendees + timing (JSON)  

### 2️⃣ Message Stats
```
POST /api/v1/bot/stats/message
```
**Use**: Record user message activity  
**Request**: faction_id, user_id, channel_id  
**⚠️ Note**: Debounce on bot side (1x per minute max)  

### 3️⃣ Voice Stats
```
POST /api/v1/bot/stats/voice
```
**Use**: Record user voice channel time  
**Request**: faction_id, user_id, minutes  
**⚠️ Note**: Send every 5 minutes per active user  

### 4️⃣ Member Sync
```
POST /api/v1/bot/members/sync
```
**Use**: Sync guild member roster  
**Request**: faction_id, members[] array  
**Result**: Tracks created, updated, deactivated counts  

### 5️⃣ Member Join
```
POST /api/v1/bot/members/join
```
**Use**: Report new member, trigger welcome  
**Request**: faction_id, discord_id, username, avatar_url  

### 6️⃣ Member Leave
```
POST /api/v1/bot/members/leave
```
**Use**: Report member departure  
**Request**: faction_id, discord_id  

### 7️⃣ Faction Config
```
GET /api/v1/bot/factions/:factionId/config
```
**Use**: Fetch faction settings (channels, timezone, locale)  
**Response**: FactionConfig with all settings  

### 8️⃣ Embed Template
```
GET /api/v1/bot/factions/:factionId/templates/embed/:templateId
```
**Use**: Fetch message template for rendering  
**Response**: Template with render data  

### 9️⃣ Blacklist Check
```
POST /api/v1/bot/blacklist/check
```
**Use**: Check if user is banned  
**Request**: discord_id  
**Response**: is_blacklisted (bool), reason (string)  

---

## Authentication

**Required Header**:
```
X-API-Key: <BOT_API_KEY>
```

**Failure**: Returns 401 Unauthorized

---

## Error Codes

| Code | HTTP | Meaning |
|------|------|---------|
| `INVALID_EVENT_ID` | 400 | Bad UUID format |
| `INVALID_FACTION_ID` | 400 | Bad UUID format |
| `INVALID_TEMPLATE_ID` | 400 | Bad UUID format |
| `BOT_BAD_REQUEST` | 400 | Invalid JSON |
| `FACTION_NOT_FOUND` | 404 | Faction doesn't exist |
| `EVENT_NOT_FOUND` | 404 | Event doesn't exist |
| `TEMPLATE_NOT_FOUND` | 404 | Template doesn't exist |
| `USER_NOT_FOUND` | 404 | User doesn't exist |
| `BOT_*_FAILED` | 500 | Service error |

---

## Sample Requests

### Record Message
```bash
curl -X POST http://localhost:8080/api/v1/bot/stats/message \
  -H "X-API-Key: $BOT_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "faction_id": "550e8400-e29b-41d4-a716-446655440000",
    "user_id": "550e8400-e29b-41d4-a716-446655440001",
    "channel_id": "123456789"
  }'
```

### Check Blacklist
```bash
curl -X POST http://localhost:8080/api/v1/bot/blacklist/check \
  -H "X-API-Key: $BOT_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"discord_id": "123456789"}'
```

### Get Faction Config
```bash
curl http://localhost:8080/api/v1/bot/factions/550e8400-e29b-41d4-a716-446655440000/config \
  -H "X-API-Key: $BOT_API_KEY"
```

### Log Event
```bash
curl -X POST http://localhost:8080/api/v1/bot/events/550e8400-e29b-41d4-a716-446655440000/log \
  -H "X-API-Key: $BOT_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "action": "end",
    "attendees": [{
      "discord_id": "123456789",
      "joined_at": "2024-01-01T10:00:00Z",
      "left_at": "2024-01-01T11:00:00Z",
      "duration_minutes": 60
    }],
    "channel_id": 987654321,
    "started_at": "2024-01-01T10:00:00Z",
    "ended_at": "2024-01-01T11:00:00Z",
    "threshold": 80
  }'
```

---

## Implementation Files

| File | Lines | Purpose |
|------|-------|---------|
| `internal/handler/bot_handler.go` | 660+ | 9 endpoint handlers + repository interfaces |
| `internal/dto/request/bot.go` | 80 | 9 request types with validation |
| `internal/dto/response/bot.go` | 60 | 8 response types |
| `internal/routes/routes.go` | 3 changes | Route registration + dependency injection |

---

## Testing Commands

### Health Check
```bash
curl http://localhost:8080/health
```

### Test Auth (should fail)
```bash
curl http://localhost:8080/api/v1/bot/stats/message
# Expected: 401 Unauthorized
```

### Test Stats (should succeed)
```bash
curl -X POST http://localhost:8080/api/v1/bot/stats/voice \
  -H "X-API-Key: test-key" \
  -H "Content-Type: application/json" \
  -d '{
    "faction_id": "550e8400-e29b-41d4-a716-446655440000",
    "user_id": "550e8400-e29b-41d4-a716-446655440001",
    "minutes": 5
  }'
# Expected: 200 {success: true, data: {recorded: true}}
```

### Test Rate Limit
```bash
# Send 101 requests in 1 minute, expect 101st to return 429
for i in {1..101}; do
  curl -X POST http://localhost:8080/api/v1/bot/stats/voice \
    -H "X-API-Key: test-key" \
    -H "Content-Type: application/json" \
    -d '{...}' &
done
```

---

## Common Issues

| Issue | Solution |
|-------|----------|
| 401 Unauthorized | Check X-API-Key header is set correctly |
| 404 Not Found | Verify UUID format (use lowercase with hyphens) |
| 400 Bad Request | Check JSON syntax in request body |
| Rate limit hit | Implement exponential backoff, batch requests |
| Event not found | Verify event_id exists in database |
| User not found | Check discord_id is valid and user was created |

---

## Bot Integration Example (TypeScript)

```typescript
const botApi = axios.create({
  baseURL: 'http://api.faction-hub.com/api/v1',
  headers: {
    'X-API-Key': process.env.BOT_API_KEY,
  },
});

// Record message activity
async function recordMessage(factionId: string, userId: string, channelId: string) {
  try {
    await botApi.post('/bot/stats/message', {
      faction_id: factionId,
      user_id: userId,
      channel_id: channelId,
    });
  } catch (error) {
    console.error('Failed to record message', error);
  }
}

// Record voice activity (every 5 minutes)
async function recordVoice(factionId: string, userId: string) {
  try {
    await botApi.post('/bot/stats/voice', {
      faction_id: factionId,
      user_id: userId,
      minutes: 5,
    });
  } catch (error) {
    console.error('Failed to record voice', error);
  }
}

// Check if user is blacklisted
async function checkBlacklist(discordId: string): Promise<boolean> {
  try {
    const response = await botApi.post('/bot/blacklist/check', {
      discord_id: discordId,
    });
    return response.data.data.is_blacklisted;
  } catch (error) {
    console.error('Failed to check blacklist', error);
    return false; // Safe default
  }
}

// Report new member
async function onMemberJoin(member: GuildMember) {
  try {
    await botApi.post('/bot/members/join', {
      faction_id: FACTION_ID,
      discord_id: member.id,
      username: member.user.username,
      avatar_url: member.user.avatarURL() || '',
    });
  } catch (error) {
    console.error('Failed to report member join', error);
  }
}

// Sync members (every 30 minutes)
async function syncMembers(guild: Guild) {
  try {
    await botApi.post('/bot/members/sync', {
      faction_id: FACTION_ID,
      members: Array.from(guild.members.cache.values()).map(m => ({
        discord_id: m.id,
        username: m.user.username,
        avatar_url: m.user.avatarURL() || '',
        roles: Array.from(m.roles.cache.keys()),
      })),
    });
  } catch (error) {
    console.error('Failed to sync members', error);
  }
}
```

---

## Deployment Checklist

- [ ] Set BOT_API_KEY environment variable
- [ ] Run database migrations
- [ ] Compile: `go build ./cmd/server`
- [ ] Test endpoints with curl
- [ ] Verify rate limiting (send 101 requests in 1 minute)
- [ ] Monitor logs for errors
- [ ] Update bot to send requests to endpoints
- [ ] Load test under expected traffic

---

## Rate Limit Tiers

| Endpoint | Limit | Notes |
|----------|-------|-------|
| `POST /stats/message` | 100/min | Debounce at 1x/min per user per channel |
| `POST /stats/voice` | 100/min | Send every 5 minutes per user |
| `POST /members/sync` | 100/min | Run every 30 minutes per guild |
| `POST /events/:eventId/log` | 100/min | Infrequent (one per event) |
| Other endpoints | 100/min | Fetch endpoints (caching recommended) |

**⚠️ Note**: Stats endpoints may hit limit with high-traffic guild. Implement local batching.

---

## Documentation

- Full reference: [BOT_API_ENDPOINTS.md](BOT_API_ENDPOINTS.md)
- Implementation: [BOT_API_IMPLEMENTATION_COMPLETE.md](BOT_API_IMPLEMENTATION_COMPLETE.md)
- Testing: [BOT_INTEGRATION_CHECKLIST.md](BOT_INTEGRATION_CHECKLIST.md)
- Security: [BOT_API_SECURITY_ASSESSMENT.md](BOT_API_SECURITY_ASSESSMENT.md)
- Files: [BOT_API_FILE_INVENTORY.md](BOT_API_FILE_INVENTORY.md)

