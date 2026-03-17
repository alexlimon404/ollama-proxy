package controller

import (
	"net/http"

	"ollama-proxy/web/service"
	"ollama-proxy/web/session"

	"github.com/gin-gonic/gin"
)

type AuthController struct {
	Base
	userSvc *service.UserService
}

func NewAuthController(userSvc *service.UserService) *AuthController {
	return &AuthController{userSvc: userSvc}
}

func (ac *AuthController) LoginPage(c *gin.Context) {
	_, ok := session.GetLoginUserID(c)
	if ok {
		c.Redirect(http.StatusFound, "/admin/")
		return
	}
	c.HTML(http.StatusOK, "login.html", gin.H{
		"title": "Login",
		"error": c.Query("error"),
	})
}

func (ac *AuthController) Login(c *gin.Context) {
	username := c.PostForm("username")
	password := c.PostForm("password")

	user, err := ac.userSvc.CheckCredentials(username, password)
	if err != nil {
		c.Redirect(http.StatusFound, "/login?error=Invalid+credentials")
		return
	}

	session.SetLoginUser(c, user)
	c.Redirect(http.StatusFound, "/admin/")
}

func (ac *AuthController) Logout(c *gin.Context) {
	session.ClearSession(c)
	c.Redirect(http.StatusFound, "/login")
}
