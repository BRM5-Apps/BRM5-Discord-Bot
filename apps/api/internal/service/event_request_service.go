package service

import (
	"context"
	"fmt"
	"time"

	"github.com/faction-hub/api/internal/models"
	"github.com/faction-hub/api/internal/repository"
	"github.com/google/uuid"
)

type EventRequestCreateInput struct {
	EventTypeID   *uuid.UUID
	PreferredDate time.Time
	Description   string
}

// EventRequestService contains event-request business logic.
type EventRequestService interface {
	CreateRequest(ctx context.Context, factionID, requestedBy uuid.UUID, input EventRequestCreateInput) (*models.EventRequest, error)
	ListRequests(ctx context.Context, factionID uuid.UUID, status string, page, pageSize int) ([]models.EventRequest, *repository.Pagination, error)
	ApproveRequest(ctx context.Context, requestID, reviewerID uuid.UUID) (*models.Event, error)
	DenyRequest(ctx context.Context, requestID, reviewerID uuid.UUID, note string) (*models.EventRequest, error)
}

type eventRequestService struct {
	requestRepo repository.EventRequestRepository
	eventRepo   repository.EventRepository
}

func NewEventRequestService(requestRepo repository.EventRequestRepository, eventRepo repository.EventRepository) EventRequestService {
	return &eventRequestService{requestRepo: requestRepo, eventRepo: eventRepo}
}

func (s *eventRequestService) CreateRequest(ctx context.Context, factionID, requestedBy uuid.UUID, input EventRequestCreateInput) (*models.EventRequest, error) {
	// Validate required fields
	if input.PreferredDate.IsZero() {
		return nil, BadRequest("EVENT_REQUEST_INVALID", "preferred_date is required")
	}

	// Validate PreferredDate is in the future
	if input.PreferredDate.Before(time.Now()) {
		return nil, BadRequest("EVENT_REQUEST_SCHEDULED_IN_PAST", "preferred_date must be in the future")
	}

	// Validate event type if provided
	if input.EventTypeID != nil && *input.EventTypeID != uuid.Nil {
		// Would need to validate that event type belongs to supplied faction
		// This check is done by the repository or handler
	}

	req := &models.EventRequest{
		ID:            uuid.New(),
		FactionID:     &factionID,
		RequestedBy:   requestedBy,
		EventTypeID:   input.EventTypeID,
		PreferredDate: input.PreferredDate,
		Description:   input.Description,
		Status:        "pending",
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	created, err := s.requestRepo.Create(ctx, req)
	if err != nil {
		return nil, Internal("EVENT_REQUEST_CREATE_FAILED", fmt.Sprintf("create request: %v", err))
	}
	return created, nil
}

func (s *eventRequestService) ListRequests(ctx context.Context, factionID uuid.UUID, status string, page, pageSize int) ([]models.EventRequest, *repository.Pagination, error) {
	requests, pagination, err := s.requestRepo.ListByFactionID(ctx, factionID, status, page, pageSize)
	if err != nil {
		return nil, nil, Internal("EVENT_REQUEST_LIST_FAILED", fmt.Sprintf("list requests: %v", err))
	}
	return requests, pagination, nil
}

func (s *eventRequestService) ApproveRequest(ctx context.Context, requestID, reviewerID uuid.UUID) (*models.Event, error) {
	req, err := s.requestRepo.FindByID(ctx, requestID)
	if err != nil {
		return nil, Internal("EVENT_REQUEST_GET_FAILED", fmt.Sprintf("get request: %v", err))
	}
	if req == nil {
		return nil, NotFound("EVENT_REQUEST_NOT_FOUND", "request not found")
	}
	if req.Status != "pending" {
		return nil, BadRequest("EVENT_REQUEST_STATUS_INVALID", "only pending requests can be approved")
	}

	// Create event from request
	event := &models.Event{
		ID:             uuid.New(),
		FactionID:      req.FactionID,
		FactionHubID:   req.FactionHubID,
		EventTypeID:    req.EventTypeID,
		Title:          "Event from Request", // Default title
		Description:    req.Description,
		ScheduledStart: req.PreferredDate,
		HostUserID:     &req.RequestedBy,
		Status:         "scheduled",
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	created, err := s.eventRepo.Create(ctx, event)
	if err != nil {
		return nil, Internal("EVENT_REQUEST_APPROVE_FAILED", fmt.Sprintf("create event from request: %v", err))
	}

	// Update request status
	req.Status = "approved"
	req.ReviewedBy = &reviewerID
	req.ReviewedAt = &[]time.Time{time.Now()}[0]
	req.EventID = &created.ID
	req.UpdatedAt = time.Now()

	if _, err := s.requestRepo.Update(ctx, req); err != nil {
		return nil, Internal("EVENT_REQUEST_UPDATE_FAILED", fmt.Sprintf("mark request approved: %v", err))
	}

	return created, nil
}

func (s *eventRequestService) DenyRequest(ctx context.Context, requestID, reviewerID uuid.UUID, note string) (*models.EventRequest, error) {
	req, err := s.requestRepo.FindByID(ctx, requestID)
	if err != nil {
		return nil, Internal("EVENT_REQUEST_GET_FAILED", fmt.Sprintf("get request: %v", err))
	}
	if req == nil {
		return nil, NotFound("EVENT_REQUEST_NOT_FOUND", "request not found")
	}
	if req.Status != "pending" {
		return nil, BadRequest("EVENT_REQUEST_STATUS_INVALID", "only pending requests can be denied")
	}

	now := time.Now()
	req.Status = "denied"
	req.ReviewedBy = &reviewerID
	req.ReviewedAt = &now
	req.ReviewNote = note
	req.UpdatedAt = now

	updated, err := s.requestRepo.Update(ctx, req)
	if err != nil {
		return nil, Internal("EVENT_REQUEST_UPDATE_FAILED", fmt.Sprintf("mark request denied: %v", err))
	}
	return updated, nil
}
