package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/1107-adishjain/finguard/pkg/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrUserNotFound      = errors.New("user not found")
	ErrInvalidUserStatus = errors.New("invalid user status")
	ErrInvalidUserRole   = errors.New("invalid user role")
)

type UserService struct {
	db *gorm.DB
}

func NewUserService(db *gorm.DB) *UserService {
	return &UserService{db: db}
}

func (s *UserService) ListUsers(ctx context.Context) ([]models.User, error) {
	var users []models.User
	if err := s.db.WithContext(ctx).Order("created_at DESC").Find(&users).Error; err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}
	return users, nil
}

func (s *UserService) UpdateUserStatus(ctx context.Context, userID uuid.UUID, status models.UserStatus) (*models.User, error) {
	if !models.IsValidStatus(status) {
		return nil, ErrInvalidUserStatus
	}

	user := &models.User{}
	if err := s.db.WithContext(ctx).First(user, "id = ?", userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("failed to fetch user: %w", err)
	}

	user.Status = status
	if err := s.db.WithContext(ctx).Save(user).Error; err != nil {
		return nil, fmt.Errorf("failed to update user status: %w", err)
	}

	return user, nil
}

func (s *UserService) UpdateUserRole(ctx context.Context, userID uuid.UUID, role models.UserRole) (*models.User, error) {
	if !models.IsValidRole(role) {
		return nil, ErrInvalidUserRole
	}

	user := &models.User{}
	if err := s.db.WithContext(ctx).First(user, "id = ?", userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("failed to fetch user: %w", err)
	}

	user.Role = role
	if err := s.db.WithContext(ctx).Save(user).Error; err != nil {
		return nil, fmt.Errorf("failed to update user role: %w", err)
	}

	return user, nil
}
