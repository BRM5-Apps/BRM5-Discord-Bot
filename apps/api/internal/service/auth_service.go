package service

import (
	"errors"

	"github.com/barekit/golang-boilerplate/internal/models"
	"github.com/barekit/golang-boilerplate/internal/repository"
	"gorm.io/gorm"
)

type AuthService interface {
	Login(email, password string) (string, error)
	Register(email, password string) error
}

type authService struct {
	userRepo   repository.UserRepository
	roleRepo   repository.RoleRepository
	jwtService JWTService
}

func NewAuthService(userRepo repository.UserRepository, roleRepo repository.RoleRepository, jwtService JWTService) AuthService {
	return &authService{
		userRepo:   userRepo,
		roleRepo:   roleRepo,
		jwtService: jwtService,
	}
}

func (s *authService) Login(email, password string) (string, error) {
	user, err := s.userRepo.FindByEmail(email)
	if err != nil {
		return "", errors.New("invalid credentials")
	}

	if err := user.CheckPassword(password); err != nil {
		return "", errors.New("invalid credentials")
	}

	return s.jwtService.GenerateToken(user.ID, user.Role.Name)
}

func (s *authService) Register(email, password string) error {
	existingUser, _ := s.userRepo.FindByEmail(email)
	if existingUser != nil {
		return errors.New("email already exists")
	}

	// Default role: User
	role, err := s.roleRepo.FindByName("User")
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Create default role if not exists (for boilerplate simplicity)
			role = &models.Role{Name: "User", Description: "Standard user"}
			if err := s.roleRepo.Create(role); err != nil {
				return err
			}
		} else {
			return err
		}
	}

	newUser := &models.User{
		Email:    email,
		Password: password,
		RoleID:   role.ID,
	}

	return s.userRepo.Create(newUser)
}
