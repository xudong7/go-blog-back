# Go Blog Backend 开发文档

## 项目概述

这是一个基于 Go 语言的博客系统后端项目，采用了分层架构设计，使用 Gin 作为 Web 框架，GORM 作为 ORM 框架，支持 MySQL 和 Redis 数据库。

## 技术栈

- **Go 1.23.0** - 主要开发语言
- **Gin** - Web 框架
- **GORM** - ORM 框架
- **MySQL** - 主数据库
- **Redis** - 缓存数据库和计数器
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
│   │   ├── blog_handler.go
│   │   └── ping_handler.go
│   ├── middlewares/       # 中间件
│   │   └── cors_middleware.go
│   ├── models/            # 数据模型
│   │   ├── blog.go
│   │   └── user.go
│   ├── repositories/      # 数据访问层
│   │   ├── blog_repository.go
│   │   └── user_repository.go
│   ├── routes/            # 路由定义
│   │   ├── auth_route.go
│   │   ├── blog_route.go
│   │   └── ping_route.go
│   └── services/          # 业务逻辑层
│       ├── auth_service.go
│       ├── blog_service.go
│       ├── redis_counter_service.go
│       └── sync_service.go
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

## Redis 计数系统

### 系统概述

为了提高博客浏览计数的性能，项目实现了基于Redis的计数系统，通过将计数操作从MySQL转移到Redis，显著减少数据库负担。

### 核心特性

- **高性能计数**: 使用Redis内存计数，支持高并发访问
- **自动同步**: 后台服务每5分钟自动同步Redis计数到MySQL
- **降级机制**: Redis故障时自动降级到MySQL查询
- **批量操作**: 使用Redis Pipeline提高批量查询效率
- **数据一致性**: 通过事务保证批量同步的数据一致性

### 使用方法

#### 1. 增加浏览计数

```go
// 在 services 层使用
import "go-blog-back/internal/services"

func GetBlogByID(id int) (*models.Blog, error) {
    blog, err := repositories.GetBlogByID(id)
    if err != nil {
        return nil, err
    }
    
    // 使用Redis增加浏览计数（异步）
    go services.IncrementBlogViewCount(id)
    
    return blog, nil
}
```

#### 2. 获取浏览计数

```go
// 单个博客计数
viewCount, err := services.GetBlogViewCount(blogID)

// 批量获取博客计数
blogIDs := []int{1, 2, 3}
viewCounts, err := services.GetBlogViewCountsBatch(blogIDs)
```

#### 3. 手动同步

```go
// 手动触发同步（管理员API）
err := services.SyncBlogViewCountsToMySQL()
```

### Redis 键设计

- **键格式**: `blog:view:{blog_id}`
- **数据类型**: String (存储计数值)
- **过期时间**: 7天 (防止内存泄漏)
- **示例**: `blog:view:1` 存储博客ID为1的浏览计数

### 同步机制

#### 自动同步

- **同步间隔**: 5分钟
- **同步方式**: 后台goroutine定时执行
- **事务保证**: 使用MySQL事务确保数据一致性
- **错误处理**: 完整的错误日志和恢复机制

#### 手动同步

- **API端点**: `POST /api/v1/blogs/sync-view-counts`
- **权限要求**: 管理员权限
- **使用场景**: 紧急数据同步或维护操作

### 性能优化

#### 1. 批量查询优化

使用Redis Pipeline一次性获取多个博客的浏览计数：

```go
// 获取多个博客的浏览计数
viewCounts, err := services.GetBlogViewCountsBatch(blogIDs)
for i := range blogs {
    if count, exists := viewCounts[blogs[i].ID]; exists {
        blogs[i].ViewCount = int(count)
    }
}
```

#### 2. 缓存降级

当Redis不可用时，系统自动降级到MySQL查询：

```go
// 自动降级逻辑（已在服务层实现）
viewCount, err := services.GetBlogViewCount(blogID)
// 如果Redis故障，会自动从MySQL获取
```

### 监控和调试

#### 1. 日志监控

系统会记录以下关键日志：

- Redis连接状态
- 计数递增操作
- 同步操作结果
- 降级操作记录

#### 2. Redis Insight监控

使用Redis Insight可以：

- 查看所有计数键: `blog:view:*`
- 监控键的过期时间
- 检查计数器的实时值

#### 3. MySQL数据验证

可以通过phpMyAdmin验证同步的数据：

```sql
-- 查看博客浏览计数
SELECT id, title, view_count FROM blogs;
```

### 扩展指南

#### 添加新的计数类型

1. 在 `redis_counter_service.go` 中添加新的函数
2. 定义新的键格式和过期时间
3. 在同步服务中添加对应的同步逻辑
4. 更新相关API和业务逻辑

#### 修改同步间隔

在 `sync_service.go` 中修改 `time.NewTicker` 参数：

```go
// 修改同步间隔（例如改为10分钟）
ticker := time.NewTicker(10 * time.Minute)
```

#### 调整缓存策略

可以修改以下参数：

- **过期时间**: 在 `IncrementBlogViewCount` 中修改 `7*24*time.Hour`
- **同步间隔**: 在 `sync_service.go` 中修改ticker间隔
- **批量大小**: 在批量查询函数中调整chunk大小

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

### 启动顺序

1. **启动基础服务**
   ```bash
   # 启动MySQL和Redis
   make docker-up
   ```

2. **启动应用**
   ```bash
   # 启动Go应用（会自动启动Redis计数同步服务）
   make run
   ```

3. **验证服务**
   ```bash
   # 检查应用状态
   curl http://localhost:8080/ping
   
   # 检查Redis计数同步日志
   # 应用启动时会显示 "Starting blog view count sync service"
   ```

### Redis计数系统启动

应用启动时会自动：

1. **初始化Redis连接**
2. **启动后台同步服务**
3. **执行初始数据同步**
4. **开始定时同步任务（每5分钟）**

可以通过以下日志确认服务正常启动：

```
{"level":"info","msg":"Starting blog view count sync service"}
{"level":"info","msg":"Starting blog view count sync"}
{"level":"info","msg":"Blog view count sync completed successfully"}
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

## 代码规范

### 语言要求
- **代码注释**：所有代码注释必须使用中文
- **日志信息**：所有日志信息必须使用英文
- **变量名**：变量名和函数名使用英文

### API 文档格式
对于处理器函数，使用以下注释格式：

```go
/*
功能描述
api文档：https://api-documentation-url
METHOD /api/v1/endpoint

    {
        "request_field": "example",
        "another_field": "example_value"
    }
*/
```

**示例：**
```go
/*
用户注册
api文档：https://example.com/api/docs
POST /api/v1/auth/register

    {
        "username": "example",
        "email": "example@example.com",
        "password": "password123"
    }
*/
func (h *AuthHandler) Register(c *gin.Context) {
    // 处理用户注册逻辑
}
```

### 日志规范
```go
// 正确的日志格式（英文）
logger.Logger.Info("User login successful", zap.String("username", username))
logger.Logger.Error("Database connection failed", zap.Error(err))

// 错误的日志格式（中文）
logger.Logger.Info("用户登录成功", zap.String("username", username))
```

## 注意事项

1. **配置文件**：运行前请确保 `internal/config/settings/common.yml` 配置正确
2. **数据库连接**：确保 MySQL 和 Redis 服务正常运行
3. **依赖管理**：使用 Go Modules 管理依赖
4. **日志记录**：所有操作都应记录适当的日志
5. **错误处理**：统一使用 response 包处理错误响应
6. **代码规范**：严格按照项目代码规范进行开发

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