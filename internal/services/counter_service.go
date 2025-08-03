package services

import (
	"context"
	"fmt"
	"go-blog-back/internal/db"
	"go-blog-back/internal/models"
	"strconv"
	"time"

	"go-blog-back/pkg/logger"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// CounterService 计数服务实现
type CounterService struct {
	redisClient *redis.Client
	mysqlDB     *gorm.DB
}

// NewCounterService 创建计数服务实例
func NewCounterService() *CounterService {
	return &CounterService{
		redisClient: db.GetRedisConn(),
		mysqlDB:     db.GetMysqlConn(),
	}
}

// IncrementBlogViewCount 在Redis中增加博客文章的浏览量
// 这是增加浏览量的首选方法，因为它减少了MySQL负载
// 计数在Redis中缓存并定期同步到MySQL
func (s *CounterService) IncrementBlogViewCount(ctx context.Context, blogID int) error {
	key := fmt.Sprintf("blog:view:%d", blogID)

	// 在Redis中增加浏览量
	_, err := s.redisClient.Incr(ctx, key).Result()
	if err != nil {
		logger.Logger.Error("Failed to increment blog view count in Redis",
			zap.Int("blog_id", blogID),
			zap.Error(err))
		return err
	}

	// 设置过期时间（7天）以防止不活跃博客的内存泄漏
	s.redisClient.Expire(ctx, key, 7*24*time.Hour)

	return nil
}

// GetBlogViewCount 获取博客文章的浏览量
// 优先级顺序：Redis（最快） -> MySQL（回退）
// 返回浏览量和遇到的任何错误
func (s *CounterService) GetBlogViewCount(ctx context.Context, blogID int) (int64, error) {
	key := fmt.Sprintf("blog:view:%d", blogID)

	// 首先尝试从Redis获取
	count, err := s.redisClient.Get(ctx, key).Result()
	if err == nil {
		// 在Redis中找到
		return strconv.ParseInt(count, 10, 64)
	}

	if err != redis.Nil {
		// Redis错误
		logger.Logger.Error("Failed to get blog view count from Redis",
			zap.Int("blog_id", blogID),
			zap.Error(err))
	}

	// 回退到MySQL
	var blog struct {
		ViewCount int64 `json:"view_count"`
	}

	err = s.mysqlDB.
		Model(&models.Blog{}).
		Select("view_count").
		Where("id = ?", blogID).
		First(&blog).Error

	if err != nil {
		return 0, err
	}

	// 在Redis中缓存以供未来请求
	s.redisClient.Set(ctx, key, blog.ViewCount, 7*24*time.Hour)

	return blog.ViewCount, nil
}

// SyncBlogViewCountsToMySQL 将所有博客浏览量从Redis同步到MySQL
// 此函数由后台同步服务定期调用
// 它使用Redis管道进行高效的批量操作，使用MySQL事务保证数据一致性
func (s *CounterService) SyncBlogViewCountsToMySQL(ctx context.Context) error {
	pattern := "blog:view:*"

	// 从Redis获取所有博客浏览量键
	keys, err := s.redisClient.Keys(ctx, pattern).Result()
	if err != nil {
		logger.Logger.Error("Failed to get blog view keys from Redis", zap.Error(err))
		return err
	}

	if len(keys) == 0 {
		return nil
	}

	// 从Redis获取所有浏览量
	pipe := s.redisClient.Pipeline()
	cmds := make(map[int]*redis.StringCmd)

	for _, key := range keys {
		cmd := pipe.Get(ctx, key)
		blogID := s.extractBlogIDFromKey(key)
		if blogID > 0 {
			cmds[blogID] = cmd
		}
	}

	_, err = pipe.Exec(ctx)
	if err != nil {
		logger.Logger.Error("Failed to execute Redis pipeline", zap.Error(err))
		return err
	}

	// 批量更新MySQL
	tx := s.mysqlDB.Begin()

	for blogID, cmd := range cmds {
		countStr, err := cmd.Result()
		if err != nil {
			tx.Rollback()
			logger.Logger.Error("Failed to get blog view count from Redis",
				zap.Int("blog_id", blogID),
				zap.Error(err))
			return err
		}

		count, err := strconv.ParseInt(countStr, 10, 64)
		if err != nil {
			tx.Rollback()
			logger.Logger.Error("Failed to parse blog view count",
				zap.Int("blog_id", blogID),
				zap.Error(err))
			return err
		}

		// 更新MySQL
		if err := tx.Model(&models.Blog{}).
			Where("id = ?", blogID).
			Update("view_count", count).Error; err != nil {
			tx.Rollback()
			logger.Logger.Error("Failed to update blog view count in MySQL",
				zap.Int("blog_id", blogID),
				zap.Error(err))
			return err
		}
	}

	if err := tx.Commit().Error; err != nil {
		logger.Logger.Error("Failed to commit transaction", zap.Error(err))
		return err
	}

	logger.Logger.Info("Successfully synced blog view counts to MySQL",
		zap.Int("count", len(cmds)))

	return nil
}

// GetBlogViewCountsBatch 从Redis获取多个博客的浏览量
func (s *CounterService) GetBlogViewCountsBatch(ctx context.Context, blogIDs []int) (map[int]int64, error) {
	result := make(map[int]int64)

	if len(blogIDs) == 0 {
		return result, nil
	}

	// 创建Redis键
	keys := make([]string, len(blogIDs))
	blogIDMap := make(map[string]int)

	for i, blogID := range blogIDs {
		key := fmt.Sprintf("blog:view:%d", blogID)
		keys[i] = key
		blogIDMap[key] = blogID
	}

	// 在管道中从Redis获取所有值
	pipe := s.redisClient.Pipeline()
	cmds := make(map[int]*redis.StringCmd)

	for _, key := range keys {
		cmd := pipe.Get(ctx, key)
		blogID := blogIDMap[key]
		cmds[blogID] = cmd
	}

	_, err := pipe.Exec(ctx)
	if err != nil && err != redis.Nil {
		logger.Logger.Error("Failed to execute Redis pipeline for batch view counts", zap.Error(err))
		// 回退：尝试从MySQL获取单个计数
		return s.getBlogViewCountsFromMySQL(ctx, blogIDs)
	}

	// 解析结果
	for blogID, cmd := range cmds {
		countStr, err := cmd.Result()
		if err == nil {
			// Found in Redis
			if count, err := strconv.ParseInt(countStr, 10, 64); err == nil {
				result[blogID] = count
			}
		} else if err == redis.Nil {
			// 在Redis中未找到，从MySQL获取
			count, err := s.getBlogViewCountFromMySQL(ctx, blogID)
			if err == nil {
				result[blogID] = count
			}
		}
	}

	return result, nil
}

// getBlogViewCountsFromMySQL 从MySQL获取多个博客的浏览量
func (s *CounterService) getBlogViewCountsFromMySQL(ctx context.Context, blogIDs []int) (map[int]int64, error) {
	result := make(map[int]int64)

	var blogCounts []struct {
		ID        int64 `json:"id"`
		ViewCount int64 `json:"view_count"`
	}

	err := s.mysqlDB.
		Model(&models.Blog{}).
		Select("id, view_count").
		Where("id IN ?", blogIDs).
		Find(&blogCounts).Error

	if err != nil {
		logger.Logger.Error("Failed to get blog view counts from MySQL", zap.Error(err))
		return result, err
	}

	for _, blog := range blogCounts {
		result[int(blog.ID)] = blog.ViewCount
	}

	return result, nil
}

// getBlogViewCountFromMySQL 从MySQL获取单个博客的浏览量
func (s *CounterService) getBlogViewCountFromMySQL(ctx context.Context, blogID int) (int64, error) {
	var blog struct {
		ViewCount int64 `json:"view_count"`
	}

	err := s.mysqlDB.
		Model(&models.Blog{}).
		Select("view_count").
		Where("id = ?", blogID).
		First(&blog).Error

	if err != nil {
		return 0, err
	}

	return blog.ViewCount, nil
}

// extractBlogIDFromKey 从Redis键中提取博客ID
func (s *CounterService) extractBlogIDFromKey(key string) int {
	var blogID int
	_, err := fmt.Sscanf(key, "blog:view:%d", &blogID)
	if err != nil {
		return 0
	}
	return blogID
}