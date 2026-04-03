package middlewares

import (
	"net/http"

	"github.com/1107-adishjain/finguard/pkg/models"
	"github.com/gin-gonic/gin"
)

// RoleMiddleware authorizes requests based on required roles.
type RoleAuth struct {
	AllowedRoles []models.UserRole
}

// NewRoleMiddleware creates role-based authorization middleware.
func NewRoleMiddleware(allowedRoles ...models.UserRole) gin.HandlerFunc {
	return func(c *gin.Context) {
		roleValue, exists := c.Get(ContextUserRoleKey)
		if !exists {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "missing user role in context", "details": "authenticated role claim is required"})
			return
		}

		roleString, ok := roleValue.(string)
		if !ok || roleString == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid authentication context", "details": "role claim is malformed"})
			return
		}

		userRole := models.UserRole(roleString)

		isAllowed := false
		for _, allowed := range allowedRoles {
			if userRole == allowed {
				isAllowed = true
				break
			}
		}

		if !isAllowed {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "insufficient role permissions", "details": "role is not allowed for this endpoint"})
			return
		}

		c.Next()
	}
}

// AllowDashboardSummaryRoles allows viewer, analyst, and admin for summary access.
func AllowDashboardSummaryRoles() gin.HandlerFunc {
	return NewRoleMiddleware(models.RoleViewer, models.RoleAnalyst, models.RoleAdmin)
}

// AllowRecordReadRoles allows analyst and admin for record read endpoints.
func AllowRecordReadRoles() gin.HandlerFunc {
	return NewRoleMiddleware(models.RoleAnalyst, models.RoleAdmin)
}

// AllowRecordWriteRoles allows admin only for record mutations.
func AllowRecordWriteRoles() gin.HandlerFunc {
	return NewRoleMiddleware(models.RoleAdmin)
}

// AllowAdminOnly allows admin-only management endpoints.
func AllowAdminOnly() gin.HandlerFunc {
	return NewRoleMiddleware(models.RoleAdmin)
}
