package db

import (
	"fmt"
	"go-blog-back/internal/models"
	"go-blog-back/pkg/logger"

	"github.com/spf13/viper"
	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var mysqlDB *gorm.DB

// GetMysqlConn returns the MySQL database connection
func GetMysqlConn() *gorm.DB {
	return mysqlDB
}

func InitMysqlDB() {
	// MySQL configuration
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=true&loc=Local&charset=utf8mb4&collation=utf8mb4_unicode_ci",
		viper.GetString("database.mysql.user"),
		viper.GetString("database.mysql.password"),
		viper.GetString("database.mysql.host"),
		viper.GetInt("database.mysql.port"),
		viper.GetString("database.mysql.database"))

	var err error
	mysqlDB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		logger.Logger.Fatal("Failed to connect to MySQL", zap.Error(err))
	}

	// AutoMigrate models
	if err := mysqlDB.AutoMigrate(&models.User{}); err != nil {
		logger.Logger.Fatal("Failed to migrate database", zap.Error(err))
	}

	logger.Logger.Info("Database migrated successfully")
}
