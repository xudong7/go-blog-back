package routes

import (
	"go-blog-back/internal/handlers"

	"github.com/gin-gonic/gin"
)

func BlogRoute(r *gin.Engine) {
	v1Group := r.Group("/api/v1")
	{
		blogGroup := v1Group.Group("/blogs")
		{
			blogGroup.POST("", handlers.CreateBlog)                          // 创建博客
			blogGroup.GET("", handlers.GetBlogs)                             // 获取博客列表
			blogGroup.GET("/:id", handlers.GetBlogByID)                      // 获取单个博客
			blogGroup.PUT("/:id", handlers.UpdateBlog)                       // 更新博客
			blogGroup.DELETE("/:id", handlers.DeleteBlog)                    // 删除博客
			blogGroup.POST("/sync-view-counts", handlers.SyncBlogViewCounts) // 同步浏览计数
		}

		authorGroup := v1Group.Group("/authors")
		{
			authorGroup.GET("/:author_id/blogs", handlers.GetBlogsByAuthor) // 获取作者的博客列表
		}
	}
}
