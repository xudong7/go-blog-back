package config

import (
	"go-blog-back/internal/db"
	"go-blog-back/pkg/logger"

	"github.com/spf13/viper"
	"go.uber.org/zap"
)

func Init() {
	// Initialize logger
	logger.Init()

	// Load configuration
	viper.SetConfigName("common")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("internal/config/settings")
	if err := viper.ReadInConfig(); err != nil {
		logger.Logger.Fatal("Failed to read config", zap.Error(err))
	}

	// Initialize database connections
	initDB()
}

func initDB() {
	// MySQL configuration
	db.InitMysqlDB()

	// Redis configuration
	db.InitRedisDB()

	// Elasticsearch configuration
	db.InitElasticsearch()
}
