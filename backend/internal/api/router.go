package api

import (
	"github.com/gin-gonic/gin"
	"github.com/yaoshi/k8s-inspection-platform/backend/internal/api/handlers"
	"github.com/yaoshi/k8s-inspection-platform/backend/internal/config"
	"github.com/yaoshi/k8s-inspection-platform/backend/internal/middleware"
	"gorm.io/gorm"
)

func NewRouter(cfg *config.Config, db *gorm.DB, sched handlers.TaskScheduler) *gin.Engine {
	if cfg.AppEnv == "prod" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.Default()
	r.Use(middleware.CORS())

	h := handlers.New(cfg, db, sched)

	r.GET("/api/v1/health", h.Health)

	v1 := r.Group("/api/v1")
	{
		v1.POST("/auth/login", h.Login)

		auth := v1.Group("")
		auth.Use(middleware.JWTAuth(cfg.JWTSecret))
		{
			auth.GET("/auth/me", h.Me)

			clusters := auth.Group("/clusters")
			{
				clusters.GET("", middleware.RequirePermission("cluster:read"), h.ListClusters)
				clusters.POST("", middleware.RequirePermission("cluster:write"), h.CreateCluster)
				clusters.GET("/:id", middleware.RequirePermission("cluster:read"), h.GetCluster)
				clusters.PUT("/:id", middleware.RequirePermission("cluster:write"), h.UpdateCluster)
				clusters.DELETE("/:id", middleware.RequirePermission("cluster:write"), h.DeleteCluster)
				clusters.GET("/:id/nodes", middleware.RequirePermission("cluster:read"), h.ClusterNodes)
				clusters.POST("/:id/refresh", middleware.RequirePermission("cluster:write"), h.RefreshCluster)
			}

			rules := auth.Group("/rules")
			{
				rules.GET("", middleware.RequirePermission("rule:read"), h.ListRules)
				rules.POST("", middleware.RequirePermission("rule:write"), h.CreateRule)
				rules.PUT("/:id", middleware.RequirePermission("rule:write"), h.UpdateRule)
				rules.PATCH("/:id/enabled", middleware.RequirePermission("rule:write"), h.PatchRuleEnabled)
				rules.DELETE("/:id", middleware.RequirePermission("rule:write"), h.DeleteRule)
			}

			tasks := auth.Group("/tasks")
			{
				tasks.GET("", middleware.RequirePermission("task:read"), h.ListTasks)
				tasks.POST("", middleware.RequirePermission("task:write"), h.CreateTask)
				tasks.POST("/:id/run", middleware.RequirePermission("task:execute"), h.RunTask)
				tasks.GET("/:id/inspections", middleware.RequirePermission("task:read"), h.TaskInspections)
				tasks.GET("/:id", middleware.RequirePermission("task:read"), h.GetTask)
				tasks.PUT("/:id", middleware.RequirePermission("task:write"), h.UpdateTask)
				tasks.DELETE("/:id", middleware.RequirePermission("task:write"), h.DeleteTask)
			}

			alerts := auth.Group("/alerts")
			{
				alerts.GET("", middleware.RequirePermission("alert:read"), h.ListAlerts)
				alerts.POST("/batch-delete", middleware.RequirePermission("alert:write"), h.BatchDeleteAlerts)
				alerts.PATCH("/:id/status", middleware.RequirePermission("alert:write"), h.PatchAlertStatus)
				alerts.DELETE("/:id", middleware.RequirePermission("alert:write"), h.DeleteAlert)
			}

			dashboard := auth.Group("/dashboard")
			{
				dashboard.GET("/summary", middleware.RequirePermission("dashboard:read"), h.DashboardSummary)
			}

			reports := auth.Group("/reports")
			{
				reports.GET("", middleware.RequirePermission("report:read"), h.ListReports)
				reports.GET("/:id", middleware.RequirePermission("report:read"), h.GetReport)
				reports.POST("/generate", middleware.RequirePermission("report:write"), h.GenerateReport)
				reports.POST("/:id/push", middleware.RequirePermission("report:write"), h.PushReport)
				reports.DELETE("/:id", middleware.RequirePermission("report:write"), h.DeleteReport)
			}
		}
	}

	return r
}
