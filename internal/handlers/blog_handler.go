package handlers

import (
	"go-blog-back/internal/services"
	"go-blog-back/pkg/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

/*
创建博客
POST /api/v1/blogs

	{
		"title": "My First Blog",
		"content": "This is the content of my first blog.",
		"status": 1,
		"summary": "A brief summary of my first blog." // 可选
	}
*/
func CreateBlog(ctx *gin.Context) {
	// 从JWT上下文中获取用户ID
	userID, exists := ctx.Get("user_id")
	if !exists {
		response.Unauthorized(ctx)
		return
	}

	// 转换用户ID为int类型
	authorID, ok := userID.(float64)
	if !ok {
		response.InternalServerError(ctx)
		return
	}

	var req services.BlogCreateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.BadRequest(ctx, "Invalid request data")
		return
	}

	blogService := services.GetBlogService()
	blog, err := blogService.CreateBlog(ctx, &req, int(authorID))
	if err != nil {
		response.InternalServerError(ctx)
		return
	}

	response.Success(ctx, blog)
}

/*
根据博客ID获取博客
GET /api/v1/blogs/:id
*/
func GetBlogByID(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "Invalid blog ID")
		return
	}

	blogService := services.GetBlogService()
	blog, err := blogService.GetBlogByID(ctx, id)
	if err != nil {
		response.NotFound(ctx)
		return
	}

	response.Success(ctx, blog)
}

/*
获取博客列表
GET /api/v1/blogs
*/
func GetBlogs(ctx *gin.Context) {
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))

	// 解析状态过滤器
	var status *int
	if statusStr := ctx.Query("status"); statusStr != "" {
		if statusInt, err := strconv.Atoi(statusStr); err == nil {
			status = &statusInt
		}
	}

	blogService := services.GetBlogService()
	result, err := blogService.GetBlogs(ctx, page, limit, status)
	if err != nil {
		response.InternalServerError(ctx)
		return
	}

	response.Success(ctx, result)
}

/*
根据作者ID获取博客列表
GET /api/v1/authors/:author_id/blogs
*/
func GetBlogsByAuthor(ctx *gin.Context) {
	authorID, err := strconv.Atoi(ctx.Param("author_id"))
	if err != nil {
		response.BadRequest(ctx, "Invalid author ID")
		return
	}

	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))

	blogService := services.GetBlogService()
	result, err := blogService.GetBlogsByAuthor(ctx, authorID, page, limit)
	if err != nil {
		response.InternalServerError(ctx)
		return
	}

	response.Success(ctx, result)
}

/*
更新博客
PUT /api/v1/blogs/:id

	{
		"title": "Updated Blog Title",
		"content": "Updated content for the blog.",
		"summary": "Updated summary for the blog.",
		"status": 1
	}
*/
func UpdateBlog(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "Invalid blog ID")
		return
	}

	var req services.BlogUpdateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.BadRequest(ctx, "Invalid request data")
		return
	}

	blogService := services.GetBlogService()
	blog, err := blogService.UpdateBlog(ctx, id, &req)
	if err != nil {
		response.InternalServerError(ctx)
		return
	}

	response.Success(ctx, blog)
}

/*
删除指定id的博客
DELETE /api/v1/blogs/:id
*/
func DeleteBlog(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "Invalid blog ID")
		return
	}

	blogService := services.GetBlogService()
	if err := blogService.DeleteBlog(ctx, id); err != nil {
		response.InternalServerError(ctx)
		return
	}

	response.Success(ctx, gin.H{"message": "Blog deleted successfully"})
}

/*
手动同步博客浏览量到MySQL
POST /api/v1/blogs/sync-view-counts
*/
func SyncBlogViewCounts(ctx *gin.Context) {
	counterService := services.GetCounterService()
	if err := counterService.SyncBlogViewCountsToMySQL(ctx); err != nil {
		response.InternalServerError(ctx)
		return
	}

	response.Success(ctx, gin.H{"message": "Blog view counts synced successfully"})
}
