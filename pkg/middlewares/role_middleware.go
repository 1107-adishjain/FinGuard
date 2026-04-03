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
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "missing user role in context"})
			return
		}

		roleString, ok := roleValue.(string)
		if !ok || roleString == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid authentication context"})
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
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "insufficient role permissions"})
			return
		}

		c.Next()
	}
}
