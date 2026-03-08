package handler

import (
	"net/http"
	"time"

	dtoreq "github.com/faction-hub/api/internal/dto/request"
	dtoresp "github.com/faction-hub/api/internal/dto/response"
	"github.com/faction-hub/api/internal/service"
	apiresponse "github.com/faction-hub/api/pkg/response"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)



type EventHandler struct {
	eventService   service.EventService
	eventReqServ   service.EventRequestService
	permissionServ service.PermissionService
}

func NewEventHandler(
	eventService service.EventService,
	eventReqServ service.EventRequestService,
	permissionServ service.PermissionService,
) *EventHandler {
	return &EventHandler{
		eventService:   eventService,
		eventReqServ:   eventReqServ,
		permissionServ: permissionServ,
	}
}

// Create godoc
// @Summary Create a new event
// @Tags events
// @Accept json
// @Produce json
// @Param factionId path string true "Faction ID"
// @Param body body request.CreateEventRequest true "Create event request"
// @Success 201 {object} response.Envelope
// @Failure 400 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/factions/{factionId}/events [post]
func (h *EventHandler) Create(c *gin.Context) {
	factionID, err := uuid.Parse(c.Param("factionId"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "FACTION_ID_INVALID", "invalid faction id")
		return
	}

	hostID, err := userIDFromContext(c)
	if err != nil {
		writeServiceError(c, err, "AUTH_CONTEXT_INVALID", "invalid auth context")
		return
	}

	var req dtoreq.CreateEventRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
		apiresponse.Error(c, http.StatusBadRequest, "EVENT_BAD_REQUEST", "invalid request body")
		return
	}

	// Validate scheduled time if provided
	if req.ScheduledAt != nil && req.ScheduledAt.Before(time.Now()) {
		apiresponse.Error(c, http.StatusBadRequest, "EVENT_INVALID_TIME", "scheduled time must be in the future")
		return
	}

	// Default to current time if not provided
	scheduledAt := time.Now()
	if req.ScheduledAt != nil {
		scheduledAt = *req.ScheduledAt
	}

	event, svcErr := h.eventService.CreateEvent(
		c.Request.Context(),
		factionID,
		hostID,
		req.Title,
		req.Description,
		scheduledAt,
		nil,
		&req.EventTypeID,
	)
	if svcErr != nil {
		writeServiceError(c, svcErr, "EVENT_CREATE_FAILED", "failed to create event")
		return
	}

	apiresponse.Success(c, http.StatusCreated, dtoresp.EventResponse{Event: event})
}

// UpdateEvent godoc
// @Summary Update event details
// @Tags events
// @Accept json
// @Produce json
// @Param factionId path string true "Faction ID"
// @Param eventId path string true "Event ID"
// @Param body body request.UpdateEventRequest true "Update event request"
// @Success 200 {object} response.Envelope
// @Failure 400 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/factions/{factionId}/events/{eventId} [patch]
func (h *EventHandler) UpdateEvent(c *gin.Context) {
	factionID, err := uuid.Parse(c.Param("factionId"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "FACTION_ID_INVALID", "invalid faction id")
		return
	}

	eventID, err := uuid.Parse(c.Param("eventId"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "EVENT_ID_INVALID", "invalid event id")
		return
	}

	var req dtoreq.UpdateEventRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
		apiresponse.Error(c, http.StatusBadRequest, "EVENT_BAD_REQUEST", "invalid request body")
		return
	}

	// Validate scheduled time if provided
	if req.ScheduledAt != nil && req.ScheduledAt.Before(time.Now()) {
		apiresponse.Error(c, http.StatusBadRequest, "EVENT_INVALID_TIME", "scheduled time must be in the future")
		return
	}

	event, svcErr := h.eventService.UpdateEvent(
		c.Request.Context(),
		eventID,
		req.Title,
		req.Description,
		req.ScheduledAt,
		nil,
		nil,
	)
	if svcErr != nil {
		writeServiceError(c, svcErr, "EVENT_UPDATE_FAILED", "failed to update event")
		return
	}

	// Verify event belongs to the requested faction
	if event.FactionID == nil || *event.FactionID != factionID {
		apiresponse.Error(c, http.StatusNotFound, "EVENT_NOT_FOUND", "event not found in this faction")
		return
	}

	apiresponse.Success(c, http.StatusOK, dtoresp.EventResponse{Event: event})
}

// StartEvent godoc
// @Summary Start an event
// @Tags events
// @Accept json
// @Produce json
// @Param factionId path string true "Faction ID"
// @Param eventId path string true "Event ID"
// @Success 200 {object} response.Envelope
// @Failure 400 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/factions/{factionId}/events/{eventId}/start [post]
func (h *EventHandler) StartEvent(c *gin.Context) {
	factionID, err := uuid.Parse(c.Param("factionId"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "FACTION_ID_INVALID", "invalid faction id")
		return
	}

	eventID, err := uuid.Parse(c.Param("eventId"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "EVENT_ID_INVALID", "invalid event id")
		return
	}

	actorID, err := userIDFromContext(c)
	if err != nil {
		writeServiceError(c, err, "AUTH_CONTEXT_INVALID", "invalid auth context")
		return
	}

	event, svcErr := h.eventService.StartEvent(c.Request.Context(), eventID, actorID)
	if svcErr != nil {
		writeServiceError(c, svcErr, "EVENT_START_FAILED", "failed to start event")
		return
	}

	// Verify event belongs to the requested faction
	if event.FactionID == nil || *event.FactionID != factionID {
		apiresponse.Error(c, http.StatusNotFound, "EVENT_NOT_FOUND", "event not found in this faction")
		return
	}

	apiresponse.Success(c, http.StatusOK, dtoresp.EventResponse{Event: event})
}

// CancelEvent godoc
// @Summary Cancel an event
// @Tags events
// @Accept json
// @Produce json
// @Param factionId path string true "Faction ID"
// @Param eventId path string true "Event ID"
// @Param body body request.CancelEventRequest true "Cancel event request"
// @Success 200 {object} response.Envelope
// @Failure 400 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/factions/{factionId}/events/{eventId}/cancel [post]
func (h *EventHandler) CancelEvent(c *gin.Context) {
	factionID, err := uuid.Parse(c.Param("factionId"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "FACTION_ID_INVALID", "invalid faction id")
		return
	}

	eventID, err := uuid.Parse(c.Param("eventId"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "EVENT_ID_INVALID", "invalid event id")
		return
	}

	actorID, err := userIDFromContext(c)
	if err != nil {
		writeServiceError(c, err, "AUTH_CONTEXT_INVALID", "invalid auth context")
		return
	}

	var req dtoreq.CancelEventRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
		apiresponse.Error(c, http.StatusBadRequest, "EVENT_BAD_REQUEST", "invalid request body")
		return
	}

	event, svcErr := h.eventService.CancelEvent(c.Request.Context(), eventID, actorID, req.Reason)
	if svcErr != nil {
		writeServiceError(c, svcErr, "EVENT_CANCEL_FAILED", "failed to cancel event")
		return
	}

	// Verify event belongs to the requested faction
	if event.FactionID == nil || *event.FactionID != factionID {
		apiresponse.Error(c, http.StatusNotFound, "EVENT_NOT_FOUND", "event not found in this faction")
		return
	}

	apiresponse.Success(c, http.StatusOK, dtoresp.EventResponse{Event: event})
}

// GetUpcomingEvents godoc
// @Summary Get upcoming events for a faction
// @Tags events
// @Produce json
// @Param factionId path string true "Faction ID"
// @Success 200 {object} response.Envelope
// @Failure 400 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/factions/{factionId}/events/upcoming [get]
func (h *EventHandler) GetUpcomingEvents(c *gin.Context) {
	factionID, err := uuid.Parse(c.Param("factionId"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "FACTION_ID_INVALID", "invalid faction id")
		return
	}

	events, svcErr := h.eventService.GetUpcomingEvents(c.Request.Context(), factionID, 10)
	if svcErr != nil {
		writeServiceError(c, svcErr, "EVENTS_UPCOMING_FAILED", "failed to get upcoming events")
		return
	}

	apiresponse.Success(c, http.StatusOK, dtoresp.EventsResponse{Events: events})
}

// GetActiveEvents godoc
// @Summary Get active events for a faction
// @Tags events
// @Produce json
// @Param factionId path string true "Faction ID"
// @Success 200 {object} response.Envelope
// @Failure 400 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/factions/{factionId}/events/active [get]
func (h *EventHandler) GetActiveEvents(c *gin.Context) {
	factionID, err := uuid.Parse(c.Param("factionId"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "FACTION_ID_INVALID", "invalid faction id")
		return
	}

	events, svcErr := h.eventService.GetActiveEvents(c.Request.Context(), factionID)
	if svcErr != nil {
		writeServiceError(c, svcErr, "EVENTS_ACTIVE_FAILED", "failed to get active events")
		return
	}

	apiresponse.Success(c, http.StatusOK, dtoresp.EventsResponse{Events: events})
}
