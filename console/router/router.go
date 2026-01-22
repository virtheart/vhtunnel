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

	// 注册全局 CORS 中间件
	engine.Use(middleware.CORS())

	swagger := engine.Group("/swagger")
	swagger.Use(middleware.JWTAuth(), middleware.RequireAdmin())
	swagger.GET("/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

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
			// 新增：验证用户接口
			auth.POST("/verify", authHandler.VerifyUser)
		}

		membershipHandler := handlers.NewMembershipHandler()
		api.GET("/membership/plans", membershipHandler.ListPlans)

		paymentHandler := handlers.NewPaymentHandler()
		api.POST("/payments/alipay/notify", paymentHandler.AlipayNotify)

		// 受保护路由
		protected := api.Group("")
		protected.Use(middleware.JWTAuth(), middleware.OperationLogger())
		{
			userHandler := handlers.NewUserHandler()
			protected.GET("/user/info", userHandler.GetInfo)
			protected.PUT("/user/info", userHandler.UpdateInfo)
			protected.PUT("/user/password", userHandler.UpdatePassword)

			accountDeletionHandler := handlers.NewAccountDeletionHandler()
			protected.GET("/user/account-deletion", accountDeletionHandler.GetMy)
			protected.POST("/user/account-deletion", accountDeletionHandler.Submit)
			protected.POST("/user/account-deletion/revoke", accountDeletionHandler.Revoke)

			realnameHandler := handlers.NewRealnameHandler()
			protected.GET("/realname", realnameHandler.GetMe)
			protected.POST("/realname/personal", realnameHandler.SubmitPersonal)
			protected.POST("/realname/company", realnameHandler.SubmitCompany)

			users := protected.Group("/users")
			users.Use(middleware.RequireAdmin())
			{
				users.GET("", userHandler.List)
				users.GET("/:id", userHandler.Get)
				users.PUT("/:id", userHandler.Update)
				users.DELETE("/:id", userHandler.Delete)
			}

			// 节点管理
			nodeHandler := handlers.NewNodeHandler()
			// 心跳和连接接口不需要认证
			api.POST("/nodes/heartbeat", nodeHandler.Heartbeat)
			api.POST("/nodes/connect", nodeHandler.Connect)

			protected.GET("/nodes/available", nodeHandler.GetAvailable)

			nodes := protected.Group("/nodes")
			nodes.Use(middleware.RequireAdmin())
			{
				nodes.GET("", nodeHandler.List)
				nodes.POST("/add", nodeHandler.AddNode)
				nodes.GET("/:id/secret", nodeHandler.GetSecret)
				nodes.PUT("/:id", nodeHandler.Update)
				nodes.DELETE("/:id", nodeHandler.Delete)
			}

			// 隧道管理
			tunnelHandler := handlers.NewTunnelHandler()
			// 隧道状态更新接口 (不需要用户Token，但需要验证节点Token)
			api.POST("/tunnels/:id/status", tunnelHandler.UpdateStatus)
			api.POST("/tunnels/check_permission", tunnelHandler.CheckPermission)

			// 流量管理
			trafficHandler := handlers.NewTrafficHandler()
			api.POST("/server/traffic", trafficHandler.ReportTraffic)

			// 服务端上报管理 (并发等)
			serverHandler := handlers.NewServerHandler()
			api.POST("/server/concurrency", serverHandler.ReportConcurrency)

			// 新增：获取节点流量历史
			protected.GET("/nodes/:id/traffic/history", trafficHandler.GetNodeHistory)
			// 新增：获取节点指标历史 (并发等)
			protected.GET("/nodes/:id/metrics/history", nodeHandler.GetMetricsHistory)

			// 仪表盘
			dashboardHandler := handlers.NewDashboardHandler()
			protected.GET("/dashboard/stats", dashboardHandler.GetAdminStats)

			tunnels := protected.Group("/tunnels")
			{
				tunnels.GET("", tunnelHandler.List)
				tunnels.POST("", tunnelHandler.Create)
				tunnels.PUT("/:id", tunnelHandler.Update)
				tunnels.DELETE("/:id", tunnelHandler.Delete)
				tunnels.GET("/my", tunnelHandler.GetMyTunnels)

				// 流量接口
				tunnels.GET("/:id/traffic/history", trafficHandler.GetTunnelHistory)
				tunnels.GET("/:id/traffic/live", trafficHandler.GetTunnelLive)
			}

			protected.GET("/dashboard/traffic", trafficHandler.GetDashboardStats)

			protected.GET("/membership/me", membershipHandler.Me)

			orderHandler := handlers.NewOrderHandler()
			protected.POST("/orders", orderHandler.Create)
			protected.GET("/orders/active", orderHandler.Active)
			protected.GET("/orders/my", orderHandler.MyOrders)
			protected.GET("/orders/:orderNo", orderHandler.Status)

			refundHandler := handlers.NewRefundHandler()
			protected.GET("/refunds/quote", refundHandler.Quote)
			protected.POST("/refunds/apply", refundHandler.Apply)
			protected.GET("/refunds/my", refundHandler.MyRefunds)

			admin := protected.Group("/admin")
			admin.Use(middleware.RequireAdmin())
			{
				planAdmin := admin.Group("/membership/plans")
				{
					planService := handlers.NewMembershipPlanAdminHandler()
					planAdmin.POST("", planService.Create)
					planAdmin.PUT("/:id", planService.Update)
					planAdmin.DELETE("/:id", planService.Delete)
				}

				paymentConfigHandler := handlers.NewPaymentConfigHandler()
				admin.GET("/payment/configs", paymentConfigHandler.List)
				admin.POST("/payment/configs", paymentConfigHandler.Upsert)

				admin.GET("/orders", orderHandler.AdminList)

				adminRefundHandler := handlers.NewAdminRefundHandler()
				admin.GET("/refunds", adminRefundHandler.List)
				admin.POST("/refunds/:id/approve", adminRefundHandler.Approve)
				admin.POST("/refunds/:id/reject", adminRefundHandler.Reject)

				operationLogHandler := handlers.NewOperationLogHandler()
				admin.GET("/logs/admin", operationLogHandler.AdminLogs)
				admin.GET("/logs/user", operationLogHandler.UserLogs)
				admin.GET("/logs/all", operationLogHandler.AllLogs)

				admin.GET("/realnames", realnameHandler.AdminList)
				admin.POST("/realnames/:id/approve", realnameHandler.AdminApprove)
				admin.POST("/realnames/:id/reject", realnameHandler.AdminReject)
				admin.GET("/realnames/:id/ops", realnameHandler.AdminOps)

				admin.GET("/account-deletions", accountDeletionHandler.AdminList)
				admin.POST("/account-deletions/:id/approve", accountDeletionHandler.AdminApprove)
				admin.POST("/account-deletions/:id/reject", accountDeletionHandler.AdminReject)
			}
		}
	}

	return engine
}
