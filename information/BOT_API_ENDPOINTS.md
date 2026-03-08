# Faction Hub Bot API Endpoints

## Overview

All bot-facing endpoints are located under `/api/v1/bot/` and require authentication via the `X-API-Key` header (bot API key). These endpoints allow the Discord bot to report events and fetch configuration.

## Authentication

All requests must include:
```
X-API-Key: <BOT_API_KEY>
```

## Endpoints

### 1. Event Logging

#### POST /api/v1/bot/events/:eventId/log

Log event state changes and attendance data.

**Request Body:**
```json
{
  "action": "start" | "end" | "cancel",
  "attendees": [
    {
      "discord_id": "123456789",
      "joined_at": "2024-01-01T10:00:00Z",
      "left_at": "2024-01-01T11:00:00Z",
      "duration_minutes": 60
    }
  ],
  "reason": "Event canceled due to...",
  "channel_id": 123456789,
  "started_at": "2024-01-01T10:00:00Z",
  "ended_at": "2024-01-01T11:00:00Z",
  "threshold": 80
}
```

**Query Parameters:**
- `eventId` (required) - UUID of the event

**Response:**
```json
{
  "success": true,
  "data": {
    "logged": true
  }
}
```

**Behavior:**
- `action: "start"` - Marks event as started
- `action: "end"` - Completes event, processes attendance, awards points
- `action: "cancel"` - Cancels event with optional reason

---

### 2. Message Statistics

#### POST /api/v1/bot/stats/message

Report message activity for stats tracking. The bot should debounce on its side (e.g., once per minute per user per channel).

**Request Body:**
```json
{
  "faction_id": "550e8400-e29b-41d4-a716-446655440000",
  "user_id": "550e8400-e29b-41d4-a716-446655440001",
  "channel_id": "123456789"
}
```

**Response:**
```json
{
  "success": true,
  "data": {
    "recorded": true
  }
}
```

---

### 3. Voice Statistics

#### POST /api/v1/bot/stats/voice

Report voice channel activity. The bot sends this every 5 minutes per user actively in voice.

**Request Body:**
```json
{
  "faction_id": "550e8400-e29b-41d4-a716-446655440000",
  "user_id": "550e8400-e29b-41d4-a716-446655440001",
  "minutes": 5
}
```

**Response:**
```json
{
  "success": true,
  "data": {
    "recorded": true
  }
}
```

---

### 4. Member Synchronization

#### POST /api/v1/bot/members/sync

Sync guild member list with database. The bot periodically sends the complete member roster.

**Request Body:**
```json
{
  "faction_id": "550e8400-e29b-41d4-a716-446655440000",
  "members": [
    {
      "discord_id": "123456789",
      "username": "player_name",
      "avatar_url": "https://cdn.discordapp.com/...",
      "roles": ["role1", "role2"]
    }
  ]
}
```

**Response:**
```json
{
  "success": true,
  "data": {
    "processed": 50,
    "created": 5,
    "updated": 3,
    "deactivated": 0
  }
}
```

**Behavior:**
- Creates new users if they don't exist
- Updates existing users with new username/avatar
- Deactivates members who left the guild

---

### 5. Member Join

#### POST /api/v1/bot/members/join

Report a new member joining the guild. Triggers welcome flow.

**Request Body:**
```json
{
  "faction_id": "550e8400-e29b-41d4-a716-446655440000",
  "discord_id": "123456789",
  "username": "new_player",
  "avatar_url": "https://cdn.discordapp.com/..."
}
```

**Response:**
```json
{
  "success": true,
  "data": {
    "joined": true
  }
}
```

**Behavior:**
- Creates user if doesn't exist
- Triggers welcome message flow to welcome channel

---

### 6. Member Leave

#### POST /api/v1/bot/members/leave

Report a member leaving the guild.

**Request Body:**
```json
{
  "faction_id": "550e8400-e29b-41d4-a716-446655440000",
  "discord_id": "123456789"
}
```

**Response:**
```json
{
  "success": true,
  "data": {
    "left": true
  }
}
```

**Behavior:**
- Deactivates faction_user record
- Removes from discord-synced roles

---

### 7. Faction Configuration

#### GET /api/v1/bot/factions/:factionId/config

Fetch faction configuration (channels, settings, etc.).

**Query Parameters:**
- `factionId` (required) - UUID of the faction

**Response:**
```json
{
  "success": true,
  "data": {
    "faction_id": "550e8400-e29b-41d4-a716-446655440000",
    "guild_id": "123456789",
    "name": "My Guild",
    "description": "A great guild",
    "log_channel_id": "111111111",
    "mod_channel_id": "222222222",
    "event_channel_id": "333333333",
    "timezone": "UTC",
    "locale": "en-US"
  }
}
```

**Use Cases:**
- Fetch logging channel IDs for event/stats reporting
- Get locale for message formatting
- Check timezone for event scheduling

---

### 8. Embed Template Fetch

#### GET /api/v1/bot/factions/:factionId/templates/embed/:templateId

Fetch an embed template to render a Discord message.

**Query Parameters:**
- `factionId` (required) - UUID of the faction
- `templateId` (required) - UUID of the template

**Response:**
```json
{
  "success": true,
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "faction_id": "550e8400-e29b-41d4-a716-446655440001",
    "name": "Welcome Message",
    "description": "Welcome embed for new members",
    "template_data": {
      "title": "Welcome!",
      "description": "Welcome to our server",
      "color": 3447003,
      "fields": [...]
    },
    "created_at": "2024-01-01T00:00:00Z"
  }
}
```

**Use Cases:**
- Fetch welcome message template on member join
- Fetch event summary template after event ends
- Fetch promotion notification template

---

### 9. Blacklist Check

#### POST /api/v1/bot/blacklist/check

Check if a joining user is on the PL5 blacklist.

**Request Body:**
```json
{
  "discord_id": "123456789"
}
```

**Response:**
```json
{
  "success": true,
  "data": {
    "is_blacklisted": true,
    "reason": "Banned for toxic behavior",
    "added_at": "2024-01-01T00:00:00Z"
  }
}
```

**Response (Not Blacklisted):**
```json
{
  "success": true,
  "data": {
    "is_blacklisted": false
  }
}
```

**Use Cases:**
- Block blacklisted users from joining
- Log blacklist check for audit trail

---

## Error Responses

All endpoints return error responses in this format:

```json
{
  "success": false,
  "error": {
    "code": "ERROR_CODE",
    "message": "Human-readable error message"
  }
}
```

**Common Error Codes:**
- `INVALID_FACTION_ID` - Malformed faction ID
- `INVALID_EVENT_ID` - Malformed event ID
- `INVALID_TEMPLATE_ID` - Malformed template ID
- `BOT_BAD_REQUEST` - Invalid request body
- `FACTION_NOT_FOUND` - Faction doesn't exist
- `EVENT_NOT_FOUND` - Event doesn't exist
- `TEMPLATE_NOT_FOUND` - Template doesn't exist
- `USER_NOT_FOUND` - User doesn't exist
- `BOT_EVENT_LOG_FAILED` - Failed to log event
- `BOT_STATS_MESSAGE_FAILED` - Failed to record message stats
- `BOT_STATS_VOICE_FAILED` - Failed to record voice stats
- `BOT_TEMPLATE_LOOKUP_FAILED` - Failed to fetch template
- `BOT_BLACKLIST_CHECK_FAILED` - Failed to check blacklist

---

## Implementation Notes

### Request Rate Limiting
- Stats endpoints (message, voice): Can handle high volume (100+ per second)
- Event logging: Lower volume (< 1 per second per guild)
- Config/template fetches: Should be cached by bot to minimize requests

### Concurrency
- All endpoints are safe for concurrent requests
- Database transactions ensure consistency

### Idempotency
- Stats recording is idempotent (duplicate calls produce same result)
- Event completion is not idempotent (should only be called once)

### Timezone Handling
- All timestamps in request/response are ISO 8601 UTC
- Bot should convert to guild timezone for display

---

## Integration Guide

### Node.js Example

```typescript
import axios from 'axios';

const API_BASE = 'https://api.faction-hub.com/api/v1';
const BOT_API_KEY = process.env.BOT_API_KEY;

const botApi = axios.create({
  baseURL: API_BASE,
  headers: {
    'X-API-Key': BOT_API_KEY,
    'Content-Type': 'application/json',
  },
});

// Record message
async function recordMessage(factionId: string, userId: string, channelId: string) {
  await botApi.post('/bot/stats/message', {
    faction_id: factionId,
    user_id: userId,
    channel_id: channelId,
  });
}

// Check blacklist
async function checkBlacklist(discordId: string) {
  const response = await botApi.post('/bot/blacklist/check', {
    discord_id: discordId,
  });
  return response.data.data.is_blacklisted;
}

// Get faction config
async function getFactionConfig(factionId: string) {
  const response = await botApi.get(`/bot/factions/${factionId}/config`);
  return response.data.data;
}

// Log event completion
async function logEventCompletion(eventId: string, action: 'start' | 'end' | 'cancel', data: any) {
  await botApi.post(`/bot/events/${eventId}/log`, {
    action,
    ...data,
  });
}
```

### Python Example

```python
import requests
import json
from uuid import UUID

API_BASE = 'https://api.faction-hub.com/api/v1'
BOT_API_KEY = os.environ.get('BOT_API_KEY')

HEADERS = {
    'X-API-Key': BOT_API_KEY,
    'Content-Type': 'application/json',
}

def record_voice(faction_id: str, user_id: str, minutes: int):
    """Record voice activity"""
    response = requests.post(
        f'{API_BASE}/bot/stats/voice',
        headers=HEADERS,
        json={
            'faction_id': faction_id,
            'user_id': user_id,
            'minutes': minutes,
        }
    )
    response.raise_for_status()
    return response.json()

def log_event(event_id: str, action: str, attendees: list):
    """Log event completion"""
    response = requests.post(
        f'{API_BASE}/bot/events/{event_id}/log',
        headers=HEADERS,
        json={
            'action': action,
            'attendees': attendees,
        }
    )
    response.raise_for_status()
    return response.json()
```

---

## Best Practices

1. **Debounce Stats**: Don't send message stats for every message. Buffer and send once per minute per user per channel.

2. **Cache Configs**: Cache faction config and templates locally to minimize requests.

3. **Handle Timeouts**: Implement retry logic with exponential backoff for transient failures.

4. **Log Failures**: Log all API errors for debugging bot issues.

5. **Verify Responses**: Always check the `success` field and handle error codes gracefully.

6. **Periodic Sync**: Run member sync every 30 minutes to catch guild membership changes.

7. **Monitor Latency**: Track response times to detect API performance issues.

---

## Troubleshooting

**Issue**: Getting 401 Unauthorized
- Verify `X-API-Key` header is set correctly
- Check that the key hasn't been rotated

**Issue**: Getting 404 Not Found
- Verify UUID format for faction_id, event_id, etc.
- Ensure the resource exists in the database

**Issue**: Stats not appearing in dashboard
- Verify messaging is reaching `/bot/stats/message` endpoint
- Check that user_id and faction_id are valid UUIDs
- Ensure timestamp is recent (not old data)

**Issue**: Event completion failing**
- Verify event status is "active" before logging completion
- Ensure all attendees have valid discord_ids
- Check that duration_minutes is positive integer

