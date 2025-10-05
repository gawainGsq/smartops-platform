package router

import (
	"smartops-platform/backend/internal/api"
	"smartops-platform/backend/internal/config"
	"smartops-platform/backend/internal/middleware"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func Setup(cfg *config.Config, db *gorm.DB) *gin.Engine {
	// 设置Gin模式
	gin.SetMode(cfg.Server.Mode)

	r := gin.New()

	// 添加中间件
	r.Use(gin.Logger())
	r.Use(gin.Recovery())
	r.Use(middleware.CORS())

	// 健康检查端点
	r.GET("/api/v1/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// API路由组
	apiGroup := r.Group("/api/v1")
	{
		// 认证路由
		authGroup := apiGroup.Group("/auth")
		{
			authHandler := api.NewAuthHandler(db, cfg.JWT)
			authGroup.POST("/login", authHandler.Login)
			authGroup.POST("/logout", authHandler.Logout)
		}

		// 需要认证的路由
		protected := apiGroup.Group("/")
		protected.Use(middleware.JWTAuth(cfg.JWT.Secret))
		{
			// 用户管理
			userHandler := api.NewUserHandler(db)
			protected.GET("/users", userHandler.GetUsers)
			protected.POST("/users", userHandler.CreateUser)
			protected.PUT("/users/:id", userHandler.UpdateUser)
			protected.DELETE("/users/:id", userHandler.DeleteUser)

			// 服务器管理
			serverHandler := api.NewServerHandler(db)
			protected.GET("/servers", serverHandler.GetServers)
			protected.POST("/servers", serverHandler.CreateServer)
			protected.PUT("/servers/:id", serverHandler.UpdateServer)
			protected.DELETE("/servers/:id", serverHandler.DeleteServer)
			protected.POST("/servers/:id/connect", serverHandler.ConnectServer)
			protected.POST("/servers/:id/execute", serverHandler.ExecuteCommand)

			// 服务器分组管理
			protected.GET("/server-groups", serverHandler.GetServerGroups)
			protected.POST("/server-groups", serverHandler.CreateServerGroup)
			protected.PUT("/server-groups/:id", serverHandler.UpdateServerGroup)
			protected.DELETE("/server-groups/:id", serverHandler.DeleteServerGroup)

			// 监控数据
			monitorHandler := api.NewMonitorHandler(db)
			protected.GET("/monitor/metrics/:server_id", monitorHandler.GetMetrics)
			protected.GET("/monitor/alerts", monitorHandler.GetAlerts)
			protected.POST("/monitor/alerts/:id/resolve", monitorHandler.ResolveAlert)

			// 告警规则
			protected.GET("/alert-rules", monitorHandler.GetAlertRules)
			protected.POST("/alert-rules", monitorHandler.CreateAlertRule)
			protected.PUT("/alert-rules/:id", monitorHandler.UpdateAlertRule)
			protected.DELETE("/alert-rules/:id", monitorHandler.DeleteAlertRule)

			// 巡检管理
			inspectionHandler := api.NewInspectionHandler(db)
			protected.GET("/inspections", inspectionHandler.GetInspections)
			protected.POST("/inspections", inspectionHandler.CreateInspection)
			protected.GET("/inspections/:id", inspectionHandler.GetInspection)
			protected.POST("/inspections/:id/run", inspectionHandler.RunInspection)

			// AI智能运维
			aiHandler := api.NewAIHandler(db, cfg.AI)
			protected.POST("/ai/chat", aiHandler.ChatWithAI)
			protected.POST("/ai/analyze", aiHandler.AnalyzeData)
			protected.GET("/ai/conversations", aiHandler.GetConversations)

			// 操作日志
			logHandler := api.NewLogHandler(db)
			protected.GET("/logs", logHandler.GetLogs)
		}
	}

	return r
}
