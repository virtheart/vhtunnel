package router

import (
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"vhtunnel/console/config"
	"vhtunnel/console/handlers"
	"vhtunnel/console/middleware"
)

// Router 路由管理器
type Router struct {
	userHandler *handlers.UserHandler
}

// NewRouter 创建路由管理器
func NewRouter() *Router {
	return &Router{
		userHandler: handlers.NewUserHandler(),
	}
}

// Setup 设置路由
func (r *Router) Setup() *gin.Engine {
	gin.SetMode(config.GlobalConfig.Server.Mode)
	engine := gin.New()
	engine.Use(gin.Recovery())
	engine.Use(gin.Logger())

	// Swagger UI
	engine.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := engine.Group("/api/v1")
	{
		auth := api.Group("/auth")
		r.SetupAuthRoutes(auth)

		user := api.Group("/users")
		user.Use(middleware.AuthMiddleware())
		{
			r.SetupUserRoutes(user)

			admin := user.Group("")
			admin.Use(middleware.AdminMiddleware())
			r.SetupAdminRoutes(admin)
		}
	}

	return engine
}
