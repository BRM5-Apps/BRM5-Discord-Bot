package handler

import (
	"net/http"

	dtoreq "github.com/faction-hub/api/internal/dto/request"
	"github.com/faction-hub/api/internal/service"
	apiresponse "github.com/faction-hub/api/pkg/response"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type EventRequestHandler struct {
	svc service.EventRequestService
}

func NewEventRequestHandler(svc service.EventRequestService) *EventRequestHandler {
	return &EventRequestHandler{svc: svc}
}

func (h *EventRequestHandler) RegisterRoutes(group *gin.RouterGroup) {
	group.GET(":factionId/event-requests", h.List)
	group.POST(":factionId/event-requests", h.Create)
	group.POST("/event-requests/:requestId/approve", h.Approve)
	group.POST("/event-requests/:requestId/deny", h.Deny)
}

func (h *EventRequestHandler) List(c *gin.Context) {
	factionID, err := uuid.Parse(c.Param("factionId"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "FACTION_ID_INVALID", "invalid faction id")
		return
	}
	status := c.Query("status")
	items, pagination, svcErr := h.svc.ListRequests(c.Request.Context(), factionID, status, 1, 50)
	if svcErr != nil {
		writeServiceError(c, svcErr, "EVENT_REQUEST_LIST_FAILED", "failed to list event requests")
		return
	}
	apiresponse.Success(c, http.StatusOK, gin.H{"items": items, "pagination": pagination})
}

func (h *EventRequestHandler) Create(c *gin.Context) {
	factionID, err := uuid.Parse(c.Param("factionId"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "FACTION_ID_INVALID", "invalid faction id")
		return
	}
	userID, err := userIDFromContext(c)
	if err != nil {
		writeServiceError(c, err, "AUTH_CONTEXT_INVALID", "invalid auth context")
		return
	}
	var req dtoreq.CreateEventRequestRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
		apiresponse.Error(c, http.StatusBadRequest, "EVENT_REQUEST_BAD_REQUEST", "invalid request body")
		return
	}
	created, svcErr := h.svc.CreateRequest(c.Request.Context(), factionID, userID, service.EventRequestCreateInput{EventTypeID: &req.EventTypeID, Description: req.Description})
	if svcErr != nil {
		writeServiceError(c, svcErr, "EVENT_REQUEST_CREATE_FAILED", "failed to create event request")
		return
	}
	apiresponse.Success(c, http.StatusCreated, created)
}

func (h *EventRequestHandler) Approve(c *gin.Context) {
	requestID, err := uuid.Parse(c.Param("requestId"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "REQUEST_ID_INVALID", "invalid request id")
		return
	}
	reviewerID, err := userIDFromContext(c)
	if err != nil {
		writeServiceError(c, err, "AUTH_CONTEXT_INVALID", "invalid auth context")
		return
	}
	event, svcErr := h.svc.ApproveRequest(c.Request.Context(), requestID, reviewerID)
	if svcErr != nil {
		writeServiceError(c, svcErr, "EVENT_REQUEST_APPROVE_FAILED", "failed to approve request")
		return
	}
	apiresponse.Success(c, http.StatusOK, event)
}

func (h *EventRequestHandler) Deny(c *gin.Context) {
	requestID, err := uuid.Parse(c.Param("requestId"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "REQUEST_ID_INVALID", "invalid request id")
		return
	}
	reviewerID, err := userIDFromContext(c)
	if err != nil {
		writeServiceError(c, err, "AUTH_CONTEXT_INVALID", "invalid auth context")
		return
	}
	var req dtoreq.DenyEventRequestRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
		apiresponse.Error(c, http.StatusBadRequest, "EVENT_REQUEST_BAD_REQUEST", "invalid request body")
		return
	}
	updated, svcErr := h.svc.DenyRequest(c.Request.Context(), requestID, reviewerID, req.Note)
	if svcErr != nil {
		writeServiceError(c, svcErr, "EVENT_REQUEST_DENY_FAILED", "failed to deny request")
		return
	}
	apiresponse.Success(c, http.StatusOK, updated)
}
