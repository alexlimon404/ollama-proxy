package controller

import (
	"net/http"
	"strconv"

	"ollama-proxy/database/model"
	"ollama-proxy/web/service"

	"github.com/gin-gonic/gin"
)

type ServicesController struct {
	Base
	ollamaSvc *service.OllamaServiceSvc
	onReload  func()
}

func NewServicesController(ollamaSvc *service.OllamaServiceSvc, onReload func()) *ServicesController {
	return &ServicesController{ollamaSvc: ollamaSvc, onReload: onReload}
}

func (sc *ServicesController) List(c *gin.Context) {
	services, err := sc.ollamaSvc.GetAll()
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{"error": err.Error()})
		return
	}

	c.HTML(http.StatusOK, "services.html", gin.H{
		"title":    "Ollama Services",
		"active":   "services",
		"user":     c.MustGet("currentUser").(*model.User),
		"services": services,
	})
}

func (sc *ServicesController) Create(c *gin.Context) {
	name := c.PostForm("name")
	rawURL := c.PostForm("url")
	weight, _ := strconv.Atoi(c.DefaultPostForm("weight", "1"))

	if name == "" || rawURL == "" {
		c.Redirect(http.StatusFound, "/admin/services?error=Name+and+URL+are+required")
		return
	}

	if _, err := sc.ollamaSvc.Create(name, rawURL, weight); err != nil {
		c.Redirect(http.StatusFound, "/admin/services?error="+err.Error())
		return
	}

	sc.onReload()
	c.Redirect(http.StatusFound, "/admin/services")
}

func (sc *ServicesController) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.Redirect(http.StatusFound, "/admin/services?error=Invalid+ID")
		return
	}

	name := c.PostForm("name")
	rawURL := c.PostForm("url")
	enabled := c.PostForm("enabled") == "1"
	weight, _ := strconv.Atoi(c.DefaultPostForm("weight", "1"))

	if err := sc.ollamaSvc.Update(uint(id), name, rawURL, enabled, weight); err != nil {
		c.Redirect(http.StatusFound, "/admin/services?error="+err.Error())
		return
	}

	sc.onReload()
	c.Redirect(http.StatusFound, "/admin/services")
}

func (sc *ServicesController) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.Redirect(http.StatusFound, "/admin/services?error=Invalid+ID")
		return
	}

	if err := sc.ollamaSvc.Delete(uint(id)); err != nil {
		c.Redirect(http.StatusFound, "/admin/services?error="+err.Error())
		return
	}

	sc.onReload()
	c.Redirect(http.StatusFound, "/admin/services")
}

func (sc *ServicesController) Ping(c *gin.Context) {
	rawURL := c.Query("url")
	ok := sc.ollamaSvc.Ping(rawURL)
	c.JSON(http.StatusOK, gin.H{"ok": ok})
}
