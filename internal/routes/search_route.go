package routes

import (
	"go-blog-back/internal/handlers"
	"go-blog-back/internal/middlewares"

	"github.com/gin-gonic/gin"
)

// RegisterSearchRoutes 注册搜索相关路由
func RegisterSearchRoutes(router *gin.Engine) {
	// 搜索路由组
	searchGroup := router.Group("/api/v1/search")
	{
		// 博客搜索（可选认证）
		searchGroup.GET("/blogs", 
			middlewares.OptionalAuthMiddleware(), 
			handlers.SearchBlogs,
		)

		// 同步路由（需要认证）
		syncGroup := searchGroup.Group("/")
		syncGroup.Use(middlewares.AuthMiddleware())
		{
			syncGroup.POST("/sync-all", handlers.SyncAllBlogs)
			syncGroup.POST("/sync-recent", handlers.SyncRecentBlogs)
		}
	}
}