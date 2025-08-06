package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	"github.com/xudong7/go-blog-back/cmd/routes"
	"github.com/xudong7/go-blog-back/internal/db"
	"github.com/xudong7/go-blog-back/pkg/logger"
	"go.uber.org/zap"
)

func init() {
	logger.Init()

	viper.SetConfigName("common")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./cmd/config")
	if err := viper.ReadInConfig(); err != nil {
		logger.Logger.Error("Failed to read config file", zap.Error(err))
	}

	db.InitMysqlConn()
	db.InitRedisConn()
}

func main() {
	r := gin.Default()

	// 注冊路由
	routes.InitRoutes(r)

	if viper.GetBool("app.debug") {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	if err := r.Run(fmt.Sprintf(":%d", viper.GetInt("app.port"))); err != nil {
		logger.Logger.Error("Failed to start server", zap.Error(err))
	}
	logger.Logger.Info("Server started on port", zap.String("port", viper.GetString("app.port")))
}
