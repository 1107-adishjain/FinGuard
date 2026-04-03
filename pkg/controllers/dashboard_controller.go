package controllers

import (
	"net/http"

	"github.com/1107-adishjain/finguard/pkg/services"
	"github.com/gin-gonic/gin"
)

type DashboardController struct {
	dashboardService *services.DashboardService
}

func NewDashboardController(dashboardService *services.DashboardService) *DashboardController {
	return &DashboardController{dashboardService: dashboardService}
}

func (dc *DashboardController) GetSummary(c *gin.Context) {
	summary, err := dc.dashboardService.GetSummary(c.Request.Context())
	if err != nil {
		writeError(c, http.StatusInternalServerError, "failed to fetch dashboard summary", err.Error())
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": summary})
}
