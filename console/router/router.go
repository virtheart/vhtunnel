package router

import (
	"vhtunnel/console/handlers"
	"vhtunnel/console/middleware"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// Router 路由管理器
type Router struct{}

// NewRouter 创建路由管理器
func NewRouter() *Router {
	return &Router{}
}

// Setup 初始化路由
func (r *Router) Setup() *gin.Engine {
	engine := gin.Default()

	// Swagger 文档
	engine.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// API 路由组
	api := engine.Group("/api/v1")
	{
		// 公开路由
		auth := api.Group("/auth")
		{
			authHandler := handlers.NewAuthHandler()
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST("/refresh-token", authHandler.RefreshToken)
		}

		// 节点管理 (Server -> Console)
		// 注意：实际生产应添加服务端专用认证
		nodes := api.Group("/nodes")
		{
			nodeHandler := handlers.NewNodeHandler()
			nodes.POST("/register", nodeHandler.Register)
		}

		// 受保护路由
		protected := api.Group("/")
		protected.Use(middleware.JWTAuth())
		{
			userHandler := handlers.NewUserHandler()
			protected.GET("/user/info", userHandler.GetInfo)
			users := protected.Group("/users")
			{
				users.GET("", userHandler.List)
				users.GET("/:id", userHandler.Get)
				users.PUT("/:id", userHandler.Update)
				users.DELETE("/:id", userHandler.Delete)
			}
		}
	}

	return engine
}
