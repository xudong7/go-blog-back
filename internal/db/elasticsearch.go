package db

import (
	"go-blog-back/pkg/logger"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

var esClient *elasticsearch.Client

// InitElasticsearch 初始化Elasticsearch连接
func InitElasticsearch() {
	cfg := elasticsearch.Config{
		Addresses: viper.GetStringSlice("database.elasticsearch.hosts"),
	}

	// 如果配置了用户名密码，添加认证
	username := viper.GetString("database.elasticsearch.username")
	password := viper.GetString("database.elasticsearch.password")
	if username != "" && password != "" {
		cfg.Username = username
		cfg.Password = password
	}

	var err error
	esClient, err = elasticsearch.NewClient(cfg)
	if err != nil {
		logger.Logger.Error("Failed to create Elasticsearch client", zap.Error(err))
		return
	}

	// 测试连接
	res, err := esClient.Info()
	if err != nil {
		logger.Logger.Error("Failed to connect to Elasticsearch", zap.Error(err))
		return
	}
	defer res.Body.Close()

	if res.IsError() {
		logger.Logger.Error("Elasticsearch connection error", zap.String("status", res.Status()))
		return
	}

	logger.Logger.Info("Elasticsearch connected successfully")
}

// GetElasticsearchConn 获取Elasticsearch客户端
func GetElasticsearchConn() *elasticsearch.Client {
	return esClient
}