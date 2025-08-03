package services

import (
	"go-blog-back/internal/models"
	"go-blog-back/internal/repositories"
	"go-blog-back/internal/search"
	"go-blog-back/pkg/logger"
	"go.uber.org/zap"
)

type BlogCreateRequest struct {
	Title   string `json:"title" binding:"required,min=1,max=255"`
	Content string `json:"content" binding:"required,min=1"`
	Summary string `json:"summary"`
	Status  int    `json:"status" binding:"omitempty,oneof=0 1 2"`
}

type BlogUpdateRequest struct {
	Title   string `json:"title" binding:"omitempty,min=1,max=255"`
	Content string `json:"content" binding:"omitempty,min=1"`
	Summary string `json:"summary"`
	Status  int    `json:"status" binding:"omitempty,oneof=0 1 2"`
}

type BlogListResponse struct {
	Blogs []models.SafeBlog `json:"blogs"`
	Total int64             `json:"total"`
	Page  int               `json:"page"`
	Limit int               `json:"limit"`
}

// 创建博客
func CreateBlog(req *BlogCreateRequest, authorID int) (*models.SafeBlog, error) {
	blog := &models.Blog{
		Title:    req.Title,
		Content:  req.Content,
		Summary:  req.Summary,
		AuthorID: authorID,
		Status:   req.Status,
	}

	if err := repositories.CreateBlog(blog); err != nil {
		return nil, err
	}

	// 重新加载博客数据
	blog, err := repositories.GetBlogByID(blog.ID)
	if err != nil {
		return nil, err
	}
	
	// 异步索引到Elasticsearch
	go func() {
		searchService := search.GetSearchService()
		if err := searchService.IndexBlog(blog); err != nil {
			logger.Logger.Error("Failed to index blog to Elasticsearch", 
				zap.Error(err), 
				zap.Int("blog_id", blog.ID))
		}
	}()
	
	// 返回安全的博客响应
	safeBlog := blog.ToSafeBlog()
	return &safeBlog, nil
}

// 根据ID获取博客并增加浏览量
func GetBlogByID(id int) (*models.SafeBlog, error) {
	blog, err := repositories.GetBlogByID(id)
	if err != nil {
		return nil, err
	}

	// 从 Redis 获取浏览量，如果没有则使用数据库
	viewCount, err := GetBlogViewCount(id)
	if err == nil {
		blog.ViewCount = int(viewCount)
	}

	// 增加浏览量
	go IncrementBlogViewCount(id)

	// 返回安全的博客响应
	safeBlog := blog.ToSafeBlog()
	return &safeBlog, nil
}

// 获取博客列表（分页）
func GetBlogs(page, limit int, status *int) (*BlogListResponse, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	blogs, total, err := repositories.GetBlogs(page, limit, status)
	if err != nil {
		return nil, err
	}

	// 从 Redis 获取浏览量，以提高性能
	if len(blogs) > 0 {
		blogIDs := make([]int, len(blogs))
		for i, blog := range blogs {
			blogIDs[i] = blog.ID
		}

		viewCounts, err := GetBlogViewCountsBatch(blogIDs)
		if err == nil {
			// 更新博客的浏览量（从 Redis 获取）
			for i := range blogs {
				if viewCount, exists := viewCounts[blogs[i].ID]; exists {
					blogs[i].ViewCount = int(viewCount)
				}
			}
		}
	}

	// 转换为安全的博客响应
	safeBlogs := models.ToSafeBlogSlice(blogs)

	return &BlogListResponse{
		Blogs: safeBlogs,
		Total: total,
		Page:  page,
		Limit: limit,
	}, nil
}

// 根据作者ID获取博客列表（分页）
func GetBlogsByAuthor(authorID, page, limit int) (*BlogListResponse, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	blogs, total, err := repositories.GetBlogsByAuthorID(authorID, page, limit)
	if err != nil {
		return nil, err
	}

	// 从 Redis 获取浏览量，以提高性能
	if len(blogs) > 0 {
		blogIDs := make([]int, len(blogs))
		for i, blog := range blogs {
			blogIDs[i] = blog.ID
		}

		viewCounts, err := GetBlogViewCountsBatch(blogIDs)
		if err == nil {
			// 更新博客的浏览量（从 Redis 获取）
			for i := range blogs {
				if viewCount, exists := viewCounts[blogs[i].ID]; exists {
					blogs[i].ViewCount = int(viewCount)
				}
			}
		}
	}

	// 转换为安全的博客响应
	safeBlogs := models.ToSafeBlogSlice(blogs)

	return &BlogListResponse{
		Blogs: safeBlogs,
		Total: total,
		Page:  page,
		Limit: limit,
	}, nil
}

// 更新博客
func UpdateBlog(id int, req *BlogUpdateRequest) (*models.SafeBlog, error) {
	blog, err := repositories.GetBlogByID(id)
	if err != nil {
		return nil, err
	}

	if req.Title != "" {
		blog.Title = req.Title
	}
	if req.Content != "" {
		blog.Content = req.Content
	}
	if req.Summary != "" {
		blog.Summary = req.Summary
	}
	if req.Status != 0 {
		blog.Status = req.Status
	}

	if err := repositories.UpdateBlog(blog); err != nil {
		return nil, err
	}

	// 重新加载博客数据
	blog, err = repositories.GetBlogByID(blog.ID)
	if err != nil {
		return nil, err
	}
	
	// 异步更新Elasticsearch索引
	go func() {
		searchService := search.GetSearchService()
		if err := searchService.UpdateBlog(blog); err != nil {
			logger.Logger.Error("Failed to update blog in Elasticsearch", 
				zap.Error(err), 
				zap.Int("blog_id", blog.ID))
		}
	}()
	
	// 返回安全的博客响应
	safeBlog := blog.ToSafeBlog()
	return &safeBlog, nil
}

// 删除博客
func DeleteBlog(id int) error {
	// 先从数据库删除
	if err := repositories.DeleteBlog(id); err != nil {
		return err
	}
	
	// 异步从Elasticsearch删除索引
	go func() {
		searchService := search.GetSearchService()
		if err := searchService.DeleteBlog(id); err != nil {
			logger.Logger.Error("Failed to delete blog from Elasticsearch", 
				zap.Error(err), 
				zap.Int("blog_id", id))
		}
	}()
	
	return nil
}
