package session

import (
	"ollama-proxy/database/model"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

const keyLoginUser = "login_user_id"

func SetLoginUser(c *gin.Context, user *model.User) {
	s := sessions.Default(c)
	// store as int — gob handles basic int types reliably in cookie store
	s.Set(keyLoginUser, int(user.ID))
	s.Save()
}

func GetLoginUserID(c *gin.Context) (uint, bool) {
	s := sessions.Default(c)
	v := s.Get(keyLoginUser)
	if v == nil {
		return 0, false
	}
	id, ok := v.(int)
	if !ok || id <= 0 {
		return 0, false
	}
	return uint(id), true
}

func ClearSession(c *gin.Context) {
	s := sessions.Default(c)
	s.Clear()
	s.Save()
}
