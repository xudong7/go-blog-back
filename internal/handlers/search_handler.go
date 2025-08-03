package handlers

import (
	"go-blog-back/internal/services/search"
	"go-blog-back/pkg/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

/*
博客搜索
api文档：https://example.com/api/docs
GET /api/v1/search/blogs

	{
	    "q": "搜索关键词",
	    "page": 1,
	    "limit": 10
	}
*/
func SearchBlogs(ctx *gin.Context) {
	// 解析查询参数
	query := ctx.Query("q")
	if query == "" {
		response.BadRequest(ctx, "Search query is required")
		return
	}

	// 解析分页参数
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))

	// 验证分页参数
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	// 执行搜索
	searchService := search.GetSearchService()
	
	// 检查是否需要同步数据
	if err := searchService.EnsureIndexIsFresh(); err != nil {
		// 如果同步失败，继续搜索但记录警告
		searchService.LogWarning("Failed to sync index, searching with existing data", err)
	}
	
	result, err := searchService.SearchBlogs(query, page, limit)
	if err != nil {
		response.InternalServerError(ctx)
		return
	}

	// 格式化搜索结果
	searchResponse := searchService.FormatSearchResult(result, page, limit)

	response.Success(ctx, searchResponse)
}

/*
同步所有博客到Elasticsearch
api文档：https://example.com/api/docs
POST /api/v1/search/sync-all

	{}
*/
func SyncAllBlogs(ctx *gin.Context) {
	searchService := search.GetSearchService()
	if err := searchService.SyncAllBlogs(); err != nil {
		response.InternalServerError(ctx)
		return
	}

	response.Success(ctx, gin.H{
		"message": "All blogs synced to Elasticsearch successfully",
	})
}

/*
同步最近博客到Elasticsearch
api文档：https://example.com/api/docs
POST /api/v1/search/sync-recent

	{
	    "hours": 24
	}
*/
func SyncRecentBlogs(ctx *gin.Context) {
	var req struct {
		Hours int `json:"hours" binding:"required,min=1,max=168"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.BadRequest(ctx, "Invalid request data")
		return
	}

	searchService := search.GetSearchService()
	if err := searchService.SyncRecentBlogs(req.Hours); err != nil {
		response.InternalServerError(ctx)
		return
	}

	response.Success(ctx, gin.H{
		"message": "Recent blogs synced to Elasticsearch successfully",
		"hours":   req.Hours,
	})
}
