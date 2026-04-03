package middlewares

import (
	"errors"
	"net/http"
	"strings"

	"github.com/1107-adishjain/finguard/pkg/helpers"
	"github.com/gin-gonic/gin"
)

const (
	ContextUserIDKey    = "authenticated_user_id"
	ContextUserRoleKey  = "authenticated_user_role"
	ContextUserEmailKey = "authenticated_user_email"
)

// AuthMiddleware validates bearer JWT and injects identity claims into context.
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "authorization failed", "details": "authorization header is required"})
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "authorization failed", "details": "authorization header format must be Bearer <token>"})
			return
		}

		claims, err := helpers.VerifyJWT(parts[1])
		if err != nil {
			if errors.Is(err, helpers.ErrJWTSecretNotConfigured) {
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "authentication is not configured", "details": err.Error()})
				return
			}
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "authorization failed", "details": "invalid or expired token"})
			return
		}

		c.Set(ContextUserIDKey, claims.UserID)
		c.Set(ContextUserRoleKey, string(claims.Role))
		c.Set(ContextUserEmailKey, claims.Email)
		c.Next()
	}
}
