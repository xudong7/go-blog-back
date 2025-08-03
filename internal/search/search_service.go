package search

import (
	"fmt"
	"go-blog-back/internal/models"
	"go-blog-back/internal/repositories"
	"go-blog-back/pkg/logger"
	"sync"
	"time"

	"go.uber.org/zap"
)

var (
	searchService     *SearchService
	searchServiceOnce sync.Once
	lastSyncCheck     time.Time
	syncCheckMutex    sync.RWMutex
)

// SearchService 搜索服务
type SearchService struct {
	indexManager *BlogIndexManager
}

// GetSearchService 获取搜索服务实例
func GetSearchService() *SearchService {
	searchServiceOnce.Do(func() {
		searchService = &SearchService{
			indexManager: NewBlogIndexManager(),
		}
	})
	return searchService
}

// SearchBlogs 搜索博客
func (s *SearchService) SearchBlogs(query string, page, limit int) (*SearchResult, error) {
	// 首先检查索引是否存在
	exists, err := s.indexManager.IndexExists()
	if err != nil {
		logger.Logger.Error("Failed to check index existence", zap.Error(err))
		// 如果Elasticsearch不可用，返回空结果
		return &SearchResult{
			TotalHits: 0,
			Hits:      []BlogDocument{},
			Took:      0,
		}, nil
	}

	if !exists {
		logger.Logger.Warn("Blog index does not exist, creating...")
		if err := s.indexManager.CreateIndex(); err != nil {
			logger.Logger.Error("Failed to create index", zap.Error(err))
			return &SearchResult{
				TotalHits: 0,
				Hits:      []BlogDocument{},
				Took:      0,
			}, nil
		}
		// 创建索引后同步数据
		go s.SyncAllBlogs()
	}

	result, err := s.indexManager.SearchBlogs(query, page, limit)
	if err != nil {
		logger.Logger.Error("Failed to search blogs", zap.Error(err), zap.String("query", query))
		return nil, err
	}

	return result, nil
}

// IndexBlog 索引单个博客
func (s *SearchService) IndexBlog(blog *models.Blog) error {
	// 检查索引是否存在
	exists, err := s.indexManager.IndexExists()
	if err != nil {
		logger.Logger.Error("Failed to check index existence", zap.Error(err))
		return err
	}

	if !exists {
		if err := s.indexManager.CreateIndex(); err != nil {
			logger.Logger.Error("Failed to create index", zap.Error(err))
			return err
		}
	}

	// 获取作者信息
	author, err := repositories.GetUserByID(blog.AuthorID)
	if err != nil {
		logger.Logger.Error("Failed to get author info", zap.Error(err), zap.Int("blog_id", blog.ID))
		return err
	}

	doc := &BlogDocument{
		ID:        blog.ID,
		Title:     blog.Title,
		Content:   blog.Content,
		Summary:   blog.Summary,
		AuthorID:  blog.AuthorID,
		Author:    author.Username,
		Status:    blog.Status,
		ViewCount: blog.ViewCount,
		CreatedAt: blog.CreatedAt.Format(time.RFC3339),
		UpdatedAt: blog.UpdatedAt.Format(time.RFC3339),
	}

	return s.indexManager.IndexBlog(doc)
}

// UpdateBlog 更新博客索引
func (s *SearchService) UpdateBlog(blog *models.Blog) error {
	return s.IndexBlog(blog)
}

// DeleteBlog 删除博客索引
func (s *SearchService) DeleteBlog(blogID int) error {
	exists, err := s.indexManager.IndexExists()
	if err != nil {
		logger.Logger.Error("Failed to check index existence", zap.Error(err))
		return err
	}

	if !exists {
		return nil // 索引不存在，无需删除
	}

	return s.indexManager.DeleteBlog(blogID)
}

// SyncAllBlogs 同步所有博客到Elasticsearch
func (s *SearchService) SyncAllBlogs() error {
	logger.Logger.Info("Starting to sync all blogs to Elasticsearch")

	// 检查索引是否存在，不存在则创建
	exists, err := s.indexManager.IndexExists()
	if err != nil {
		logger.Logger.Error("Failed to check index existence", zap.Error(err))
		return err
	}

	if !exists {
		if err := s.indexManager.CreateIndex(); err != nil {
			logger.Logger.Error("Failed to create index", zap.Error(err))
			return err
		}
	}

	// 获取所有已发布的博客
	blogs, err := repositories.GetAllBlogs()
	if err != nil {
		logger.Logger.Error("Failed to get all blogs", zap.Error(err))
		return err
	}

	logger.Logger.Info("Found blogs to sync", zap.Int("count", len(blogs)))

	// 批量索引博客
	for i, blog := range blogs {
		if err := s.IndexBlog(&blog); err != nil {
			logger.Logger.Error("Failed to index blog", 
				zap.Error(err), 
				zap.Int("blog_id", blog.ID),
				zap.Int("progress", i+1),
				zap.Int("total", len(blogs)))
			continue
		}

		if (i+1)%10 == 0 {
			logger.Logger.Info("Sync progress", 
				zap.Int("progress", i+1), 
				zap.Int("total", len(blogs)))
		}
	}

	logger.Logger.Info("All blogs synced to Elasticsearch successfully")
	return nil
}

// SyncRecentBlogs 同步最近的博客（用于增量同步）
func (s *SearchService) SyncRecentBlogs(hours int) error {
	logger.Logger.Info("Starting to sync recent blogs", zap.Int("hours", hours))

	// 获取最近N小时的博客
	blogs, err := repositories.GetRecentBlogs(hours)
	if err != nil {
		logger.Logger.Error("Failed to get recent blogs", zap.Error(err))
		return err
	}

	logger.Logger.Info("Found recent blogs to sync", zap.Int("count", len(blogs)))

	for _, blog := range blogs {
		if err := s.IndexBlog(&blog); err != nil {
			logger.Logger.Error("Failed to index recent blog", 
				zap.Error(err), 
				zap.Int("blog_id", blog.ID))
			continue
		}
	}

	logger.Logger.Info("Recent blogs synced successfully")
	return nil
}

// SearchRequest 搜索请求
type SearchRequest struct {
	Query string `json:"query" binding:"required,min=1,max=100"`
	Page  int    `json:"page" binding:"omitempty,min=1"`
	Limit int    `json:"limit" binding:"omitempty,min=1,max=100"`
}

// SearchResponse 搜索响应
type SearchResponse struct {
	TotalHits int64           `json:"total_hits"`
	Hits      []BlogDocument `json:"hits"`
	Took      int             `json:"took"`
	Page      int             `json:"page"`
	Limit     int             `json:"limit"`
}

// FormatSearchResult 格式化搜索结果
func (s *SearchService) FormatSearchResult(result *SearchResult, page, limit int) *SearchResponse {
	return &SearchResponse{
		TotalHits: result.TotalHits,
		Hits:      result.Hits,
		Took:      result.Took,
		Page:      page,
		Limit:     limit,
	}
}

// GetBlogDocumentFromModel 从Blog模型创建BlogDocument
func (s *SearchService) GetBlogDocumentFromModel(blog *models.Blog) (*BlogDocument, error) {
	author, err := repositories.GetUserByID(blog.AuthorID)
	if err != nil {
		return nil, fmt.Errorf("failed to get author info: %w", err)
	}

	return &BlogDocument{
		ID:        blog.ID,
		Title:     blog.Title,
		Content:   blog.Content,
		Summary:   blog.Summary,
		AuthorID:  blog.AuthorID,
		Author:    author.Username,
		Status:    blog.Status,
		ViewCount: blog.ViewCount,
		CreatedAt: blog.CreatedAt.Format(time.RFC3339),
		UpdatedAt: blog.UpdatedAt.Format(time.RFC3339),
	}, nil
}

// EnsureIndexIsFresh 确保索引是最新的，必要时进行同步
func (s *SearchService) EnsureIndexIsFresh() error {
	// 检查索引是否存在
	exists, err := s.indexManager.IndexExists()
	if err != nil {
		return fmt.Errorf("failed to check index existence: %w", err)
	}

	if !exists {
		// 索引不存在，创建并同步所有数据
		logger.Logger.Info("Search index does not exist, creating and syncing all data")
		if err := s.indexManager.CreateIndex(); err != nil {
			return fmt.Errorf("failed to create index: %w", err)
		}
		return s.SyncRecentBlogs(168) // 同步最近7天的数据
	}

	// 检查索引是否为空
	isEmpty, err := s.indexManager.IsIndexEmpty()
	if err != nil {
		return fmt.Errorf("failed to check if index is empty: %w", err)
	}

	if isEmpty {
		// 索引为空，同步最近的数据
		logger.Logger.Info("Search index is empty, syncing recent data")
		return s.SyncRecentBlogs(168) // 同步最近7天的数据
	}

	// 检查是否需要增量同步（例如，每小时最多同步一次）
	return s.syncIfNeeded()
}

// LogWarning 记录警告日志
func (s *SearchService) LogWarning(message string, err error) {
	logger.Logger.Warn(message, zap.Error(err))
}

// syncIfNeeded 根据时间策略决定是否需要同步
func (s *SearchService) syncIfNeeded() error {
	// 使用读写锁保护同步检查时间
	syncCheckMutex.RLock()
	timeSinceLastCheck := time.Since(lastSyncCheck)
	syncCheckMutex.RUnlock()

	// 如果距离上次检查不到5分钟，跳过同步检查
	if timeSinceLastCheck < 5*time.Minute {
		return nil
	}

	// 获取最后一次同步时间
	lastSyncTime, err := s.indexManager.GetLastSyncTime()
	if err != nil {
		// 如果获取不到最后同步时间，假设需要同步
		logger.Logger.Info("Cannot get last sync time, performing sync")
		syncErr := s.SyncRecentBlogs(24) // 同步最近24小时的数据
		if syncErr == nil {
			s.updateLastSyncCheck()
		}
		return syncErr
	}

	// 如果距离上次同步超过1小时，则进行同步
	if time.Since(lastSyncTime) > time.Hour {
		logger.Logger.Info("Last sync was more than 1 hour ago, performing incremental sync")
		syncErr := s.SyncRecentBlogs(24) // 同步最近24小时的数据
		if syncErr == nil {
			s.updateLastSyncCheck()
		}
		return syncErr
	}

	// 更新最后检查时间
	s.updateLastSyncCheck()
	return nil
}

// updateLastSyncCheck 更新最后同步检查时间
func (s *SearchService) updateLastSyncCheck() {
	syncCheckMutex.Lock()
	defer syncCheckMutex.Unlock()
	lastSyncCheck = time.Now()
}