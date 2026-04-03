package routes

import (
	"net/http"

	"github.com/1107-adishjain/finguard/app"
	"github.com/1107-adishjain/finguard/pkg/controllers"
	"github.com/1107-adishjain/finguard/pkg/middlewares"
	"github.com/1107-adishjain/finguard/pkg/services"
	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

// SetupRouter initializes the API routes and middleware chain.
func SetupRouter(application *app.Application) *gin.Engine {
	router := gin.Default()
	router.Use(middlewares.SecurityHeadersMiddleware())
	router.Use(middlewares.CORSMiddleware())

	recordController := controllers.NewRecordController(services.NewRecordService(application.DB))
	dashboardController := controllers.NewDashboardController(services.NewDashboardService(application.DB))
	userController := controllers.NewUserController(services.NewUserService(application.DB))

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	v1 := router.Group("/api/v1")
	{
		v1.POST("/register", controllers.Register(application))
		v1.POST("/login", controllers.Login(application))
	}

	apiRateLimiter := middlewares.NewRateLimitMiddleware(rate.Limit(5), 20)
	protected := v1.Group("")
	protected.Use(apiRateLimiter)
	protected.Use(middlewares.AuthMiddleware())

	protected.POST("/admin/register", middlewares.AllowAdminOnly(), controllers.Register(application))

	dashboard := protected.Group("/dashboard")
	dashboard.Use(middlewares.AllowDashboardSummaryRoles())
	{
		dashboard.GET("/summary", dashboardController.GetSummary)
	}

	records := protected.Group("/records")
	{
		records.GET("", middlewares.AllowRecordReadRoles(), recordController.ListRecords)
		records.GET("/:id", middlewares.AllowRecordReadRoles(), recordController.GetByID)
		records.POST("", middlewares.AllowRecordWriteRoles(), recordController.Create)
		records.PUT("/:id", middlewares.AllowRecordWriteRoles(), recordController.Update)
		records.DELETE("/:id", middlewares.AllowRecordWriteRoles(), recordController.Delete)
	}

	users := protected.Group("/users")
	users.Use(middlewares.AllowAdminOnly())
	{
		users.GET("", userController.ListUsers)
		users.PUT("/:id/status", userController.UpdateStatus)
		users.PUT("/:id/role", userController.UpdateRole)
	}

	return router
}
