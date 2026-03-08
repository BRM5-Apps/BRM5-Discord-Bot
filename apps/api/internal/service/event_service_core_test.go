package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/faction-hub/api/internal/models"
	"github.com/faction-hub/api/internal/service"
	"github.com/faction-hub/api/tests/mocks"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func newEventService(eventRepo *mocks.MockEventRepository, factionRepo *mocks.MockFactionRepository) service.EventService {
	return service.NewEventService(eventRepo, factionRepo, nil, nil, nil, nil)
}

func TestEventService_CreateEvent(t *testing.T) {
	mockEventRepo := new(mocks.MockEventRepository)
	mockFactionRepo := new(mocks.MockFactionRepository)

	eventService := newEventService(mockEventRepo, mockFactionRepo)

	t.Run("Create Faction Event Successfully", func(t *testing.T) {
		ctx := context.Background()
		factionID := uuid.New()
		hostUserID := uuid.New()
		scheduledStart := time.Now().Add(24 * time.Hour)

		faction := &models.Faction{
			ID:               factionID,
			Name:             "Test Faction",
			DiscordGuildID:   "123456789",
			OwnerID:          uuid.New(),
			SubscriptionTier: "pro",
		}

		createdEvent := &models.Event{
			ID:             uuid.New(),
			FactionID:      &factionID,
			HostUserID:     &hostUserID,
			Title:          "Raid Night",
			Description:    "Weekly raid event",
			Status:         "scheduled",
			ScheduledStart: scheduledStart,
		}

		mockFactionRepo.On("FindByID", ctx, factionID).Return(faction, nil).Once()
		mockEventRepo.On("Create", ctx, mock.MatchedBy(func(e *models.Event) bool {
			return e.Title == "Raid Night" && e.Status == "scheduled"
		})).Return(createdEvent, nil).Once()
		mockEventRepo.On("FindByID", ctx, mock.AnythingOfType("uuid.UUID")).Return(createdEvent, nil).Once()

		event, err := eventService.CreateEvent(ctx, factionID, hostUserID, "Raid Night", "Weekly raid event", scheduledStart, nil, nil)
		assert.NoError(t, err)
		assert.NotNil(t, event)
		assert.Equal(t, "Raid Night", event.Title)
		assert.Equal(t, "scheduled", event.Status)

		mockFactionRepo.AssertExpectations(t)
		mockEventRepo.AssertExpectations(t)
	})

	t.Run("Create Event - Invalid Input Missing Title", func(t *testing.T) {
		ctx := context.Background()
		factionID := uuid.New()

		event, err := eventService.CreateEvent(ctx, factionID, uuid.New(), "", "description", time.Now().Add(time.Hour), nil, nil)
		assert.Error(t, err)
		assert.Nil(t, event)
		assert.Contains(t, err.Error(), "title is required")
	})

	t.Run("Create Event - Scheduled Time In Past", func(t *testing.T) {
		ctx := context.Background()
		factionID := uuid.New()

		event, err := eventService.CreateEvent(ctx, factionID, uuid.New(), "Past Event", "desc", time.Now().Add(-1*time.Hour), nil, nil)
		assert.Error(t, err)
		assert.Nil(t, event)
		assert.Contains(t, err.Error(), "future")
	})
}

func TestEventService_StartEvent(t *testing.T) {
	mockEventRepo := new(mocks.MockEventRepository)

	eventService := newEventService(mockEventRepo, nil)

	t.Run("Start Scheduled Event Successfully", func(t *testing.T) {
		ctx := context.Background()
		eventID := uuid.New()
		actorID := uuid.New()

		existingEvent := &models.Event{
			ID:             eventID,
			FactionID:      uuidPtr(uuid.New()),
			HostUserID:     &actorID,
			Title:          "Raid Event",
			Status:         "scheduled",
			ScheduledStart: time.Now(),
		}

		startedEvent := &models.Event{
			ID:        eventID,
			FactionID: existingEvent.FactionID,
			Title:     existingEvent.Title,
			Status:    "active",
		}

		mockEventRepo.On("FindByID", ctx, eventID).Return(existingEvent, nil).Once()
		mockEventRepo.On("Update", ctx, mock.MatchedBy(func(e *models.Event) bool {
			return e.ID == eventID && e.Status == "active"
		})).Return(startedEvent, nil).Once()

		event, err := eventService.StartEvent(ctx, eventID, actorID)
		assert.NoError(t, err)
		assert.NotNil(t, event)
		assert.Equal(t, "active", event.Status)

		mockEventRepo.AssertExpectations(t)
	})

	t.Run("Cannot Start Already Active Event", func(t *testing.T) {
		ctx := context.Background()
		eventID := uuid.New()
		actorID := uuid.New()

		existingEvent := &models.Event{
			ID:         eventID,
			HostUserID: &actorID,
			Status:     "active",
		}

		mockEventRepo.On("FindByID", ctx, eventID).Return(existingEvent, nil).Once()

		event, err := eventService.StartEvent(ctx, eventID, actorID)
		assert.Error(t, err)
		assert.Nil(t, event)

		mockEventRepo.AssertExpectations(t)
	})

	t.Run("Cannot Start Completed Event", func(t *testing.T) {
		ctx := context.Background()
		eventID := uuid.New()
		actorID := uuid.New()

		existingEvent := &models.Event{
			ID:         eventID,
			HostUserID: &actorID,
			Status:     "completed",
		}

		mockEventRepo.On("FindByID", ctx, eventID).Return(existingEvent, nil).Once()

		event, err := eventService.StartEvent(ctx, eventID, actorID)
		assert.Error(t, err)
		assert.Nil(t, event)

		mockEventRepo.AssertExpectations(t)
	})
}

func TestEventService_LogEventCompletion(t *testing.T) {
	mockEventRepo := new(mocks.MockEventRepository)

	eventService := newEventService(mockEventRepo, nil)

	t.Run("Log Event Completion with Attendees", func(t *testing.T) {
		ctx := context.Background()
		eventID := uuid.New()
		actorID := uuid.New()
		factionID := uuid.New()
		eventStartedAt := time.Now().Add(-2 * time.Hour)
		eventEndedAt := time.Now()

		activeEvent := &models.Event{
			ID:             eventID,
			FactionID:      &factionID,
			Title:          "Raid Event",
			Status:         "active",
			ScheduledStart: eventStartedAt,
		}

		attendees := []service.AttendeeLog{
			{UserID: uuid.New(), JoinedAt: eventStartedAt, LeftAt: eventEndedAt, DurationMinutes: 120},
			{UserID: uuid.New(), JoinedAt: eventStartedAt.Add(30 * time.Minute), LeftAt: eventEndedAt, DurationMinutes: 90},
		}

		createdLog := &models.EventLog{
			ID:               uuid.New(),
			EventID:          &eventID,
			FactionID:        &factionID,
			LoggedByID:       actorID,
			EventStartedAt:   eventStartedAt,
			EventEndedAt:     eventEndedAt,
			ThresholdPercent: 50,
		}

		mockEventRepo.On("FindByID", ctx, eventID).Return(activeEvent, nil)
		mockEventRepo.On("CreateLog", ctx, mock.AnythingOfType("*models.EventLog")).Return(createdLog, nil).Once()
		mockEventRepo.On("CreateAttendance", ctx, mock.AnythingOfType("*models.EventAttendance")).Return(&models.EventAttendance{}, nil)
		mockEventRepo.On("Update", ctx, mock.MatchedBy(func(e *models.Event) bool {
			return e.ID == eventID && e.Status == "completed"
		})).Return(activeEvent, nil).Once()

		result, err := eventService.LogEventCompletion(ctx, eventID, actorID, nil, eventStartedAt, eventEndedAt, 50, attendees)
		assert.NoError(t, err)
		assert.NotNil(t, result)

		mockEventRepo.AssertExpectations(t)
	})

	t.Run("Cannot Log Completion for Scheduled Event", func(t *testing.T) {
		ctx := context.Background()
		eventID := uuid.New()

		scheduledEvent := &models.Event{
			ID:     eventID,
			Status: "scheduled",
		}

		mockEventRepo.On("FindByID", ctx, eventID).Return(scheduledEvent, nil).Once()

		result, err := eventService.LogEventCompletion(ctx, eventID, uuid.New(), nil, time.Now(), time.Now(), 50, nil)
		assert.Error(t, err)
		assert.Nil(t, result)

		mockEventRepo.AssertExpectations(t)
	})
}

func TestEventService_CancelEvent(t *testing.T) {
	mockEventRepo := new(mocks.MockEventRepository)

	eventService := newEventService(mockEventRepo, nil)

	t.Run("Cancel Scheduled Event", func(t *testing.T) {
		ctx := context.Background()
		eventID := uuid.New()
		actorID := uuid.New()
		reason := "Insufficient participants"

		scheduledEvent := &models.Event{
			ID:         eventID,
			HostUserID: &actorID,
			Status:     "scheduled",
		}

		cancelledEvent := &models.Event{
			ID:           eventID,
			Status:       "cancelled",
			CancelReason: reason,
		}

		mockEventRepo.On("FindByID", ctx, eventID).Return(scheduledEvent, nil).Once()
		mockEventRepo.On("Update", ctx, mock.MatchedBy(func(e *models.Event) bool {
			return e.ID == eventID && e.Status == "cancelled" && e.CancelReason == reason
		})).Return(cancelledEvent, nil).Once()

		event, err := eventService.CancelEvent(ctx, eventID, actorID, reason)
		assert.NoError(t, err)
		assert.NotNil(t, event)
		assert.Equal(t, "cancelled", event.Status)

		mockEventRepo.AssertExpectations(t)
	})

	t.Run("Cannot Cancel Completed Event", func(t *testing.T) {
		ctx := context.Background()
		eventID := uuid.New()
		actorID := uuid.New()

		completedEvent := &models.Event{
			ID:         eventID,
			HostUserID: &actorID,
			Status:     "completed",
		}

		mockEventRepo.On("FindByID", ctx, eventID).Return(completedEvent, nil).Once()

		event, err := eventService.CancelEvent(ctx, eventID, actorID, "Too late")
		assert.Error(t, err)
		assert.Nil(t, event)

		mockEventRepo.AssertExpectations(t)
	})
}

func TestEventService_GetUpcomingEvents(t *testing.T) {
	mockEventRepo := new(mocks.MockEventRepository)

	eventService := newEventService(mockEventRepo, nil)

	t.Run("Get Upcoming Events for Faction", func(t *testing.T) {
		ctx := context.Background()
		factionID := uuid.New()
		limit := 10

		upcomingEvents := []models.Event{
			{
				ID:             uuid.New(),
				FactionID:      &factionID,
				Title:          "Raid 1",
				Status:         "scheduled",
				ScheduledStart: time.Now().Add(24 * time.Hour),
			},
			{
				ID:             uuid.New(),
				FactionID:      &factionID,
				Title:          "Raid 2",
				Status:         "scheduled",
				ScheduledStart: time.Now().Add(48 * time.Hour),
			},
		}

		mockEventRepo.On("FindUpcoming", ctx, factionID, limit).Return(upcomingEvents, nil).Once()

		events, err := eventService.GetUpcomingEvents(ctx, factionID, limit)
		assert.NoError(t, err)
		assert.NotNil(t, events)
		assert.Equal(t, 2, len(events))
		assert.Equal(t, "Raid 1", events[0].Title)

		mockEventRepo.AssertExpectations(t)
	})
}

func TestEventService_GetEventAttendance(t *testing.T) {
	mockEventRepo := new(mocks.MockEventRepository)

	eventService := newEventService(mockEventRepo, nil)

	t.Run("Get Attendance for Completed Event", func(t *testing.T) {
		ctx := context.Background()
		eventID := uuid.New()
		logID := uuid.New()

		eventLogs := []models.EventLog{
			{
				ID:      logID,
				EventID: &eventID,
			},
		}

		attendance := []models.EventAttendance{
			{
				ID:         uuid.New(),
				EventLogID: logID,
				UserID:     uuid.New(),
			},
			{
				ID:         uuid.New(),
				EventLogID: logID,
				UserID:     uuid.New(),
			},
		}

		mockEventRepo.On("ListLogsByEventID", ctx, eventID).Return(eventLogs, nil).Once()
		mockEventRepo.On("ListAttendanceByEventLogID", ctx, logID).Return(attendance, nil).Once()

		result, err := eventService.GetEventAttendance(ctx, eventID)
		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, 2, len(result))

		mockEventRepo.AssertExpectations(t)
	})

	t.Run("Get Attendance Returns Empty When No Logs", func(t *testing.T) {
		ctx := context.Background()
		eventID := uuid.New()

		mockEventRepo.On("ListLogsByEventID", ctx, eventID).Return([]models.EventLog{}, nil).Once()

		result, err := eventService.GetEventAttendance(ctx, eventID)
		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, 0, len(result))

		mockEventRepo.AssertExpectations(t)
	})
}

func TestEventService_UpdateEvent(t *testing.T) {
	mockEventRepo := new(mocks.MockEventRepository)

	eventService := newEventService(mockEventRepo, nil)

	t.Run("Update Event Title and Description", func(t *testing.T) {
		ctx := context.Background()
		eventID := uuid.New()
		newTitle := "Updated Raid Event"
		newDescription := "Updated description"

		existingEvent := &models.Event{
			ID:          eventID,
			Title:       "Old Title",
			Description: "Old description",
			Status:      "scheduled",
		}

		updatedEvent := &models.Event{
			ID:          eventID,
			Title:       newTitle,
			Description: newDescription,
			Status:      "scheduled",
		}

		mockEventRepo.On("FindByID", ctx, eventID).Return(existingEvent, nil).Once()
		mockEventRepo.On("Update", ctx, mock.MatchedBy(func(e *models.Event) bool {
			return e.ID == eventID && e.Title == newTitle && e.Description == newDescription
		})).Return(updatedEvent, nil).Once()

		event, err := eventService.UpdateEvent(ctx, eventID, &newTitle, &newDescription, nil, nil, nil)
		assert.NoError(t, err)
		assert.NotNil(t, event)
		assert.Equal(t, newTitle, event.Title)
		assert.Equal(t, newDescription, event.Description)

		mockEventRepo.AssertExpectations(t)
	})

	t.Run("Cannot Update Non-Scheduled Event", func(t *testing.T) {
		ctx := context.Background()
		eventID := uuid.New()

		completedEvent := &models.Event{
			ID:     eventID,
			Status: "completed",
		}

		mockEventRepo.On("FindByID", ctx, eventID).Return(completedEvent, nil).Once()

		newTitle := "New Title"
		event, err := eventService.UpdateEvent(ctx, eventID, &newTitle, nil, nil, nil, nil)
		assert.Error(t, err)
		assert.Nil(t, event)

		mockEventRepo.AssertExpectations(t)
	})
}

// Helper functions
func uuidPtr(id uuid.UUID) *uuid.UUID {
	return &id
}
