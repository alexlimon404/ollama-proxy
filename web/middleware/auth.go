package middleware

import (
	"net/http"

	"ollama-proxy/database"
	"ollama-proxy/database/model"
	"ollama-proxy/web/session"

	"github.com/gin-gonic/gin"
)

func RequireLogin() gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := session.GetLoginUserID(c)
		if !ok {
			c.Redirect(http.StatusFound, "/login")
			c.Abort()
			return
		}

		var user model.User
		if err := database.DB.First(&user, id).Error; err != nil {
			session.ClearSession(c)
			c.Redirect(http.StatusFound, "/login")
			c.Abort()
			return
		}

		c.Set("currentUser", &user)
		c.Next()
	}
}
