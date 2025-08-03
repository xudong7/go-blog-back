package services

import (
	"context"
	"go-blog-back/internal/models"
	"go-blog-back/internal/repositories"
	"go-blog-back/internal/services/search"
	"go-blog-back/pkg/logger"

	"go.uber.org/zap"
)

// BlogService 博客服务实现
type BlogService struct {
	searchService *search.SearchService
}

// NewBlogService 创建博客服务实例
func NewBlogService() *BlogService {
	return &BlogService{
		searchService: search.GetSearchService(),
	}
}

// CreateBlog 创建博客
func (s *BlogService) CreateBlog(ctx context.Context, req *BlogCreateRequest, authorID int) (*models.SafeBlog, error) {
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
		if err := s.searchService.IndexBlog(blog); err != nil {
			logger.Logger.Error("Failed to index blog to Elasticsearch",
				zap.Error(err),
				zap.Int("blog_id", blog.ID))
		}
	}()

	// 返回安全的博客响应
	safeBlog := blog.ToSafeBlog()
	return &safeBlog, nil
}

// GetBlogByID 根据ID获取博客并增加浏览量
func (s *BlogService) GetBlogByID(ctx context.Context, id int) (*models.SafeBlog, error) {
	blog, err := repositories.GetBlogByID(id)
	if err != nil {
		return nil, err
	}

	// 从 Redis 获取浏览量，如果没有则使用数据库
	counterService := GetCounterService()
	viewCount, err := counterService.GetBlogViewCount(ctx, id)
	if err == nil {
		blog.ViewCount = int(viewCount)
	}

	// 增加浏览量
	go counterService.IncrementBlogViewCount(ctx, id)

	// 返回安全的博客响应
	safeBlog := blog.ToSafeBlog()
	return &safeBlog, nil
}

// GetBlogs 获取博客列表（分页）
func (s *BlogService) GetBlogs(ctx context.Context, page, limit int, status *int) (*BlogListResponse, error) {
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
		counterService := GetCounterService()
		blogIDs := make([]int, len(blogs))
		for i, blog := range blogs {
			blogIDs[i] = blog.ID
		}

		viewCounts, err := counterService.GetBlogViewCountsBatch(ctx, blogIDs)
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

// GetBlogsByAuthor 根据作者ID获取博客列表（分页）
func (s *BlogService) GetBlogsByAuthor(ctx context.Context, authorID, page, limit int) (*BlogListResponse, error) {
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
		counterService := GetCounterService()
		blogIDs := make([]int, len(blogs))
		for i, blog := range blogs {
			blogIDs[i] = blog.ID
		}

		viewCounts, err := counterService.GetBlogViewCountsBatch(ctx, blogIDs)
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

// UpdateBlog 更新博客
func (s *BlogService) UpdateBlog(ctx context.Context, id int, req *BlogUpdateRequest) (*models.SafeBlog, error) {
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
		if err := s.searchService.UpdateBlog(blog); err != nil {
			logger.Logger.Error("Failed to update blog in Elasticsearch",
				zap.Error(err),
				zap.Int("blog_id", blog.ID))
		}
	}()

	// 返回安全的博客响应
	safeBlog := blog.ToSafeBlog()
	return &safeBlog, nil
}

// DeleteBlog 删除博客
func (s *BlogService) DeleteBlog(ctx context.Context, id int) error {
	// 先从数据库删除
	if err := repositories.DeleteBlog(id); err != nil {
		return err
	}

	// 异步从Elasticsearch删除索引
	go func() {
		if err := s.searchService.DeleteBlog(id); err != nil {
			logger.Logger.Error("Failed to delete blog from Elasticsearch",
				zap.Error(err),
				zap.Int("blog_id", id))
		}
	}()

	return nil
}
