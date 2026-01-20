package router

import (
	"github.com/gin-gonic/gin"
)

// SetupUserRoutes 前台用户路由
func (r *Router) SetupUserRoutes(group *gin.RouterGroup) {
	group.GET("/me", r.userHandler.GetCurrentUser)
}
