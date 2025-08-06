package db

import (
	"errors"
	"fmt"

	"github.com/spf13/viper"
	"github.com/xudong7/go-blog-back/internal/models"
	"github.com/xudong7/go-blog-back/pkg/logger"
	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var mysqlConn *gorm.DB

// 初始化 MySQL 連接
func InitMysqlConn() {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=true&loc=Local&charset=utf8mb4&collation=utf8mb4_unicode_ci",
		viper.GetString("database.mysql.user"),
		viper.GetString("database.mysql.password"),
		viper.GetString("database.mysql.host"),
		viper.GetInt("database.mysql.port"),
		viper.GetString("database.mysql.database"))

	var err error
	mysqlConn, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		logger.Logger.Error("Failed to connect to MySQL", zap.Error(err))
	}

	autoMigrate()
	logger.Logger.Info("MySQL connection established", zap.String("dsn", dsn))
}

// 自動遷移數據庫結構
func autoMigrate() {
	if mysqlConn == nil {
		logger.Logger.Error("MySQL connection is not initialized")
		return
	}

	if err := mysqlConn.AutoMigrate(&models.User{}); err != nil {
		logger.Logger.Error("Failed to auto migrate", zap.Error(err))
	}
}

// 獲取 MySQL 連接
func GetMysqlConn() (*gorm.DB, error) {
	if mysqlConn == nil {
		return nil, errors.New("MySQL connection is not initialized")
	}
	return mysqlConn, nil
}
