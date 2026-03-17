package controller

import (
	"net/http"
	"strconv"

	"ollama-proxy/database/model"
	"ollama-proxy/web/service"

	"github.com/gin-gonic/gin"
)

type UsersController struct {
	Base
	userSvc *service.UserService
}

func NewUsersController(userSvc *service.UserService) *UsersController {
	return &UsersController{userSvc: userSvc}
}

func (uc *UsersController) List(c *gin.Context) {
	users, err := uc.userSvc.GetAll()
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{"error": err.Error()})
		return
	}

	c.HTML(http.StatusOK, "users.html", gin.H{
		"title":  "Users",
		"active": "users",
		"user":   c.MustGet("currentUser").(*model.User),
		"users":  users,
	})
}

func (uc *UsersController) Create(c *gin.Context) {
	username := c.PostForm("username")
	password := c.PostForm("password")

	if username == "" || password == "" {
		c.Redirect(http.StatusFound, "/admin/users?error=Username+and+password+required")
		return
	}

	if _, err := uc.userSvc.Create(username, password); err != nil {
		c.Redirect(http.StatusFound, "/admin/users?error="+err.Error())
		return
	}

	c.Redirect(http.StatusFound, "/admin/users")
}

func (uc *UsersController) ChangePassword(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.Redirect(http.StatusFound, "/admin/users?error=Invalid+ID")
		return
	}

	password := c.PostForm("password")
	if password == "" {
		c.Redirect(http.StatusFound, "/admin/users?error=Password+required")
		return
	}

	if err := uc.userSvc.ChangePassword(uint(id), password); err != nil {
		c.Redirect(http.StatusFound, "/admin/users?error="+err.Error())
		return
	}

	c.Redirect(http.StatusFound, "/admin/users")
}

func (uc *UsersController) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.Redirect(http.StatusFound, "/admin/users?error=Invalid+ID")
		return
	}

	if err := uc.userSvc.Delete(uint(id)); err != nil {
		c.Redirect(http.StatusFound, "/admin/users?error="+err.Error())
		return
	}

	c.Redirect(http.StatusFound, "/admin/users")
}
