package middleware

import (
	"net/http"
	"vhtunnel/console/models"
	"vhtunnel/console/response"

	"github.com/gin-gonic/gin"
)

func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		role := c.GetString("role")
		if models.UserType(role) != models.UserTypeAdmin {
			response.ErrorWithStatus(c, http.StatusForbidden, 403, "permission denied")
			c.Abort()
			return
		}
		c.Next()
	}
}
