package service

import (
	"github.com/barekit/golang-boilerplate/internal/models"
	"github.com/barekit/golang-boilerplate/internal/repository"
)

type UserService interface {
	GetByID(id uint) (*models.User, error)
}

type userService struct {
	userRepo repository.UserRepository
}

func NewUserService(userRepo repository.UserRepository) UserService {
	return &userService{userRepo: userRepo}
}

func (s *userService) GetByID(id uint) (*models.User, error) {
	return s.userRepo.FindByID(id)
}
