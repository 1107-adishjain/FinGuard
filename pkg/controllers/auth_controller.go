package controllers

import (
	"errors"
	"net/http"
	"strings"

	"github.com/1107-adishjain/finguard/app"
	"github.com/1107-adishjain/finguard/pkg/middlewares"
	"github.com/1107-adishjain/finguard/pkg/models"
	"github.com/1107-adishjain/finguard/pkg/services"
	"github.com/gin-gonic/gin"
)

type RegisterRequest struct {
	Name     string `json:"name" binding:"required,min=2,max=120"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8,max=72"`
	Role     string `json:"role" binding:"required,oneof=viewer analyst admin"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type UserResponse struct {
	ID        string            `json:"id"`
	Name      string            `json:"name"`
	Email     string            `json:"email"`
	Role      models.UserRole   `json:"role"`
	Status    models.UserStatus `json:"status"`
	CreatedAt string            `json:"created_at"`
	UpdatedAt string            `json:"updated_at"`
}

type TokenResponse struct {
	AccessToken string       `json:"access_token"`
	User        UserResponse `json:"user"`
}

// Register handles user registration.
func Register(app *app.Application) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req RegisterRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			writeError(c, http.StatusBadRequest, "invalid request payload", err.Error())
			return
		}

		authService := services.NewAuthService(app.DB)
		creatorRole := extractCreatorRole(c)

		user, err := authService.Register(c.Request.Context(), services.RegisterPayload{
			Name:     strings.TrimSpace(req.Name),
			Email:    strings.TrimSpace(req.Email),
			Password: req.Password,
			Role:     models.UserRole(req.Role),
		}, creatorRole)
		if err != nil {
			switch {
			case errors.Is(err, services.ErrEmailAlreadyExists):
				writeError(c, http.StatusConflict, "registration failed", err.Error())
			case errors.Is(err, services.ErrWeakPassword):
				writeError(c, http.StatusBadRequest, "validation failed", err.Error())
			case errors.Is(err, services.ErrRoleRequired), errors.Is(err, services.ErrInvalidRole):
				writeError(c, http.StatusBadRequest, "validation failed", err.Error())
			case errors.Is(err, services.ErrAdminRoleForbidden):
				writeError(c, http.StatusForbidden, "registration failed", err.Error())
			default:
				writeError(c, http.StatusInternalServerError, "failed to register user", err.Error())
			}
			return
		}

		c.JSON(http.StatusCreated, gin.H{"message": "user registered successfully", "data": toUserResponse(user)})
	}
}

// Login handles user authentication and returns tokens.
func Login(app *app.Application) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req LoginRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			writeError(c, http.StatusBadRequest, "invalid request payload", err.Error())
			return
		}

		authService := services.NewAuthService(app.DB)
		accessToken, refreshToken, user, err := authService.Login(c.Request.Context(), req.Email, req.Password)
		if err != nil {
			switch {
			case errors.Is(err, services.ErrInvalidCredentials):
				writeError(c, http.StatusUnauthorized, "login failed", err.Error())
			case errors.Is(err, services.ErrInactiveUser):
				writeError(c, http.StatusForbidden, "login failed", err.Error())
			default:
				writeError(c, http.StatusInternalServerError, "failed to login", err.Error())
			}
			return
		}

		secureCookie := strings.EqualFold(app.Config.GinMode, "release")
		c.SetSameSite(http.SameSiteStrictMode)
		c.SetCookie("refresh_token", refreshToken, 7*24*60*60, "/", "", secureCookie, true)

		c.JSON(http.StatusOK, gin.H{
			"message": "login successful",
			"data": TokenResponse{
				AccessToken: accessToken,
				User:        toUserResponse(user),
			},
		})
	}
}

func extractCreatorRole(c *gin.Context) models.UserRole {
	roleValue, exists := c.Get(middlewares.ContextUserRoleKey)
	if !exists {
		return ""
	}
	roleString, ok := roleValue.(string)
	if !ok {
		return ""
	}
	return models.UserRole(roleString)
}

func toUserResponse(user *models.User) UserResponse {
	return UserResponse{
		ID:        user.ID.String(),
		Name:      user.Name,
		Email:     user.Email,
		Role:      user.Role,
		Status:    user.Status,
		CreatedAt: user.CreatedAt.UTC().Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt: user.UpdatedAt.UTC().Format("2006-01-02T15:04:05Z07:00"),
	}
}
