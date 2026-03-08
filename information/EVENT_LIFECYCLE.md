# Event Lifecycle Implementation

## Overview

This document describes the complete event lifecycle implementation for Faction Hub, including creation, state transitions, completion, and the associated points and stats management.

## Event States

```
scheduled → active → completed
         ↘          ↗
          cancelled
```

### States Explained

1. **Scheduled**: Event has been created but not yet started. Users can RSVP, event details can be edited.
2. **Active**: Event is currently happening. Bot tracks attendance in voice channel.
3. **Completed**: Event has ended. Attendance records created, points awarded, stats updated, promotion flags checked.
4. **Cancelled**: Event was cancelled before completion. No points awarded to attendees.

## Event Creation Flow

1. User with `events.create` permission calls: `POST /api/v1/factions/{factionId}/events`
2. Service validates:
   - Title (required, max 200 characters)
   - ScheduledStart is in the future
   - ScheduledEnd (if provided) is after ScheduledStart
   - Faction exists
   - EventType (if provided) belongs to the same faction
3. Event created with status="scheduled"
4. Event post is sent to Discord by the bot (handled externally)

### Request
```json
POST /api/v1/factions/{factionId}/events

{
  "title": "Weekly Training",
  "description": "Infantry training session",
  "event_type_id": "uuid",
  "scheduled_start": "2026-03-15T19:00:00Z",
  "scheduled_end": "2026-03-15T20:30:00Z",
  "channel_id": 123456789012345678,
  "vc_channel_id": 123456789012345679
}
```

### Response
```json
{
  "data": {
    "id": "uuid",
    "faction_id": "uuid",
    "title": "Weekly Training",
    "status": "scheduled",
    "scheduled_start": "2026-03-15T19:00:00Z",
    ...
  }
}
```

## Event Start Flow

1. Host/user with `events.manage` permission calls: `POST /api/v1/factions/{factionId}/events/{eventId}/start`
2. Service validates:
   - Event exists
   - Event status is "scheduled"
   - Actor is the host (or has permission via middleware)
3. Event status changed to "active"
4. Attendees can join the voice channel and bot tracks them

### Authorization

- **Middleware**: `rbac.RequirePermission("events.manage")` OR host check
- **Service**: Events can only be started by the host

## Event Completion Flow (Bot)

The bot tracks voice channel attendance and calls the completion endpoint when the event ends.

1. Bot calls: `POST /api/v1/bot/events/{eventId}/log`
2. Service receives event completion data:
   - Attendee list with join/leave times
   - Event start/end times
   - VC channel ID
   - Attendance threshold percentage (default 50%)
3. Service executes the full completion pipeline:

   **a) Create EventLog**
   - Records event_started_at, event_ended_at
   - Stores vc_channel_id and threshold_percent

   **b) Process Each Attendee**
   - Calculate total seconds in VC
   - Calculate attendance percentage
   - Determine if user met threshold
   - **Only if threshold met**:
     - Create EventAttendance record
     - Award points: base_points + (duration_minutes / 30)
     - Increment user's events_attended stat
     - Check promotion eligibility

   **c) Update Stats**
   - Increment faction's total_events stat

   **d) Update Event**
   - Change status to "completed"

### Request
```json
POST /api/v1/bot/events/{eventId}/log

{
  "action": "end",
  "vc_channel_id": 123456789012345679,
  "started_at": "2026-03-15T19:00:00Z",
  "ended_at": "2026-03-15T20:30:00Z",
  "threshold": 50,
  "attendees": [
    {
      "user_id": "uuid1",
      "joined_at": "2026-03-15T19:05:00Z",
      "left_at": "2026-03-15T20:25:00Z"
    },
    {
      "user_id": "uuid2",
      "joined_at": "2026-03-15T19:15:00Z",
      "left_at": "2026-03-15T20:30:00Z"
    }
  ]
}
```

### Response
```json
{
  "data": {
    "id": "uuid (EventLog ID)",
    "event_id": "uuid",
    "faction_id": "uuid",
    "logged_by_id": "uuid",
    "vc_channel_id": 123456789012345679,
    "event_started_at": "2026-03-15T19:00:00Z",
    "event_ended_at": "2026-03-15T20:30:00Z",
    "threshold_percent": 50,
    "created_at": "2026-03-15T20:31:00Z"
  }
}
```

### Points Calculation

**Scenario 1: Event with 90-minute duration, 50% threshold, 1 EventType default_points=10**

User 1:
- Joined: 19:05, Left: 20:25
- Duration: 80 minutes
- Attendance: 80/90 = 88.9% ✓ (meets 50% threshold)
- Points: 10 (base) + (80/30) = 10 + 2 = **12 points**

User 2:
- Joined: 19:15, Left: 20:30
- Duration: 75 minutes
- Attendance: 75/90 = 83.3% ✓ (meets 50% threshold)
- Points: 10 (base) + (75/30) = 10 + 2 = **12 points**

User 3 (example):
- Joined: 19:50, Left: 20:00
- Duration: 10 minutes
- Attendance: 10/90 = 11.1% ✗ (does NOT meet 50% threshold)
- Points: **0 points** (no record created)

## Event Cancellation Flow

1. Host/user with `events.manage` permission calls: `POST /api/v1/factions/{factionId}/events/{eventId}/cancel`
2. Service validates:
   - Event exists
   - Event status is NOT "completed"
   - Actor is the host
3. Event status changed to "cancelled"
4. Cancel reason stored
5. **No points awarded** to any attendees

### Request
```json
POST /api/v1/factions/{factionId}/events/{eventId}/cancel

{
  "reason": "Weather conditions prevent event from proceeding"
}
```

## Promotion Flag Logic

After completing an event and awarding points:

1. Service retrieves user's current TotalPoints from UserPoints table
2. Service queries PromotionThreshold for user's currentRank
3. If TotalPoints >= PromotionThreshold.pointsRequired:
   - If no existing PromotionFlag exists:
     - Create PromotionFlag with status="pending"
     - Store pointsAtFlag and currentRankId
   - If flag already exists: no duplicate created
4. Officers/HR can review flags and promote users manually

## Event Requests (Approval Flow)

Users without `events.manage` permission can submit event requests that get approved/denied by officers.

### Create Request
```json
POST /api/v1/factions/{factionId}/event-requests

{
  "event_type_id": "uuid",
  "preferred_date": "2026-03-22T19:00:00Z",
  "description": "We would like to do a squad training"
}
```

### Approve Request
```json
POST /api/v1/factions/{factionId}/event-requests/{requestId}/approve
```
- Creates an Event with requestedBy user as host
- Updates request status to "approved"
- Sets reviewed_by and reviewed_at timestamps

### Deny Request
```json
POST /api/v1/factions/{factionId}/event-requests/{requestId}/deny

{
  "review_note": "Too many events scheduled that week"
}
```
- Updates request status to "denied"
- Stores review_note
- No event created

## Event Queries

### List Events
```
GET /api/v1/factions/{factionId}/events?status=scheduled&page=1&page_size=10
```

### Get Upcoming Events
```
GET /api/v1/factions/{factionId}/events/upcoming?limit=10
```
Returns events with status="scheduled" and scheduledStart > now, ordered by scheduledStart ascending.

### Get Active Events
```
GET /api/v1/factions/{factionId}/events/active
```
Returns events with status="active".

### Get Event Details
```
GET /api/v1/factions/{factionId}/events/{eventId}
```

### Get Event Attendance
```
GET /api/v1/factions/{factionId}/events/{eventId}/attendance
```
Returns EventAttendance records for all logs associated with this event.

### Get Event Logs
```
GET /api/v1/factions/{factionId}/events/{eventId}/logs
```
Returns all EventLog records for this event.

## RBAC Integration

### Permission Checks

| Endpoint | Permission Required | Comment |
|----------|-------------------|---------|
| POST /events | events.create | Create new events |
| PATCH /events/{id} | (host) | Only host can edit scheduled events |
| DELETE /events/{id} | (host) | Only host can delete scheduled events |
| POST /events/{id}/start | events.manage OR (host) | Host or event manager can start |
| POST /events/{id}/cancel | events.manage OR (host) | Host or event manager can cancel |
| POST /bot/events/{id}/log | bot_auth (X-API-Key) | Bot endpoint only |
| POST /event-requests | (no special permission) | Any faction member can request |
| POST /event-requests/{id}/approve | events.manage | Event manager approves requests |
| POST /event-requests/{id}/deny | events.manage | Event manager denies requests |

### Rank Level Checks

None - event endpoints don't enforce rank-based access control. Authorization is permission-based only.

## Stats Updated

When an event completes successfully:

1. **UserStats**: events_attended is incremented for each attendee who met threshold
2. **FactionStats**: total_events is incremented by 1
3. **UserPoints**: TotalPoints increased by points earned; LifetimePoints also increased

## Database Tables

### Primary Tables

| Table | Purpose |
|-------|---------|
| Event | Event header/master record |
| EventType | Categories of events (e.g., "Training", "Raid") |
| EventLog | Record of completed events with attendance data |
| EventAttendance | Per-user attendance for a logged event |
| EventRSVP | RSVP responses from users to events |
| EventRequest | Member requests for events to be scheduled |
| EventButton | Discord RSVP button configurations |

### Related Tables

- **UserPoints**: Points earned from events (and other sources)
- **PromotionFlag**: Auto-flagging for promotion when points threshold met
- **UserStats**: Aggregate stats including events_attended
- **FactionStats**: Faction-level aggregate stats

## Error Codes

| Code | Status | Scenario |
|------|--------|----------|
| EVENT_TITLE_REQUIRED | 400 | Title missing on create |
| EVENT_SCHEDULED_IN_PAST | 400 | ScheduledStart before now |
| EVENT_SCHEDULED_END_BEFORE_START | 400 | ScheduledEnd before ScheduledStart |
| FACTION_NOT_FOUND | 404 | Faction doesn't exist |
| EVENT_NOT_FOUND | 404 | Event doesn't exist |
| EVENT_TYPE_NOT_FOUND | 404 | EventType doesn't exist |
| EVENT_TYPE_WRONG_FACTION | 400 | EventType belongs to different faction |
| EVENT_CANNOT_START | 400 | Event not in scheduled status |
| EVENT_NOT_ACTIVE | 400 | Cannot log (not active status) |
| EVENT_HOST_REQUIRED | 403 | Only host can start/cancel |
| EVENT_ALREADY_COMPLETED | 400 | Cannot cancel completed event |
| EVENT_CANNOT_EDIT | 400 | Can only edit scheduled events |
| EVENT_MISSING_FACTION | 400 | Event doesn't belong to faction |

## Testing Checklist

- [ ] Create event with valid inputs
- [ ] Create event fails if scheduledStart in past
- [ ] Create event fails if eventType wrong faction
- [ ] Start event succeeds for host
- [ ] Start event fails if not host
- [ ] Start event fails if not scheduled status
- [ ] Cancel event stores reason
- [ ] Cancel event fails if completed
- [ ] Bot log event creates EventLog record
- [ ] Bot log event creates EventAttendance for attendees meeting threshold
- [ ] Points awarded = base + duration bonus
- [ ] Attendees under threshold get 0 points and no record
- [ ] Promotion flag created when points exceed threshold
- [ ] Duplicate promotion flags not created
- [ ] FactionStats.total_events incremented
- [ ] UserStats.events_attended incremented only for threshold-met attendees
- [ ] EventRequest approval creates Event
- [ ] EventRequest denial stores review_note
- [ ] RBAC checks enforced (events.create, events.manage)

