# Go Blog Backend

基于 Go 语言的生产级博客系统后端，采用清洁架构设计，具备完整的安全措施和性能优化。

## 技术栈

- **Go 1.23.0** - 主要开发语言
- **Gin** - Web 框架
- **GORM** - ORM 框架
- **MySQL** - 主数据库
- **Redis** - 缓存和计数器
- **Elasticsearch** - 全文搜索
- **JWT** - 身份验证
- **bcrypt** - 密码哈希
- **Zap** - 日志库
- **Viper** - 配置管理

## 快速开始

### 1. 启动服务
```bash
# 启动所有依赖服务
make docker-up

# 构建并运行应用
make run
```

### 2. 验证部署
```bash
# 检查应用状态
curl http://localhost:8080/api/v1/ping

# 检查搜索功能
curl "http://localhost:8080/api/v1/search/blogs?q=test"
```

## 核心功能

- **用户认证**: JWT 身份验证，邮箱验证
- **博客管理**: CRUD 操作，浏览计数
- **全文搜索**: Elasticsearch 集成，中文分词
- **性能优化**: Redis 缓存，自动同步
- **安全保护**: 敏感信息过滤，输入验证

## 项目结构

```
go-blog-back/
├── cmd/                    # 应用程序入口
├── internal/               # 内部包
│   ├── config/            # 配置管理
│   ├── db/                # 数据库连接
│   ├── handlers/          # HTTP 处理器
│   ├── middlewares/       # 中间件
│   ├── models/            # 数据模型
│   ├── repositories/      # 数据访问层
│   ├── routes/            # 路由定义
│   ├── search/            # 搜索服务
│   └── services/          # 业务逻辑层
├── pkg/                   # 公共包
├── docs/                  # 文档目录
└── scripts/               # 脚本文件
```

## 监控面板

- **phpMyAdmin**: http://localhost:8081 - MySQL 管理
- **Redis Insight**: http://localhost:5540 - Redis 管理
- **Elasticsearch**: http://localhost:9200 - ES 管理

## 详细文档

- [开发指南](docs/development.md) - 开发流程和架构说明
- [API 文档](docs/api.md) - 接口文档和使用示例
- [部署指南](docs/deployment.md) - 部署和配置说明
- [搜索功能](docs/elasticsearch-guide.md) - Elasticsearch 使用说明

## 开发命令

```bash
# 开发模式（热重载）
make dev

# 构建项目
make build

# 运行项目
make run

# 清理构建文件
make clean

# 启动 Docker 服务
make docker-up

# 停止 Docker 服务
make docker-down
```

## 环境要求

- **Go**: 1.23.0 或更高版本
- **Docker**: 用于运行依赖服务
- **内存**: 推荐 4GB RAM
- **存储**: 推荐 20GB SSD

## 主要特性

### 🔐 安全特性
- **JWT 身份验证** - 24小时过期，HS256签名
- **密码加密** - bcrypt强哈希，邮箱验证
- **浏览计数** - Redis高性能计数，5分钟自动同步到MySQL
- **全文搜索** - Elasticsearch集成，IK中文分词
- **数据保护** - 敏感信息过滤，输出验证
- **监控工具** - phpMyAdmin和Redis Insight集成
- **压缩优化** - Gzip压缩，60-80%带宽减少
- **容器化** - Docker和Docker Compose支持

### 🚀 性能优化
- **Redis缓存** - 高性能计数缓存，自动降级
- **数据库优化** - 合理索引，连接池管理
- **响应优化** - Gzip压缩，JSON格式统一
- **批量操作** - Redis管道操作，提高性能

### 🛠️ 开发友好
- **清洁架构** - 分层设计，模块化开发
- **中间件支持** - JWT认证，CORS，Gzip
- **统一响应** - 标准化JSON响应格式
- **错误处理** - 完善的错误处理机制
- **日志系统** - 结构化日志记录

## 许可证

本项目采用 MIT 许可证 - 查看 [LICENSE](LICENSE) 文件了解详情

## 致谢

- [Gin](https://github.com/gin-gonic/gin) - Web 框架
- [GORM](https://github.com/go-gorm/gorm) - ORM 框架
- [Elasticsearch](https://www.elastic.co/) - 搜索引擎
- [Redis](https://redis.io/) - 缓存数据库

## 贡献

欢迎提交 Issue 和 Pull Request 来改进这个项目！

---

这是一个生产就绪的 Go 博客后端项目，具备完整的功能和良好的架构设计。