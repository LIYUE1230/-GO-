package router

import (
	"cloud-monitor/api/handler"
	"cloud-monitor/internal/alert"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
)

func Setup(r *gin.Engine) {
	r.Use(corsMiddleware())

	api := r.Group("/api")
	{
		api.POST("/auth/login", handler.AuthLogin)

		api.Use(authMiddleware())
		api.POST("/node/add", handler.NodeAdd)
		api.GET("/node/list", handler.NodeList)
		api.GET("/node/:id/probe", handler.NodeProbe)
		api.POST("/node/:id/exec", handler.NodeExec)
		api.GET("/node/:id", handler.NodeGet)
		api.DELETE("/node/:id", handler.NodeDelete)

		api.GET("/metric/latest", handler.MetricLatest)
		api.GET("/metric/dashboard", handler.MetricDashboard)
		api.GET("/metric/history/:id", handler.MetricHistory)

		api.GET("/alert/list", handler.AlertList)
		api.GET("/alert/stats", handler.AlertStats)
		api.GET("/alert/rule/list", handler.AlertRuleList)
		api.POST("/alert/rule/add", handler.AlertRuleAdd)
		api.PUT("/alert/rule/:id", handler.AlertRuleUpdate)
		api.DELETE("/alert/rule/:id", handler.AlertRuleDelete)
		api.GET("/webhook/list", handler.WebhookList)
		api.POST("/webhook/add", handler.WebhookAdd)
		api.PUT("/webhook/:id", handler.WebhookUpdate)
		api.DELETE("/webhook/:id", handler.WebhookDelete)
	}

	r.GET("/ws/alert", func(c *gin.Context) {
		alert.ServeWS(c.Writer, c.Request)
	})

}

func RegisterStatic(r *gin.Engine, baseDir string) {
	r.NoRoute(func(c *gin.Context) {
		c.File(filepath.Join(baseDir, "web", "frontend", "dist", "index.html"))
	})
	r.Static("/assets", filepath.Join(baseDir, "web", "frontend", "dist", "assets"))
}

func authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if strings.HasSuffix(c.Request.URL.Path, "/auth/login") {
			c.Next()
			return
		}
		token := c.GetHeader("Authorization")
		if token == "Bearer "+handler.AuthToken() {
			c.Next()
			return
		}
		c.JSON(401, gin.H{"code": 401, "msg": "未登录或已过期"})
		c.Abort()
	}
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
