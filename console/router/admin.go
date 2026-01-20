package router

import (
	"github.com/gin-gonic/gin"
)

// SetupAdminRoutes 后台管理路由
func (r *Router) SetupAdminRoutes(group *gin.RouterGroup) {
	group.GET("", r.userHandler.GetUserList)
	group.GET("/:id", r.userHandler.GetUser)
	group.PUT("/:id", r.userHandler.UpdateUser)
	group.DELETE("/:id", r.userHandler.DeleteUser)
}
