package routes

import (
	"go-blog-back/internal/handlers"
	"go-blog-back/internal/middlewares"

	"github.com/gin-gonic/gin"
)

func BlogRoute(r *gin.Engine) {
	v1Group := r.Group("/api/v1")
	{
		blogGroup := v1Group.Group("/blogs")
		{
			blogGroup.POST("", middlewares.AuthMiddleware(), handlers.CreateBlog)                          // 创建博客 - 需要认证
			blogGroup.GET("", middlewares.OptionalAuthMiddleware(), handlers.GetBlogs)                     // 获取博客列表 - 可选认证
			blogGroup.GET("/:id", middlewares.OptionalAuthMiddleware(), handlers.GetBlogByID)              // 获取单个博客 - 可选认证
			blogGroup.PUT("/:id", middlewares.AuthMiddleware(), handlers.UpdateBlog)                       // 更新博客 - 需要认证
			blogGroup.DELETE("/:id", middlewares.AuthMiddleware(), handlers.DeleteBlog)                    // 删除博客 - 需要认证
			blogGroup.POST("/sync-view-counts", middlewares.AuthMiddleware(), handlers.SyncBlogViewCounts) // 同步浏览计数 - 需要认证
		}

		authorGroup := v1Group.Group("/authors")
		{
			authorGroup.GET("/:author_id/blogs", middlewares.OptionalAuthMiddleware(), handlers.GetBlogsByAuthor) // 获取作者的博客列表 - 可选认证
		}
	}
}
