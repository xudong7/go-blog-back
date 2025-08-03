package main

import (
	"context"
	"go-blog-back/internal/config"
	"go-blog-back/internal/middlewares"
	"go-blog-back/internal/routes"
	"go-blog-back/internal/services"
	"go-blog-back/pkg/logger"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func init() {
	// Initialize configuration and database connections
	config.Init()
}

func main() {
	// Initialize router
	r := gin.Default()

	// Register middleware
	r.Use(middlewares.CORS())
	r.Use(middlewares.Gzip())

	// Register routes
	routes.PingRoute(r)
	routes.UserRoute(r)
	routes.AuthRoute(r)
	routes.BlogRoute(r)
	routes.RegisterSearchRoutes(r)

	// Start blog view count sync service
	syncService := services.GetSyncService()
	syncService.StartBlogViewCountSync(context.Background())

	logger.Logger.Info("Server starting on port 8080")
	if err := r.Run(":8080"); err != nil {
		logger.Logger.Fatal("Failed to start server", zap.Error(err))
	}
}
