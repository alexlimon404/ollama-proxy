package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Base struct{}

func (b *Base) ok(c *gin.Context, data any) {
	c.JSON(http.StatusOK, gin.H{"ok": true, "data": data})
}

func (b *Base) fail(c *gin.Context, status int, msg string) {
	c.JSON(status, gin.H{"ok": false, "error": msg})
}

func (b *Base) redirect(c *gin.Context, path string) {
	c.Redirect(http.StatusFound, path)
}
