package service

import (
	"context"
	"fmt"

	"github.com/faction-hub/api/internal/models"
	"github.com/faction-hub/api/internal/repository"
	"github.com/google/uuid"
)

type FactionHubUpdateInput struct {
	RequesterID uuid.UUID
	Name        *string
	Description *string
	IconURL     *string
}

// FactionHubService contains faction hub business logic.
type FactionHubService interface {
	CreateHub(ctx context.Context, ownerID uuid.UUID, name string) (*models.FactionHub, error)
	GetHub(ctx context.Context, hubID uuid.UUID) (*models.FactionHub, error)
	UpdateHub(ctx context.Context, hubID uuid.UUID, input FactionHubUpdateInput) (*models.FactionHub, error)
	DeleteHub(ctx context.Context, hubID, requesterID uuid.UUID) error
	ListUserHubs(ctx context.Context, userID uuid.UUID) ([]models.FactionHub, error)
	AddFaction(ctx context.Context, hubID, factionID, requesterID uuid.UUID) error
	RemoveFaction(ctx context.Context, hubID, factionID, requesterID uuid.UUID) error
	ListFactions(ctx context.Context, hubID uuid.UUID, page, pageSize int) ([]models.Faction, *repository.Pagination, error)
}

type factionHubService struct {
	hubRepo repository.FactionHubRepository
}

func NewFactionHubService(hubRepo repository.FactionHubRepository) FactionHubService {
	return &factionHubService{hubRepo: hubRepo}
}

func (s *factionHubService) CreateHub(ctx context.Context, ownerID uuid.UUID, name string) (*models.FactionHub, error) {
	if name == "" {
		return nil, BadRequest("HUB_NAME_REQUIRED", "hub name is required")
	}

	hub, err := s.hubRepo.Create(ctx, &models.FactionHub{ID: uuid.New(), Name: name, OwnerID: ownerID, SubscriptionTier: "free"})
	if err != nil {
		return nil, Internal("HUB_CREATE_FAILED", fmt.Sprintf("create hub: %v", err))
	}
	return hub, nil
}

func (s *factionHubService) GetHub(ctx context.Context, hubID uuid.UUID) (*models.FactionHub, error) {
	hub, err := s.hubRepo.FindByID(ctx, hubID)
	if err != nil {
		return nil, Internal("HUB_GET_FAILED", fmt.Sprintf("get hub: %v", err))
	}
	if hub == nil {
		return nil, NotFound("HUB_NOT_FOUND", "hub not found")
	}
	return hub, nil
}

func (s *factionHubService) UpdateHub(ctx context.Context, hubID uuid.UUID, input FactionHubUpdateInput) (*models.FactionHub, error) {
	hub, err := s.hubRepo.FindByID(ctx, hubID)
	if err != nil {
		return nil, Internal("HUB_GET_FAILED", fmt.Sprintf("get hub: %v", err))
	}
	if hub == nil {
		return nil, NotFound("HUB_NOT_FOUND", "hub not found")
	}
	if hub.OwnerID != input.RequesterID {
		return nil, Forbidden("HUB_FORBIDDEN", "only owner can update hub")
	}

	if input.Name != nil && *input.Name != "" {
		hub.Name = *input.Name
	}
	if input.Description != nil {
		hub.Description = *input.Description
	}
	if input.IconURL != nil {
		hub.IconURL = *input.IconURL
	}

	updated, err := s.hubRepo.Update(ctx, hub)
	if err != nil {
		return nil, Internal("HUB_UPDATE_FAILED", fmt.Sprintf("update hub: %v", err))
	}
	return updated, nil
}

func (s *factionHubService) DeleteHub(ctx context.Context, hubID, requesterID uuid.UUID) error {
	hub, err := s.hubRepo.FindByID(ctx, hubID)
	if err != nil {
		return Internal("HUB_GET_FAILED", fmt.Sprintf("get hub: %v", err))
	}
	if hub == nil {
		return NotFound("HUB_NOT_FOUND", "hub not found")
	}
	if hub.OwnerID != requesterID {
		return Forbidden("HUB_FORBIDDEN", "only owner can delete hub")
	}
	if err := s.hubRepo.Delete(ctx, hubID); err != nil {
		return Internal("HUB_DELETE_FAILED", fmt.Sprintf("delete hub: %v", err))
	}
	return nil
}

func (s *factionHubService) ListUserHubs(ctx context.Context, userID uuid.UUID) ([]models.FactionHub, error) {
	hubs, _, err := s.hubRepo.ListByUserID(ctx, userID, 1, 100)
	if err != nil {
		return nil, Internal("HUB_LIST_FAILED", fmt.Sprintf("list hubs: %v", err))
	}
	return hubs, nil
}

func (s *factionHubService) AddFaction(ctx context.Context, hubID, factionID, requesterID uuid.UUID) error {
	hub, err := s.hubRepo.FindByID(ctx, hubID)
	if err != nil {
		return Internal("HUB_GET_FAILED", fmt.Sprintf("get hub: %v", err))
	}
	if hub == nil {
		return NotFound("HUB_NOT_FOUND", "hub not found")
	}
	if hub.OwnerID != requesterID {
		return Forbidden("HUB_FORBIDDEN", "only owner can add faction")
	}
	if err := s.hubRepo.AddFaction(ctx, hubID, factionID); err != nil {
		return Internal("HUB_ADD_FACTION_FAILED", fmt.Sprintf("add faction: %v", err))
	}
	return nil
}

func (s *factionHubService) RemoveFaction(ctx context.Context, hubID, factionID, requesterID uuid.UUID) error {
	hub, err := s.hubRepo.FindByID(ctx, hubID)
	if err != nil {
		return Internal("HUB_GET_FAILED", fmt.Sprintf("get hub: %v", err))
	}
	if hub == nil {
		return NotFound("HUB_NOT_FOUND", "hub not found")
	}
	if hub.OwnerID != requesterID {
		return Forbidden("HUB_FORBIDDEN", "only owner can remove faction")
	}
	if err := s.hubRepo.RemoveFaction(ctx, hubID, factionID); err != nil {
		return Internal("HUB_REMOVE_FACTION_FAILED", fmt.Sprintf("remove faction: %v", err))
	}
	return nil
}

func (s *factionHubService) ListFactions(ctx context.Context, hubID uuid.UUID, page, pageSize int) ([]models.Faction, *repository.Pagination, error) {
	factions, pagination, err := s.hubRepo.ListFactions(ctx, hubID, page, pageSize)
	if err != nil {
		return nil, nil, Internal("HUB_FACTIONS_LIST_FAILED", fmt.Sprintf("list factions: %v", err))
	}
	return factions, pagination, nil
}
