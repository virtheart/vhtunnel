package router

import (
	"github.com/gin-gonic/gin"
)

// SetupAuthRoutes 认证相关路由
func (r *Router) SetupAuthRoutes(group *gin.RouterGroup) {
	group.POST("/register", r.userHandler.Register)
	group.POST("/login", r.userHandler.Login)
}
