package db

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/spf13/viper"
	"github.com/xudong7/go-blog-back/pkg/logger"
	"go.uber.org/zap"
)

var redisConn *redis.Client

// 初始化 Redis 連接
func InitRedisConn() {
	redisOptions := &redis.Options{
		Addr:         fmt.Sprintf("%s:%d", viper.GetString("database.redis.host"), viper.GetInt("database.redis.port")),
		Password:     viper.GetString("database.redis.password"),
		DB:           viper.GetInt("database.redis.db"),
		PoolSize:     viper.GetInt("database.redis.pool_size"),
		MinIdleConns: viper.GetInt("database.redis.min_idle_conns"),
		MaxRetries:   viper.GetInt("database.redis.max_retries"),
		DialTimeout:  viper.GetDuration("database.redis.dial_timeout"),
		ReadTimeout:  viper.GetDuration("database.redis.read_timeout"),
		WriteTimeout: viper.GetDuration("database.redis.write_timeout"),
		PoolTimeout:  viper.GetDuration("database.redis.pool_timeout"),
	}

	redisConn = redis.NewClient(redisOptions)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := redisConn.Ping(ctx).Err(); err != nil {
		logger.Logger.Fatal("Failed to connect to Redis", zap.Error(err))
	}

	logger.Logger.Info("Redis connection established", zap.String("redis_options", fmt.Sprintf("%+v", redisOptions)))
}

// 獲取 Redis 連接
func GetRedisConn() (*redis.Client, error) {
	if redisConn == nil {
		return nil, errors.New("Redis connection is not initialized")
	}
	return redisConn, nil
}
