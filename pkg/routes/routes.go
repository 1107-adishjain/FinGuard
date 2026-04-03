package routes

import (
	"net/http"

	"github.com/1107-adishjain/finguard/app"
	"github.com/1107-adishjain/finguard/pkg/controllers"
	"github.com/1107-adishjain/finguard/pkg/middlewares"
	"github.com/1107-adishjain/finguard/pkg/models"
	"github.com/gin-gonic/gin"
)

// SetupRouter initializes and returns the Gin engine with all routes.
func SetupRouter(application *app.Application) *gin.Engine {
	router := gin.Default()

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Public auth routes
	v1 := router.Group("/api/v1")
	{
		v1.POST("/register", controllers.Register(application))
		v1.POST("/login", controllers.Login(application))
	}

	// Protected admin routes
	admin := v1.Group("")
	admin.Use(middlewares.AuthMiddleware())
	admin.Use(middlewares.NewRoleMiddleware(models.RoleAdmin))
	{
		admin.POST("/admin/register", controllers.Register(application))
	}

	return router
}
