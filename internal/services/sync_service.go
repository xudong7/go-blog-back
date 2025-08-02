package services

import (
	"time"

	"go-blog-back/pkg/logger"

	"go.uber.org/zap"
)

// StartBlogViewCountSync 启动博客浏览计数的后台同步进程
// 该服务在单独的goroutine中运行，每5分钟将Redis计数同步到MySQL
// 它在保持高性能的同时提供自动数据持久化
func StartBlogViewCountSync() {
	logger.Logger.Info("Starting blog view count sync service")

	// 在goroutine中启动同步
	go func() {
		ticker := time.NewTicker(5 * time.Minute) // 每5分钟同步一次
		defer ticker.Stop()

		// 启动时初始同步
		syncBlogViewCounts()

		for {
			select {
			case <-ticker.C:
				syncBlogViewCounts()
			}
		}
	}()
}

// syncBlogViewCounts 处理同步过程，包含全面的错误处理
// 此函数包装实际的同步逻辑，提供日志记录和错误恢复
func syncBlogViewCounts() {
	logger.Logger.Info("Starting blog view count sync")

	if err := SyncBlogViewCountsToMySQL(); err != nil {
		logger.Logger.Error("Failed to sync blog view counts", zap.Error(err))
	} else {
		logger.Logger.Info("Blog view count sync completed successfully")
	}
}
