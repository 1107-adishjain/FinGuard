package services

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/1107-adishjain/finguard/pkg/helpers"
	"github.com/1107-adishjain/finguard/pkg/models"
	"gorm.io/gorm"
)

var (
	ErrEmailAlreadyExists = errors.New("email already registered")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrAdminRoleForbidden = errors.New("admin role creation requires admin privileges")
	ErrInactiveUser       = errors.New("account is deactivated")
	ErrRoleRequired       = errors.New("role is required")
	ErrInvalidRole        = errors.New("invalid role")
	ErrWeakPassword       = errors.New("password must be at least 8 characters and include uppercase, lowercase, number, and special character")
)

var (
	upperRegexp   = regexp.MustCompile(`[A-Z]`)
	lowerRegexp   = regexp.MustCompile(`[a-z]`)
	numberRegexp  = regexp.MustCompile(`[0-9]`)
	specialRegexp = regexp.MustCompile(`[^A-Za-z0-9]`)
)

type AuthService struct {
	db *gorm.DB
}

func NewAuthService(db *gorm.DB) *AuthService {
	return &AuthService{db: db}
}

type RegisterPayload struct {
	Name     string
	Email    string
	Password string
	Role     models.UserRole
}

// Register creates a new user account.
func (s *AuthService) Register(ctx context.Context, payload RegisterPayload, creatorRole models.UserRole) (*models.User, error) {
	email := strings.ToLower(strings.TrimSpace(payload.Email))
	name := strings.TrimSpace(payload.Name)

	requestedRole := payload.Role
	if requestedRole == "" {
		return nil, ErrRoleRequired
	}
	if !models.IsValidRole(requestedRole) {
		return nil, ErrInvalidRole
	}
	if requestedRole == models.RoleAdmin && creatorRole != models.RoleAdmin {
		return nil, ErrAdminRoleForbidden
	}
	if !isStrongPassword(payload.Password) {
		return nil, ErrWeakPassword
	}

	var existing models.User
	err := s.db.WithContext(ctx).Where("email = ?", email).First(&existing).Error
	if err == nil {
		return nil, ErrEmailAlreadyExists
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("failed to check existing user: %w", err)
	}

	passwordHash, err := helpers.HashPassword(payload.Password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	user := &models.User{
		Name:         name,
		Email:        email,
		PasswordHash: passwordHash,
		Role:         requestedRole,
		Status:       models.StatusActive,
	}

	if err := s.db.WithContext(ctx).Create(user).Error; err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return user, nil
}

// Login authenticates a user and returns tokens.
func (s *AuthService) Login(ctx context.Context, email, password string) (accessToken, refreshToken string, user *models.User, err error) {
	normalizedEmail := strings.ToLower(strings.TrimSpace(email))

	user = &models.User{}
	err = s.db.WithContext(ctx).Where("email = ?", normalizedEmail).First(user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", "", nil, ErrInvalidCredentials
		}
		return "", "", nil, fmt.Errorf("failed to fetch user: %w", err)
	}

	if user.Status != models.StatusActive {
		return "", "", nil, ErrInactiveUser
	}
	if !helpers.VerifyPassword(password, user.PasswordHash) {
		return "", "", nil, ErrInvalidCredentials
	}

	accessToken, refreshToken, err = helpers.GenerateJWT(user.ID, user.Email, user.Role)
	if err != nil {
		return "", "", nil, fmt.Errorf("failed to generate jwt: %w", err)
	}

	return accessToken, refreshToken, user, nil
}

func isStrongPassword(password string) bool {
	if len(password) < 8 {
		return false
	}

	hasUpper := upperRegexp.MatchString(password)
	hasLower := lowerRegexp.MatchString(password)
	hasNumber := numberRegexp.MatchString(password)
	hasSpecial := specialRegexp.MatchString(password)

	return hasUpper && hasLower && hasNumber && hasSpecial
}
