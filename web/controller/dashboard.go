package controller

import (
	"net/http"

	"ollama-proxy/database/model"
	"ollama-proxy/web/service"

	"github.com/gin-gonic/gin"
)

type DashboardController struct {
	Base
	reqSvc    *service.RequestService
	ollamaSvc *service.OllamaServiceSvc
}

func NewDashboardController(reqSvc *service.RequestService, ollamaSvc *service.OllamaServiceSvc) *DashboardController {
	return &DashboardController{reqSvc: reqSvc, ollamaSvc: ollamaSvc}
}

func (dc *DashboardController) Index(c *gin.Context) {
	stats, err := dc.reqSvc.GetDashboardStats()
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{"error": err.Error()})
		return
	}

	services, _ := dc.ollamaSvc.GetAll()

	c.HTML(http.StatusOK, "dashboard.html", gin.H{
		"title":    "Dashboard",
		"active":   "dashboard",
		"user":     c.MustGet("currentUser").(*model.User),
		"stats":    stats,
		"services": services,
	})
}
