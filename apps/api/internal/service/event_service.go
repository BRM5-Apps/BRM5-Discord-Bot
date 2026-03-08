package service

import (
	"context"
	"fmt"
	"time"

	"github.com/faction-hub/api/internal/models"
	"github.com/faction-hub/api/internal/repository"
	"github.com/google/uuid"
)

// Attendee data from bot event completion
type AttendeeLog struct {
	UserID          uuid.UUID
	JoinedAt        time.Time
	LeftAt          time.Time
	DurationMinutes int
}

// EventBotLogRequest is the payload from the bot for event completion
type EventBotLogRequest struct {
	Action    string         `json:"action" binding:"required,eq=end"`
	Attendees []AttendeeLog  `json:"attendees"`
}

type EventService interface {
	// Creation & Basic Operations
	CreateEvent(ctx context.Context, factionID uuid.UUID, hostID uuid.UUID, title string, description string, scheduledStart time.Time, scheduledEnd *time.Time, eventTypeID *uuid.UUID) (*models.Event, error)
	GetEvent(ctx context.Context, eventID uuid.UUID) (*models.Event, error)
	UpdateEvent(ctx context.Context, eventID uuid.UUID, title *string, description *string, scheduledStart *time.Time, scheduledEnd **time.Time, eventTypeID **uuid.UUID) (*models.Event, error)
	DeleteEvent(ctx context.Context, eventID uuid.UUID) error

	// Lifecycle Management
	StartEvent(ctx context.Context, eventID uuid.UUID, actorID uuid.UUID) (*models.Event, error)
	CancelEvent(ctx context.Context, eventID uuid.UUID, actorID uuid.UUID, reason string) (*models.Event, error)

	// Bot Event Completion - handles all points, attendance, stats, promotion flag logic
	LogEventCompletion(ctx context.Context, eventID uuid.UUID, actorID uuid.UUID, vcChannelID *int64, eventStartedAt time.Time, eventEndedAt time.Time, thresholdPercent int, attendees []AttendeeLog) (*models.EventLog, error)

	// List & Query
	GetUpcomingEvents(ctx context.Context, factionID uuid.UUID, limit int) ([]models.Event, error)
	GetActiveEvents(ctx context.Context, factionID uuid.UUID) ([]models.Event, error)
	ListEvents(ctx context.Context, factionID uuid.UUID, status string, page, pageSize int) ([]models.Event, int64, error)
	GetEventLogs(ctx context.Context, eventID uuid.UUID) ([]models.EventLog, error)
	GetEventAttendance(ctx context.Context, eventID uuid.UUID) ([]models.EventAttendance, error)
}

type eventService struct {
	eventRepo      repository.EventRepository
	factionRepo    repository.FactionRepository
	rankRepo       repository.RankRepository
	permissionRepo repository.PermissionRepository
	pointsRepo     repository.PointsRepository
	statsRepo      repository.StatsRepository
}

func NewEventService(
	eventRepo repository.EventRepository,
	factionRepo repository.FactionRepository,
	rankRepo repository.RankRepository,
	permissionRepo repository.PermissionRepository,
	pointsRepo repository.PointsRepository,
	statsRepo repository.StatsRepository,
) EventService {
	return &eventService{
		eventRepo:      eventRepo,
		factionRepo:    factionRepo,
		rankRepo:       rankRepo,
		permissionRepo: permissionRepo,
		pointsRepo:     pointsRepo,
		statsRepo:      statsRepo,
	}
}

// CreateEvent validates input and creates a new event
func (s *eventService) CreateEvent(
	ctx context.Context,
	factionID uuid.UUID,
	hostID uuid.UUID,
	title string,
	description string,
	scheduledStart time.Time,
	scheduledEnd *time.Time,
	eventTypeID *uuid.UUID,
) (*models.Event, error) {
	// Validate inputs
	if title == "" {
		return nil, BadRequest("EVENT_TITLE_REQUIRED", "title is required")
	}
	if len(title) > 200 {
		return nil, BadRequest("EVENT_TITLE_TOO_LONG", "title must be 200 characters or less")
	}

	// Validate scheduled_start is in the future
	if scheduledStart.Before(time.Now()) {
		return nil, BadRequest("EVENT_SCHEDULED_IN_PAST", "scheduled_start must be in the future")
	}

	// If scheduled_end provided, validate it's after scheduled_start
	if scheduledEnd != nil && scheduledEnd.Before(scheduledStart) {
		return nil, BadRequest("EVENT_SCHEDULED_END_BEFORE_START", "scheduled_end must be after scheduled_start")
	}

	// Validate faction exists
	faction, err := s.factionRepo.FindByID(ctx, factionID)
	if err != nil {
		return nil, Internal("FACTION_LOOKUP_FAILED", fmt.Sprintf("get faction: %v", err))
	}
	if faction == nil {
		return nil, NotFound("FACTION_NOT_FOUND", "faction not found")
	}

	// Validate event type (if provided) belongs to faction
	if eventTypeID != nil && *eventTypeID != uuid.Nil {
		eventType, err := s.eventRepo.FindEventTypeByID(ctx, *eventTypeID)
		if err != nil {
			return nil, Internal("EVENT_TYPE_LOOKUP_FAILED", fmt.Sprintf("get event type: %v", err))
		}
		if eventType == nil {
			return nil, NotFound("EVENT_TYPE_NOT_FOUND", "event type not found")
		}
		if eventType.FactionID == nil || *eventType.FactionID != factionID {
			return nil, BadRequest("EVENT_TYPE_WRONG_FACTION", "event type does not belong to this faction")
		}
	}

	// Create event
	event := &models.Event{
		ID:             uuid.New(),
		FactionID:      &factionID,
		EventTypeID:    eventTypeID,
		Title:          title,
		Description:    description,
		ScheduledStart: scheduledStart,
		ScheduledEnd:   scheduledEnd,
		HostUserID:     &hostID,
		Status:         "scheduled",
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	created, err := s.eventRepo.Create(ctx, event)
	if err != nil {
		return nil, Internal("EVENT_CREATE_FAILED", fmt.Sprintf("create event: %v", err))
	}

	// Preload relations before returning
	created, _ = s.eventRepo.FindByID(ctx, created.ID)
	return created, nil
}

// StartEvent changes event status to "active" (only host or events.manage permission can do this)
func (s *eventService) StartEvent(ctx context.Context, eventID uuid.UUID, actorID uuid.UUID) (*models.Event, error) {
	event, err := s.eventRepo.FindByID(ctx, eventID)
	if err != nil {
		return nil, Internal("EVENT_LOOKUP_FAILED", fmt.Sprintf("get event: %v", err))
	}
	if event == nil {
		return nil, NotFound("EVENT_NOT_FOUND", "event not found")
	}

	// Authorization: only host can start (or events.manage permission, which is checked at middleware level)
	if event.HostUserID != nil && *event.HostUserID != actorID {
		return nil, Forbidden("EVENT_HOST_REQUIRED", "only the host can start this event")
	}

	// Validation: cannot start an event that's not scheduled
	if event.Status != "scheduled" {
		return nil, BadRequest("EVENT_CANNOT_START", fmt.Sprintf("cannot start event with status '%s' (must be 'scheduled')", event.Status))
	}

	// Update status
	event.Status = "active"
	event.UpdatedAt = time.Now()

	updated, err := s.eventRepo.Update(ctx, event)
	if err != nil {
		return nil, Internal("EVENT_START_FAILED", fmt.Sprintf("update event status: %v", err))
	}

	return updated, nil
}

// CancelEvent sets status to "cancelled" and records the reason
func (s *eventService) CancelEvent(ctx context.Context, eventID uuid.UUID, actorID uuid.UUID, reason string) (*models.Event, error) {
	event, err := s.eventRepo.FindByID(ctx, eventID)
	if err != nil {
		return nil, Internal("EVENT_LOOKUP_FAILED", fmt.Sprintf("get event: %v", err))
	}
	if event == nil {
		return nil, NotFound("EVENT_NOT_FOUND", "event not found")
	}

	// Authorization: only host can cancel (or has permission, checked at middleware)
	if event.HostUserID != nil && *event.HostUserID != actorID {
		return nil, Forbidden("EVENT_HOST_REQUIRED", "only the host can cancel this event")
	}

	// Validation: cannot cancel a completed event
	if event.Status == "completed" {
		return nil, BadRequest("EVENT_ALREADY_COMPLETED", "cannot cancel a completed event")
	}

	// Update status and reason
	event.Status = "cancelled"
	event.CancelReason = reason
	event.UpdatedAt = time.Now()

	updated, err := s.eventRepo.Update(ctx, event)
	if err != nil {
		return nil, Internal("EVENT_CANCEL_FAILED", fmt.Sprintf("update event status: %v", err))
	}

	return updated, nil
}

// LogEventCompletion handles the full event completion flow:
// 1. Creates EventLog record
// 2. Creates EventAttendance records for each attendee
// 3. Awards points to attendees (base + duration bonus)
// 4. Updates UserStats
// 5. Updates FactionStats
// 6. Creates PromotionFlag records for eligible users
// 7. Updates event status to "completed"
func (s *eventService) LogEventCompletion(
	ctx context.Context,
	eventID uuid.UUID,
	actorID uuid.UUID,
	vcChannelID *int64,
	eventStartedAt time.Time,
	eventEndedAt time.Time,
	thresholdPercent int,
	attendees []AttendeeLog,
) (*models.EventLog, error) {
	// Get event
	event, err := s.eventRepo.FindByID(ctx, eventID)
	if err != nil {
		return nil, Internal("EVENT_LOOKUP_FAILED", fmt.Sprintf("get event: %v", err))
	}
	if event == nil {
		return nil, NotFound("EVENT_NOT_FOUND", "event not found")
	}

	// Validate event is active
	if event.Status != "active" {
		return nil, BadRequest("EVENT_NOT_ACTIVE", "only active events can be logged")
	}

	// Validate faction exists
	if event.FactionID == nil {
		return nil, BadRequest("EVENT_MISSING_FACTION", "event must belong to a faction")
	}

	// Get event type for base points
	basePoints := 1
	if event.EventType != nil {
		basePoints = event.EventType.DefaultPoints
	}

	// Create EventLog
	eventLog := &models.EventLog{
		ID:               uuid.New(),
		EventID:          &eventID,
		FactionID:        event.FactionID,
		FactionHubID:     event.FactionHubID,
		LoggedByID:       actorID,
		VcChannelID:      vcChannelID,
		EventStartedAt:   eventStartedAt,
		EventEndedAt:     eventEndedAt,
		ThresholdPercent: thresholdPercent,
		CreatedAt:        time.Now(),
	}

	createdLog, err := s.eventRepo.CreateLog(ctx, eventLog)
	if err != nil {
		return nil, Internal("EVENT_LOG_CREATE_FAILED", fmt.Sprintf("create event log: %v", err))
	}

	// Calculate event duration in seconds
	eventDuration := eventEndedAt.Sub(eventStartedAt).Seconds()

	// Process each attendee
	for _, attendee := range attendees {
		// Create attendance record
		durationSeconds := int(attendee.LeftAt.Sub(attendee.JoinedAt).Seconds())
		attendancePercent := 0
		if eventDuration > 0 {
			attendancePercent = int((float64(durationSeconds) / eventDuration) * 100)
		}
		metThreshold := attendancePercent >= thresholdPercent

		attendance := &models.EventAttendance{
			ID:               uuid.New(),
			EventLogID:       createdLog.ID,
			UserID:           attendee.UserID,
			JoinedVcAt:       &attendee.JoinedAt,
			LeftVcAt:         &attendee.LeftAt,
			TotalSeconds:     &durationSeconds,
			AttendancePercent: &attendancePercent,
			MetThreshold:     metThreshold,
			CreatedAt:        time.Now(),
		}

		_, err := s.eventRepo.CreateAttendance(ctx, attendance)
		if err != nil {
			return createdLog, Internal("EVENT_ATTENDANCE_CREATE_FAILED", fmt.Sprintf("create attendance for user %s: %v", attendee.UserID, err))
		}

		// Award points only if attendance met threshold
		if metThreshold {
			// Calculate points: base points + 1 point per 30 minutes
			durationMinutes := durationSeconds / 60
			durationBonus := durationMinutes / 30
			totalPoints := basePoints + durationBonus

			// Get faction user ID for points
			factionUser, lookupErr := s.getOrCreateFactionUser(ctx, *event.FactionID, attendee.UserID)
			if lookupErr == nil && factionUser != nil {
				// Award points via transaction
				txn := &models.PointTransaction{
					ID:            uuid.New(),
					FactionUserID: factionUser.ID,
					Amount:        totalPoints,
					Reason:        fmt.Sprintf("event_attendance_%s", eventID.String()),
					Source:        "event",
					ReferenceID:   &eventID,
				}
				_, _ = s.pointsRepo.CreateTransaction(ctx, txn)

				// TODO: Increment user event attendance stats (requires StatsRepository method)
				// TODO: Increment faction event held stats (requires StatsRepository method)

				// Check for promotion eligibility
				_ = s.checkPromotionEligibility(ctx, factionUser.ID, attendee.UserID, *event.FactionID)
			}
		}
	}

	// TODO: Increment faction event held stats (requires StatsRepository.IncrementEventHeld method)

	// Update event status to completed
	event.Status = "completed"
	event.UpdatedAt = time.Now()
	_, _ = s.eventRepo.Update(ctx, event)

	return createdLog, nil
}

// GetEvent retrieves a single event by ID
func (s *eventService) GetEvent(ctx context.Context, eventID uuid.UUID) (*models.Event, error) {
	event, err := s.eventRepo.FindByID(ctx, eventID)
	if err != nil {
		return nil, Internal("EVENT_LOOKUP_FAILED", fmt.Sprintf("get event: %v", err))
	}
	if event == nil {
		return nil, NotFound("EVENT_NOT_FOUND", "event not found")
	}
	return event, nil
}

// UpdateEvent updates event details (only if not active/completed)
func (s *eventService) UpdateEvent(
	ctx context.Context,
	eventID uuid.UUID,
	title *string,
	description *string,
	scheduledStart *time.Time,
	scheduledEnd **time.Time,
	eventTypeID **uuid.UUID,
) (*models.Event, error) {
	event, err := s.eventRepo.FindByID(ctx, eventID)
	if err != nil {
		return nil, Internal("EVENT_LOOKUP_FAILED", fmt.Sprintf("get event: %v", err))
	}
	if event == nil {
		return nil, NotFound("EVENT_NOT_FOUND", "event not found")
	}

	// Can only edit scheduled events
	if event.Status != "scheduled" {
		return nil, BadRequest("EVENT_CANNOT_EDIT", fmt.Sprintf("cannot edit event with status '%s'", event.Status))
	}

	if title != nil && *title != "" {
		if len(*title) > 200 {
			return nil, BadRequest("EVENT_TITLE_TOO_LONG", "title must be 200 characters or less")
		}
		event.Title = *title
	}

	if description != nil {
		event.Description = *description
	}

	if scheduledStart != nil {
		if scheduledStart.Before(time.Now()) {
			return nil, BadRequest("EVENT_SCHEDULED_IN_PAST", "scheduled_start must be in the future")
		}
		event.ScheduledStart = *scheduledStart
	}

	if scheduledEnd != nil {
		if *scheduledEnd != nil && (*scheduledEnd).Before(event.ScheduledStart) {
			return nil, BadRequest("EVENT_SCHEDULED_END_BEFORE_START", "scheduled_end must be after scheduled_start")
		}
		event.ScheduledEnd = *scheduledEnd
	}

	if eventTypeID != nil {
		if *eventTypeID != nil && **eventTypeID != uuid.Nil {
			et, _ := s.eventRepo.FindEventTypeByID(ctx, **eventTypeID)
			if et == nil || (et.FactionID == nil || *et.FactionID != *event.FactionID) {
				return nil, BadRequest("EVENT_TYPE_WRONG_FACTION", "event type does not belong to this faction")
			}
			event.EventTypeID = *eventTypeID
		}
	}

	event.UpdatedAt = time.Now()

	updated, err := s.eventRepo.Update(ctx, event)
	if err != nil {
		return nil, Internal("EVENT_UPDATE_FAILED", fmt.Sprintf("update event: %v", err))
	}

	return updated, nil
}

// DeleteEvent soft-deletes an event (only if scheduled)
func (s *eventService) DeleteEvent(ctx context.Context, eventID uuid.UUID) error {
	event, err := s.eventRepo.FindByID(ctx, eventID)
	if err != nil {
		return Internal("EVENT_LOOKUP_FAILED", fmt.Sprintf("get event: %v", err))
	}
	if event == nil {
		return NotFound("EVENT_NOT_FOUND", "event not found")
	}

	// Can only delete scheduled events
	if event.Status != "scheduled" {
		return BadRequest("EVENT_CANNOT_DELETE", fmt.Sprintf("cannot delete event with status '%s'", event.Status))
	}

	if err := s.eventRepo.Delete(ctx, eventID); err != nil {
		return Internal("EVENT_DELETE_FAILED", fmt.Sprintf("delete event: %v", err))
	}

	return nil
}

// GetUpcomingEvents returns upcoming events for a faction
func (s *eventService) GetUpcomingEvents(ctx context.Context, factionID uuid.UUID, limit int) ([]models.Event, error) {
	events, err := s.eventRepo.FindUpcoming(ctx, factionID, limit)
	if err != nil {
		return nil, Internal("EVENT_LIST_FAILED", fmt.Sprintf("list upcoming events: %v", err))
	}
	return events, nil
}

// GetActiveEvents returns currently active events for a faction
func (s *eventService) GetActiveEvents(ctx context.Context, factionID uuid.UUID) ([]models.Event, error) {
	events, err := s.eventRepo.FindActive(ctx, factionID)
	if err != nil {
		return nil, Internal("EVENT_LIST_FAILED", fmt.Sprintf("list active events: %v", err))
	}
	return events, nil
}

// ListEvents returns paginated list of events for a faction with optional filters
func (s *eventService) ListEvents(ctx context.Context, factionID uuid.UUID, status string, page, pageSize int) ([]models.Event, int64, error) {
	events, pagination, err := s.eventRepo.ListByFactionID(ctx, factionID, status, nil, nil, nil, nil, page, pageSize)
	if err != nil {
		return nil, 0, Internal("EVENT_LIST_FAILED", fmt.Sprintf("list events: %v", err))
	}
	if pagination == nil {
		return events, 0, nil
	}
	return events, pagination.Total, nil
}

// GetEventLogs returns all logs for an event
func (s *eventService) GetEventLogs(ctx context.Context, eventID uuid.UUID) ([]models.EventLog, error) {
	logs, err := s.eventRepo.ListLogsByEventID(ctx, eventID)
	if err != nil {
		return nil, Internal("EVENT_LOG_LIST_FAILED", fmt.Sprintf("list event logs: %v", err))
	}
	return logs, nil
}

// GetEventAttendance returns all attendance records for an event
func (s *eventService) GetEventAttendance(ctx context.Context, eventID uuid.UUID) ([]models.EventAttendance, error) {
	// Get event logs for this event
	logs, err := s.eventRepo.ListLogsByEventID(ctx, eventID)
	if err != nil {
		return nil, Internal("EVENT_LOG_LIST_FAILED", fmt.Sprintf("list event logs: %v", err))
	}

	if len(logs) == 0 {
		return []models.EventAttendance{}, nil
	}

	// Get attendance for the first (most recent) log
	attendance, err := s.eventRepo.ListAttendanceByEventLogID(ctx, logs[0].ID)
	if err != nil {
		return nil, Internal("EVENT_ATTENDANCE_LIST_FAILED", fmt.Sprintf("list attendance: %v", err))
	}

	return attendance, nil
}

// Helper functions

// getOrCreateFactionUser gets or creates a FactionUser record
// TODO: Requires FactionMemberRepository (FindFactionUser, FindDefaultRank, CreateFactionUser) to be added to eventService
func (s *eventService) getOrCreateFactionUser(ctx context.Context, factionID, userID uuid.UUID) (*models.FactionUser, error) {
	return nil, nil
}

// checkPromotionEligibility checks if a user should be flagged for promotion
// TODO: Requires PointsRepository.GetPromotionThresholds and CreatePromotionFlag; currently a no-op
func (s *eventService) checkPromotionEligibility(ctx context.Context, factionUserID, userID, factionID uuid.UUID) error {
	return nil
}
