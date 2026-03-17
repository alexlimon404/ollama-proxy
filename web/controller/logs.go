package controller

import (
	"net/http"
	"strconv"
	"time"

	"ollama-proxy/database/model"
	"ollama-proxy/web/service"

	"github.com/gin-gonic/gin"
)

type LogsController struct {
	Base
	reqSvc    *service.RequestService
	ollamaSvc *service.OllamaServiceSvc
}

func NewLogsController(reqSvc *service.RequestService, ollamaSvc *service.OllamaServiceSvc) *LogsController {
	return &LogsController{reqSvc: reqSvc, ollamaSvc: ollamaSvc}
}

func (lc *LogsController) List(c *gin.Context) {
	f := service.LogFilter{
		Path:     c.Query("path"),
		ClientIP: c.Query("ip"),
		Page:     queryInt(c, "page", 1),
		PageSize: 50,
	}

	if s := c.Query("status"); s != "" {
		f.Status, _ = strconv.Atoi(s)
	}
	if s := c.Query("service_id"); s != "" {
		id, _ := strconv.ParseUint(s, 10, 64)
		f.ServiceID = uint(id)
	}
	if s := c.Query("from"); s != "" {
		f.From, _ = time.Parse("2006-01-02", s)
	}
	if s := c.Query("to"); s != "" {
		t, err := time.Parse("2006-01-02", s)
		if err == nil {
			f.To = t.Add(24*time.Hour - time.Second)
		}
	}

	page, err := lc.reqSvc.List(f)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{"error": err.Error()})
		return
	}

	services, _ := lc.ollamaSvc.GetAll()

	c.HTML(http.StatusOK, "logs.html", gin.H{
		"title":    "Request Logs",
		"active":   "logs",
		"user":     c.MustGet("currentUser").(*model.User),
		"page":     page,
		"filter":   f,
		"services": services,
	})
}

func (lc *LogsController) Detail(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.HTML(http.StatusBadRequest, "error.html", gin.H{"error": "invalid id"})
		return
	}

	log, err := lc.reqSvc.GetByID(uint(id))
	if err != nil {
		c.HTML(http.StatusNotFound, "error.html", gin.H{"error": "log not found"})
		return
	}

	c.HTML(http.StatusOK, "log_detail.html", gin.H{
		"title":  "Log Detail",
		"active": "logs",
		"user":   c.MustGet("currentUser").(*model.User),
		"log":    log,
	})
}

func queryInt(c *gin.Context, key string, def int) int {
	if v := c.Query(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return def
}
