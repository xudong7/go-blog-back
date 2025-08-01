# Go Blog Backend 开发文档

## 项目概述

这是一个基于 Go 语言的博客系统后端项目，采用了分层架构设计，使用 Gin 作为 Web 框架，GORM 作为 ORM 框架，支持 MySQL 和 Redis 数据库。

## 技术栈

- **Go 1.23.0** - 主要开发语言
- **Gin** - Web 框架
- **GORM** - ORM 框架
- **MySQL** - 主数据库
- **Redis** - 缓存数据库
- **JWT** - 身份验证
- **Zap** - 日志库
- **Viper** - 配置管理
- **phpMyAdmin** - MySQL 监控面板
- **Redis Insight** - Redis 监控面板

## 项目结构

```
go-blog-back/
├── cmd/                    # 应用程序入口
│   └── main.go            # 主程序入口
├── internal/               # 内部包，不对外暴露
│   ├── config/            # 配置管理
│   │   ├── config.go      # 配置初始化
│   │   └── settings/      # 配置文件
│   ├── db/                # 数据库连接
│   │   ├── mysql.go       # MySQL 连接管理
│   │   └── redis.go       # Redis 连接管理
│   ├── handlers/          # HTTP 处理器
│   │   ├── auth_handler.go
│   │   └── ping_handler.go
│   ├── middlewares/       # 中间件
│   │   └── cors_middleware.go
│   ├── models/            # 数据模型
│   │   └── user.go
│   ├── repositories/      # 数据访问层
│   │   └── user_repository.go
│   ├── routes/            # 路由定义
│   │   ├── auth_route.go
│   │   └── ping_route.go
│   └── services/          # 业务逻辑层
│       └── auth_service.go
├── pkg/                   # 公共包，可对外暴露
│   ├── constants/         # 常量定义
│   ├── convert/           # 数据转换工具
│   ├── logger/            # 日志工具
│   └── response/          # 响应处理
├── docs/                  # 文档目录
├── scripts/               # 脚本文件
├── bin/                   # 编译输出目录
├── tmp/                   # 临时文件
├── Makefile              # 构建脚本
├── docker-compose.yml    # Docker 配置
├── go.mod               # Go 模块文件
└── README.md            # 项目说明
```

## 核心开发模式

### 1. 数据库连接

#### MySQL 连接
使用 `internal/db.GetMysqlConn()` 获取 MySQL 数据库连接：

```go
// 在 repositories 层使用
import "go-blog-back/internal/db"

func GetUserByID(id int) (*models.User, error) {
    var user models.User
    if err := db.GetMysqlConn().
        Where("id = ?", id).
        First(&user).Error; err != nil {
        return nil, err
    }
    return &user, nil
}
```

#### Redis 连接
使用 `internal/db.GetRedisConn()` 获取 Redis 客户端：

```go
import "go-blog-back/internal/db"

func SetValue(key string, value interface{}) error {
    return db.GetRedisConn().Set(context.Background(), key, value, 0).Err()
}
```

### 2. 配置管理

配置文件位于 `internal/config/settings/common.yml`，使用 Viper 进行管理：

```yaml
database:
  mysql:
    host: "localhost"
    port: 3306
    user: "root"
    password: "password"
    database: "blog_db"
  redis:
    host: "localhost"
    port: 6379
    password: ""
    db: 0

email:
  smtp:
    host: "smtp.qq.com"
    port: 465
    username: "your-email@qq.com"
    password: "your-password"
  from: "your-email@qq.com"
  verification_code:
    expire_minutes: 5

jwt:
  secret: "your-jwt-secret-key-here"
```

### 3. 分层架构

#### Models 层 (internal/models/)
定义数据模型结构：

```go
type User struct {
    ID        int       `json:"id" gorm:"primaryKey"`
    Username  string    `json:"username" gorm:"unique;not null"`
    Password  string    `json:"password" gorm:"not null"`
    // ... 其他字段
}
```

#### Repositories 层 (internal/repositories/)
数据访问层，直接操作数据库：

```go
func GetUserByID(id int) (*models.User, error) {
    var user models.User
    if err := db.GetMysqlConn().
        Where("id = ?", id).
        First(&user).Error; err != nil {
        return nil, err
    }
    return &user, nil
}
```

#### Services 层 (internal/services/)
业务逻辑层，处理业务规则：

```go
func GetUserByID(id int) (*models.User, error) {
    user, err := repositories.GetUserByID(id)
    if err != nil {
        return nil, err
    }
    return user, nil
}
```

#### Handlers 层 (internal/handlers/)
HTTP 处理层，处理 HTTP 请求：

```go
func GetUserByID(ctx *gin.Context) {
    id, err := strconv.Atoi(ctx.Param("id"))
    if err != nil {
        response.BadRequest(ctx, "Invalid user ID")
        return
    }
    
    user, err := services.GetUserByID(id)
    if err != nil {
        response.InternalServerError(ctx)
        return
    }
    
    response.Success(ctx, user)
}
```

#### Routes 层 (internal/routes/)
路由定义层，配置 API 路由：

```go
func UserRoute(r *gin.Engine) {
    v1Group := r.Group("/api/v1")
    {
        v1Group.GET("/users/:id", handlers.GetUserByID)
    }
}
```

### 4. 响应处理

使用 `pkg/response` 包统一处理 HTTP 响应：

```go
import "go-blog-back/pkg/response"

// 成功响应
response.Success(ctx, data)

// 错误响应
response.BadRequest(ctx, "Invalid request")
response.InternalServerError(ctx)
response.NotFound(ctx)
```

### 5. 日志系统

使用 `pkg/logger` 包进行日志记录：

```go
import "go-blog-back/pkg/logger"

// 记录日志
logger.Logger.Info("User login", zap.String("username", username))
logger.Logger.Error("Database connection failed", zap.Error(err))
```

### 6. 常量定义

使用 `pkg/constants` 包定义常量：

```go
import "go-blog-back/pkg/constants"

// 使用常量
responseCode := constants.SUCCESS_CODE
message := constants.SUCCESS_MESSAGE
```

## 开发流程

### 1. 添加新功能

1. **定义模型** (internal/models/)
2. **创建仓库** (internal/repositories/)
3. **实现服务** (internal/services/)
4. **创建处理器** (internal/handlers/)
5. **配置路由** (internal/routes/)

### 2. 数据库操作

- 使用 `db.GetMysqlConn()` 获取数据库连接
- 使用 GORM 进行 CRUD 操作
- 支持链式调用和预加载

### 3. 缓存操作

- 使用 `db.GetRedisConn()` 获取 Redis 客户端
- 支持 String、Hash、List 等数据结构

## 启动和构建

### 使用 Makefile

```bash
# 构建项目
make build

# 运行项目
make run

# 开发模式（热重载）
make dev

# 启动 Docker
make docker-up

# 清理构建文件
make clean
```

### 使用 Docker

```bash
# 启动服务
docker-compose up -d

# 停止服务
docker-compose down
```

## 中间件

### CORS 中间件
已配置跨域中间件，支持前端跨域请求。

## 注意事项

1. **配置文件**：运行前请确保 `internal/config/settings/common.yml` 配置正确
2. **数据库连接**：确保 MySQL 和 Redis 服务正常运行
3. **依赖管理**：使用 Go Modules 管理依赖
4. **日志记录**：所有操作都应记录适当的日志
5. **错误处理**：统一使用 response 包处理错误响应

## 扩展指南

### 添加新的数据库表
1. 在 `internal/models/` 中定义模型
2. 在 `internal/repositories/` 中创建对应的仓库方法
3. 在 `internal/services/` 中实现业务逻辑
4. 在 `internal/handlers/` 中创建 HTTP 处理器
5. 在 `internal/routes/` 中配置路由

### 添加新的中间件
1. 在 `internal/middlewares/` 中创建中间件
2. 在 `cmd/main.go` 中注册中间件

### 添加新的工具函数
1. 在 `pkg/` 下创建对应的包
2. 确保函数可复用且无副作用

## 监控面板

### phpMyAdmin
- **访问地址**: http://localhost:8081
- **功能**: MySQL 数据库管理
- **配置**: 自动连接到 MySQL 容器

### Redis Insight
- **访问地址**: http://localhost:5540
- **功能**: Redis 数据库可视化管理
- **配置**: 需要手动连接到 Redis 容器 (host: blog-redis, port: 6379)

## 身份验证

### JWT 认证
- 使用 JWT 进行用户身份验证
- JWT 密钥通过配置文件 `jwt.secret` 配置
- Token 有效期: 24小时
- 支持用户注册、登录、邮箱验证流程

### 邮箱验证
- 支持邮箱验证码注册
- 验证码有效期: 5分钟 (可配置)
- 使用 Redis 存储验证码和临时用户数据

## Git 提交规范

### Commit 信息格式
所有提交信息都应遵循以下格式：

```
<type>(<scope>): <subject>

<body>

<footer>
```

### Type 类型
- **feat**: 新功能
- **fix**: 修复 bug
- **docs**: 文档更新
- **style**: 代码格式化（不影响功能）
- **refactor**: 重构
- **test**: 测试相关
- **chore**: 构建过程或辅助工具的变动

### Subject 主题
- 简明扼要，不超过 50 个字符
- 使用祈使句语气
- 首字母小写，结尾不加句号

### Body 正文
- 详细描述变更内容
- 每行不超过 72 个字符
- 说明变更的原因和影响

### Footer 页脚
- 包含 Breaking Changes
- 关联 Issue 或 PR

### 示例
```
feat(auth): 实现用户注册和登录功能

- 添加用户注册接口，支持邮箱验证
- 实现JWT身份验证
- 添加用户登录和登出功能
- 集成邮箱验证码发送功能
```

### 自动生成要求
当要求生成 commit 信息时，应包含：
1. 使用正确的 type 类型
2. 清晰描述本次变更的主要内容
3. 列出具体的功能点或修复内容
4. 添加 Claude Code 生成标识
5. 包含所有相关文件的变更