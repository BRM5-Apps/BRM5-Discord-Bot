package service

import (
	"context"
	"fmt"

	"github.com/faction-hub/api/internal/models"
	"github.com/faction-hub/api/internal/repository"
	"github.com/google/uuid"
)

type UpdateUserInput struct {
	Username  *string
	AvatarURL *string
}

// UserService contains user profile business logic.
type UserService interface {
	GetUser(ctx context.Context, userID uuid.UUID) (*models.User, error)
	UpdateUser(ctx context.Context, userID uuid.UUID, updates UpdateUserInput) (*models.User, error)
	GetUserFactions(ctx context.Context, userID uuid.UUID) ([]models.Faction, error)
}

type userService struct {
	userRepo    repository.UserRepository
	factionRepo repository.FactionRepository
}

func NewUserService(userRepo repository.UserRepository, factionRepo repository.FactionRepository) UserService {
	return &userService{userRepo: userRepo, factionRepo: factionRepo}
}

func (s *userService) GetUser(ctx context.Context, userID uuid.UUID) (*models.User, error) {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, Internal("USER_GET_FAILED", fmt.Sprintf("get user: %v", err))
	}
	if user == nil {
		return nil, NotFound("USER_NOT_FOUND", "user not found")
	}
	return user, nil
}

func (s *userService) UpdateUser(ctx context.Context, userID uuid.UUID, updates UpdateUserInput) (*models.User, error) {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, Internal("USER_GET_FAILED", fmt.Sprintf("get user: %v", err))
	}
	if user == nil {
		return nil, NotFound("USER_NOT_FOUND", "user not found")
	}

	if updates.Username != nil {
		if *updates.Username == "" {
			return nil, BadRequest("USER_USERNAME_REQUIRED", "username cannot be empty")
		}
		user.Username = *updates.Username
	}
	if updates.AvatarURL != nil {
		user.AvatarURL = *updates.AvatarURL
	}

	updated, err := s.userRepo.Update(ctx, user)
	if err != nil {
		return nil, Internal("USER_UPDATE_FAILED", fmt.Sprintf("update user: %v", err))
	}

	return updated, nil
}

func (s *userService) GetUserFactions(ctx context.Context, userID uuid.UUID) ([]models.Faction, error) {
	factions, _, err := s.factionRepo.ListByUserID(ctx, userID, 1, 100)
	if err != nil {
		return nil, Internal("USER_FACTIONS_FAILED", fmt.Sprintf("list user factions: %v", err))
	}
	return factions, nil
}
