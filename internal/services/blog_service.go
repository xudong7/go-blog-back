package services

import (
	"go-blog-back/internal/models"
	"go-blog-back/internal/repositories"
)

type BlogCreateRequest struct {
	Title    string `json:"title" binding:"required,min=1,max=255"`
	Content  string `json:"content" binding:"required,min=1"`
	Summary  string `json:"summary"`
	AuthorID int    `json:"author_id" binding:"required"`
	Status   int    `json:"status" binding:"omitempty,oneof=0 1 2"`
}

type BlogUpdateRequest struct {
	Title   string `json:"title" binding:"omitempty,min=1,max=255"`
	Content string `json:"content" binding:"omitempty,min=1"`
	Summary string `json:"summary"`
	Status  int    `json:"status" binding:"omitempty,oneof=0 1 2"`
}

type BlogListResponse struct {
	Blogs []models.Blog `json:"blogs"`
	Total int64         `json:"total"`
	Page  int           `json:"page"`
	Limit int           `json:"limit"`
}

// 创建博客
func CreateBlog(req *BlogCreateRequest) (*models.Blog, error) {
	blog := &models.Blog{
		Title:    req.Title,
		Content:  req.Content,
		Summary:  req.Summary,
		AuthorID: req.AuthorID,
		Status:   req.Status,
	}

	if err := repositories.CreateBlog(blog); err != nil {
		return nil, err
	}

	// 重新加载博客数据
	return repositories.GetBlogByID(blog.ID)
}

// 根据ID获取博客并增加浏览量
func GetBlogByID(id int) (*models.Blog, error) {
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

	return blog, nil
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

	return &BlogListResponse{
		Blogs: blogs,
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

	return &BlogListResponse{
		Blogs: blogs,
		Total: total,
		Page:  page,
		Limit: limit,
	}, nil
}

// 更新博客
func UpdateBlog(id int, req *BlogUpdateRequest) (*models.Blog, error) {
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

	return repositories.GetBlogByID(blog.ID)
}

// 删除博客
func DeleteBlog(id int) error {
	return repositories.DeleteBlog(id)
}
