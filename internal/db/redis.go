package db

import (
	"context"
	"fmt"
	"go-blog-back/pkg/logger"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

var redisDB *redis.Client

// GetRedisConn returns the Redis client
func GetRedisConn() *redis.Client {
	return redisDB
}

func InitRedisDB() {
	redisDB = redis.NewClient(&redis.Options{
		Addr:         fmt.Sprintf("%s:%d", viper.GetString("database.redis.host"), viper.GetInt("database.redis.port")),
		Password:     viper.GetString("database.redis.password"),
		DB:           viper.GetInt("database.redis.db"),
		PoolSize:     10,
		MinIdleConns: 2,
		MaxRetries:   3,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		PoolTimeout:  4 * time.Second,
	})

	// Test Redis connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := redisDB.Ping(ctx).Err(); err != nil {
		logger.Logger.Fatal("Failed to connect to Redis", zap.Error(err))
	}
}
