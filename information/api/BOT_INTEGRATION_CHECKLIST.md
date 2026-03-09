# Bot API Integration Checklist

## Pre-Deployment

### Configuration
- [ ] Set `BOT_API_KEY` environment variable
- [ ] Verify `X-API-Key` header value matches across bot and API
- [ ] Update `.env` file with bot API key if needed

### Code Review
- [ ] Review `internal/handler/bot_handler.go` for business logic correctness
- [ ] Verify service method signatures match actual implementations
- [ ] Check repository interfaces are implemented
- [ ] Ensure error codes map to correct HTTP status codes

### Database
- [ ] Run migrations: `go run cmd/server/main.go migrate`
- [ ] Verify all required tables exist:
  - `users` - User profiles
  - `factions` - Guild/faction data
  - `faction_configs` - Extended config per faction
  - `events` - Event records
  - `event_attendance` - Attendance tracking
  - `user_stats` - Activity tracking (messages, voice)
  - `embed_templates` - Message templates
  - `blacklist` - Moderation blacklist

### Service Implementation
- [ ] Verify EventService has these methods:
  - `StartEvent(ctx, eventID, actorID)`
  - `LogEventCompletion(ctx, eventID, actorID, vcChannelID, startAt, endAt, thresholdPercent, attendees)`
  - `CancelEvent(ctx, eventID, reason)`
  - `GetEvent(ctx, eventID)`

- [ ] Verify StatsService has these methods:
  - `RecordMessage(ctx, factionID, userID)`
  - `RecordVoiceMinutes(ctx, factionID, userID, minutes)`

- [ ] Verify UserService has these methods:
  - `FindByDiscordID(ctx, discordID) (*User, error)`
  - `CreateUser(ctx, user)`
  - `UpdateUser(ctx, user)`

- [ ] Verify WelcomeService has:
  - `ProcessNewMember(ctx, factionID, userID)`

- [ ] Verify ModerationService has:
  - `CheckBlacklist(ctx, discordID) (*BlacklistEntry, error)`

---

## Compilation & Testing

### Build
```bash
cd apps/api
go mod tidy
go build ./cmd/server
```
Expected: Binary compiles with no errors

### Test Startup
```bash
go run cmd/server/main.go
```
Expected: Server starts on port 8080, logs "listening on :8080"

### Health Check
```bash
curl http://localhost:8080/health
```
Expected: `{"status":"ok"}`

---

## API Testing

### Auth Test
```bash
# This should fail (missing key)
curl -X POST http://localhost:8080/api/v1/bot/stats/message \
  -H "Content-Type: application/json" \
  -d '{"faction_id":"550e8400-e29b-41d4-a716-446655440000","user_id":"550e8400-e29b-41d4-a716-446655440001"}'
# Expected: 401 Unauthorized

# This should succeed
curl -X POST http://localhost:8080/api/v1/bot/stats/message \
  -H "Content-Type: application/json" \
  -H "X-API-Key: your-bot-api-key" \
  -d '{
    "faction_id":"550e8400-e29b-41d4-a716-446655440000",
    "user_id":"550e8400-e29b-41d4-a716-446655440001",
    "channel_id":"123456789"
  }'
# Expected: 200 {success: true, data: {recorded: true}}
```

### Endpoint Tests

**1. Blacklist Check (Easiest test - no dependencies)**
```bash
curl -X POST http://localhost:8080/api/v1/bot/blacklist/check \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $BOT_API_KEY" \
  -d '{"discord_id":"123456789"}'
# Expected: 200 {success: true, data: {is_blacklisted: false}}
```

**2. Get Faction Config**
```bash
curl http://localhost:8080/api/v1/bot/factions/550e8400-e29b-41d4-a716-446655440000/config \
  -H "X-API-Key: $BOT_API_KEY"
# Expected: 200 with faction config or 404 if not found
```

**3. Record Stats**
```bash
curl -X POST http://localhost:8080/api/v1/bot/stats/voice \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $BOT_API_KEY" \
  -d '{
    "faction_id":"550e8400-e29b-41d4-a716-446655440000",
    "user_id":"550e8400-e29b-41d4-a716-446655440001",
    "minutes":5
  }'
# Expected: 200 {success: true, data: {recorded: true}}
```

---

## Bot Integration

### Setup

1. **Install Dependencies** (Node.js bot)
```bash
cd apps/bot
npm install
```

2. **Configure Bot**
```typescript
const API_BASE = 'https://api.faction-hub.com/api/v1';
const BOT_API_KEY = process.env.BOT_API_KEY;

const botApi = axios.create({
  baseURL: API_BASE,
  headers: {
    'X-API-Key': BOT_API_KEY,
    'Content-Type': 'application/json',
  },
});
```

### Sample Implementation
```typescript
// Record when member joins
async function onMemberJoin(member: GuildMember) {
  try {
    await botApi.post('/bot/members/join', {
      faction_id: FACTION_ID,
      discord_id: member.id,
      username: member.user.username,
      avatar_url: member.user.avatarURL(),
    });
  } catch (error) {
    logger.error('Failed to report member join', { error });
  }
}

// Record message activity (debounced)
async function onMessage(message: Message) {
  if (message.author.bot) return;
  
  const key = `${message.authorID}:${message.channelID}`;
  const now = Date.now();
  
  // Only record once per minute per user per channel
  if (!lastMessageTime[key] || now - lastMessageTime[key] > 60000) {
    try {
      await botApi.post('/bot/stats/message', {
        faction_id: FACTION_ID,
        user_id: getUserUUID(message.authorID),
        channel_id: message.channelID,
      });
      lastMessageTime[key] = now;
    } catch (error) {
      logger.warn('Failed to record message stat', { error });
    }
  }
}

// Record voice activity (every 5 minutes)
async function onVoiceInterval(userId: string, factionId: string) {
  try {
    await botApi.post('/bot/stats/voice', {
      faction_id: factionId,
      user_id: userId,
      minutes: 5,
    });
  } catch (error) {
    logger.warn('Failed to record voice stat', { error });
  }
}

// Sync members on startup and periodically
async function syncMembers(guild: Guild) {
  try {
    const members = Array.from(guild.members.cache.values());
    await botApi.post('/bot/members/sync', {
      faction_id: FACTION_ID,
      members: members.map(m => ({
        discord_id: m.id,
        username: m.user.username,
        avatar_url: m.user.avatarURL() || '',
        roles: Array.from(m.roles.cache.keys()),
      })),
    });
  } catch (error) {
    logger.error('Failed to sync members', { error });
  }
}

// Check blacklist on member join
async function checkMemberBlacklist(discordId: string): Promise<boolean> {
  try {
    const response = await botApi.post('/bot/blacklist/check', {
      discord_id: discordId,
    });
    return response.data.data.is_blacklisted;
  } catch (error) {
    logger.error('Failed to check blacklist', { error });
    return false; // Safe default: allow if check fails
  }
}

// Log event completion
async function onEventComplete(eventId: string, event: Event) {
  try {
    const attendees = event.attendees.map(att => ({
      discord_id: att.discordId,
      joined_at: att.joinedAt,
      left_at: att.leftAt,
      duration_minutes: Math.floor(
        (att.leftAt - att.joinedAt) / 1000 / 60
      ),
    }));
    
    await botApi.post(`/bot/events/${eventId}/log`, {
      action: 'end',
      attendees,
      channel_id: event.voiceChannelId,
      started_at: event.startedAt,
      ended_at: event.endedAt,
      threshold: 80, // 80% attendance = eligible for points
    });
  } catch (error) {
    logger.error('Failed to log event', { error });
  }
}
```

---

## Monitoring

### Logs to Watch For

**Success Indicators**:
- "API server started" - Server running
- "Bot auth validated" (debug logs) - Auth middleware working
- No "undefined method" errors - All dependencies injected

**Issues to Monitor**:
- `user not found` errors - Check FindByDiscordID implementation
- `faction not found` errors - Verify faction exists in database
- `service timeout` errors - Check database performance
- `rate limit exceeded` - Bot is sending too fast (implement backoff)

### Metrics to Track
```go
// In logs, look for:
// - Response times for each endpoint (should be <100ms)
// - Error rates (should be <1%)
// - Rate limit hits (if consistently high, implement backoff in bot)
```

### Database Queries to Verify

```sql
-- Check user was created
SELECT * FROM users WHERE discord_id = '123456789';

-- Check faction config exists
SELECT * FROM faction_configs WHERE faction_id = '...';

-- Check stats recorded
SELECT * FROM user_stats WHERE user_id = '...' ORDER BY created_at DESC LIMIT 5;

-- Check event attendance
SELECT * FROM event_attendance WHERE event_id = '...' ORDER BY created_at DESC;
```

---

## Troubleshooting

### Error: "undefined method"
**Cause**: Service method doesn't exist
**Fix**: 
1. Check service interface in `internal/service/`
2. Verify method name matches exactly (case-sensitive)
3. Check method signature: parameters and return types

### Error: "FACTION_NOT_FOUND" on config fetch
**Cause**: Faction ID doesn't exist
**Fix**:
1. Create test faction in database: `INSERT INTO factions (...) VALUES (...)`
2. Verify faction_id in test request matches

### Error: "user not found" on member join
**Cause**: UserRepository.FindByDiscordID() not implemented or failing
**Fix**:
1. Check `internal/repository/user_repository.go` for implementation
2. Verify database connection pool is healthy
3. Manual test: `SELECT * FROM users WHERE discord_id = '...'`

### High Latency on Stats Endpoints
**Cause**: Database under load or connection pooling issue
**Fix**:
1. Check database CPU/memory usage
2. Verify connection pool size in config
3. Implement local batching in bot (buffer stats, send every 30 seconds)

### Rate Limit Rejections
**Cause**: Bot sending >100 requests/minute
**Fix**:
1. Implement exponential backoff in bot
2. Debounce stats (once per minute per user per channel)
3. Batch sync members (once every 30 minutes)
4. Reduce event logging to once per minute

---

## Success Criteria

- [ ] All 9 endpoints respond with correct status codes
- [ ] Auth validation working (401 without X-API-Key)
- [ ] Error codes consistent across endpoints
- [ ] Response times <100ms (p95)
- [ ] Database reflects bot actions (stats, members, events)
- [ ] Bot can fetch config and templates
- [ ] Blacklist check prevents banned users from joining
- [ ] No compilation errors or runtime panics
- [ ] Swagger docs show all 9 endpoints

