package middleware

import (
	"net/http"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		session := sessions.Default(c)
		userID := session.Get("userID")
		if userID == nil {
			c.Redirect(http.StatusFound, "/login")
			c.Abort()
			return
		}
		c.Set("userID", userID)
		c.Set("username", session.Get("username"))
		c.Set("userRole", session.Get("userRole"))
		c.Set("userName", session.Get("userName"))
		c.Next()
	}
}
