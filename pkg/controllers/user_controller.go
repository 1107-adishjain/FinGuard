package controllers

import (
	"errors"
	"net/http"
	"time"

	"github.com/1107-adishjain/finguard/pkg/models"
	"github.com/1107-adishjain/finguard/pkg/services"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserController struct {
	userService *services.UserService
	validate    *validator.Validate
}

type updateUserStatusRequest struct {
	Status string `json:"status" validate:"required,oneof=active inactive"`
}

type updateUserRoleRequest struct {
	Role string `json:"role" validate:"required,oneof=viewer analyst admin"`
}

type managedUserResponse struct {
	ID        string            `json:"id"`
	Name      string            `json:"name"`
	Email     string            `json:"email"`
	Role      models.UserRole   `json:"role"`
	Status    models.UserStatus `json:"status"`
	CreatedAt string            `json:"created_at"`
	UpdatedAt string            `json:"updated_at"`
}

func NewUserController(userService *services.UserService) *UserController {
	return &UserController{
		userService: userService,
		validate:    validator.New(),
	}
}

func (uc *UserController) ListUsers(c *gin.Context) {
	users, err := uc.userService.ListUsers(c.Request.Context())
	if err != nil {
		writeError(c, http.StatusInternalServerError, "failed to list users", err.Error())
		return
	}

	items := make([]managedUserResponse, 0, len(users))
	for _, user := range users {
		items = append(items, toManagedUserResponse(&user))
	}

	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (uc *UserController) UpdateStatus(c *gin.Context) {
	userID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		writeError(c, http.StatusBadRequest, "validation failed", "id must be a valid UUID")
		return
	}

	var req updateUserStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid request payload", err.Error())
		return
	}
	if err := uc.validate.Struct(req); err != nil {
		writeError(c, http.StatusBadRequest, "validation failed", validationDetails(err))
		return
	}

	updatedUser, err := uc.userService.UpdateUserStatus(c.Request.Context(), userID, models.UserStatus(req.Status))
	if err != nil {
		uc.handleUserManagementError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": toManagedUserResponse(updatedUser)})
}

func (uc *UserController) UpdateRole(c *gin.Context) {
	userID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		writeError(c, http.StatusBadRequest, "validation failed", "id must be a valid UUID")
		return
	}

	var req updateUserRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid request payload", err.Error())
		return
	}
	if err := uc.validate.Struct(req); err != nil {
		writeError(c, http.StatusBadRequest, "validation failed", validationDetails(err))
		return
	}

	updatedUser, err := uc.userService.UpdateUserRole(c.Request.Context(), userID, models.UserRole(req.Role))
	if err != nil {
		uc.handleUserManagementError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": toManagedUserResponse(updatedUser)})
}

func (uc *UserController) handleUserManagementError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, services.ErrUserNotFound), errors.Is(err, gorm.ErrRecordNotFound):
		writeError(c, http.StatusNotFound, "user not found", err.Error())
	case errors.Is(err, services.ErrInvalidUserStatus), errors.Is(err, services.ErrInvalidUserRole):
		writeError(c, http.StatusBadRequest, "validation failed", err.Error())
	default:
		writeError(c, http.StatusInternalServerError, "user operation failed", err.Error())
	}
}

func toManagedUserResponse(user *models.User) managedUserResponse {
	return managedUserResponse{
		ID:        user.ID.String(),
		Name:      user.Name,
		Email:     user.Email,
		Role:      user.Role,
		Status:    user.Status,
		CreatedAt: user.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt: user.UpdatedAt.UTC().Format(time.RFC3339),
	}
}
