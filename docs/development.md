# Go Blog Backend 开发文档

## 项目概述

这是一个基于 Go 语言的生产级博客系统后端项目，采用清洁架构设计原则，具备完整的安全措施、性能优化和可扩展性。项目使用 Gin 作为 Web 框架，GORM 作为 ORM 框架，支持 MySQL 和 Redis 数据库，并实现了 JWT 身份验证、Redis 缓存、邮箱验证等企业级功能。

## 技术栈

- **Go 1.23.0** - 主要开发语言
- **Gin** - Web 框架
- **GORM** - ORM 框架
- **MySQL** - 主数据库
- **Redis** - 缓存数据库和计数器
- **JWT** - 身份验证
- **bcrypt** - 密码哈希
- **Zap** - 日志库
- **Viper** - 配置管理
- **gomail** - 邮件发送
- **phpMyAdmin** - MySQL 监控面板
- **Redis Insight** - Redis 监控面板

## 完整 API 端点

### 身份验证端点
- **POST** `/api/v1/auth/register` - 用户注册（邮箱验证）
- **POST** `/api/v1/auth/verify` - 邮箱验证码验证
- **POST** `/api/v1/auth/login` - 用户登录（JWT 生成）
- **POST** `/api/v1/auth/logout` - 用户登出

### 博客端点
- **POST** `/api/v1/blogs` - 创建博客（需要认证，使用 JWT 用户 ID）
- **GET** `/api/v1/blogs` - 获取博客列表（分页，可选认证）
- **GET** `/api/v1/blogs/:id` - 根据 ID 获取博客（可选认证）
- **PUT** `/api/v1/blogs/:id` - 更新博客（需要认证）
- **DELETE** `/api/v1/blogs/:id` - 删除博客（需要认证）
- **POST** `/api/v1/blogs/sync-view-counts` - 手动同步浏览计数（需要认证）

### 作者端点
- **GET** `/api/v1/authors/:author_id/blogs` - 获取作者博客列表（可选认证）

### 用户端点
- **GET** `/api/v1/users/profile` - 获取用户资料（需要认证，使用 JWT 用户 ID）

### 系统端点
- **GET** `/api/v1/ping` - 健康检查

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
│   │   ├── auth_handler.go    # 身份验证处理器
│   │   ├── blog_handler.go    # 博客处理器
│   │   ├── ping_handler.go    # 健康检查处理器
│   │   └── user_handler.go    # 用户处理器
│   ├── middlewares/       # 中间件
│   │   ├── auth_middleware.go     # JWT 认证中间件
│   │   ├── cors_middleware.go     # CORS 中间件
│   │   └── gzip_middleware.go     # Gzip 压缩中间件
│   ├── models/            # 数据模型
│   │   ├── blog.go        # 博客模型
│   │   ├── responses.go   # 安全响应类型
│   │   └── user.go        # 用户模型
│   ├── repositories/      # 数据访问层
│   │   ├── blog_repository.go    # 博客数据访问
│   │   └── user_repository.go    # 用户数据访问
│   ├── routes/            # 路由定义
│   │   ├── auth_route.go      # 身份验证路由
│   │   ├── blog_route.go      # 博客路由
│   │   ├── ping_route.go      # 健康检查路由
│   │   └── user_route.go      # 用户路由
│   └── services/          # 业务逻辑层
│       ├── auth_service.go      # 身份验证服务
│       ├── blog_service.go      # 博客服务
│       ├── redis_counter_service.go # Redis 计数服务
│       ├── sync_service.go      # 同步服务
│       └── user_service.go      # 用户服务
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

## 数据库模型

### 用户模型
```go
type User struct {
    ID        int       `json:"id" gorm:"primaryKey"`
    Username  string    `json:"username" gorm:"unique;not null"`
    Password  string    `json:"password" gorm:"not null"`
    Nickname  string    `json:"nickname" gorm:"default:''"`
    Bio       string    `json:"bio" gorm:"default:''"`
    Avatar    string    `json:"avatar" gorm:"default:''"`
    Role      int       `json:"role" gorm:"default:0;comment:0-普通用户，1-管理员"`
    Status    int       `json:"status" gorm:"default:0;comment:0-未启用，1-启用"`
    Email     string    `json:"email" gorm:"unique;not null"`
    CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
    UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}
```

### 博客模型
```go
type Blog struct {
    ID        int       `json:"id" gorm:"primaryKey"`
    Title     string    `json:"title" gorm:"type:varchar(255);not null;index"`
    Content   string    `json:"content" gorm:"type:text;not null"`
    Summary   string    `json:"summary" gorm:"type:varchar(500);default:''"`
    AuthorID  int       `json:"author_id" gorm:"not null;index"`
    Author    User      `json:"author" gorm:"foreignKey:AuthorID"`
    Status    int       `json:"status" gorm:"default:0;comment:0-草稿，1-已发布，2-已归档"`
    ViewCount int       `json:"view_count" gorm:"default:0"`
    CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
    UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}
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
定义数据模型结构，包含 GORM 标签和关系映射：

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
业务逻辑层，处理业务规则和 Redis 集成：

```go
func GetUserByID(id int) (*models.SafeUser, error) {
    user, err := repositories.GetUserByID(id)
    if err != nil {
        return nil, err
    }
    // 返回安全的用户响应，排除敏感信息
    safeUser := user.ToSafeUser()
    return &safeUser, nil
}
```

#### Handlers 层 (internal/handlers/)
HTTP 处理层，处理 HTTP 请求和 JWT 上下文：

```go
func GetUserProfile(ctx *gin.Context) {
    // 从 JWT 上下文中获取用户 ID
    userID, exists := ctx.Get("user_id")
    if !exists {
        response.Unauthorized(ctx)
        return
    }
    
    // 转换用户 ID 为 int 类型
    id, ok := userID.(float64)
    if !ok {
        response.InternalServerError(ctx)
        return
    }
    
    user, err := services.GetUserByID(int(id))
    if err != nil {
        response.InternalServerError(ctx)
        return
    }
    
    response.Success(ctx, user)
}
```

#### Routes 层 (internal/routes/)
路由定义层，配置 API 路由和中间件：

```go
func UserRoute(r *gin.Engine) {
    v1Group := r.Group("/api/v1")
    {
        v1Group.GET("/users/profile", middlewares.AuthMiddleware(), handlers.GetUserProfile)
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
response.Unauthorized(ctx)
```

### 5. 日志系统

使用 `pkg/logger` 包进行日志记录：

```go
import "go-blog-back/pkg/logger"

// 记录日志
logger.Logger.Info("User login successful", zap.String("username", username))
logger.Logger.Error("Database connection failed", zap.Error(err))
```

## 安全开发指南

### JWT 身份验证安全

#### JWT 上下文使用模式
```go
// 始终使用 JWT 上下文而不是请求参数
userID, exists := ctx.Get("user_id")
if !exists {
    response.Unauthorized(ctx)
    return
}

// 从 float64 转换为 int
id, ok := userID.(float64)
if !ok {
    response.InternalServerError(ctx)
    return
}

authorID := int(id)
```

#### 安全的 API 设计
- **CreateBlog**: 使用 JWT 用户 ID 而不是请求体中的 author_id
- **GetUserProfile**: 使用 JWT 用户 ID 而不是路径参数
- **所有认证端点**: 使用适当的中间件堆栈

#### 认证中间件类型

1. **AuthMiddleware()**: 需要认证的端点
2. **OptionalAuthMiddleware()**: 可选认证的公开端点
3. **AdminOnlyMiddleware()**: 仅管理员访问（role = 1）

### 密码安全

- **哈希**: 使用 bcrypt 默认成本进行密码哈希
- **验证**: 注册时强密码要求
- **邮箱验证**: 6 位验证码，5 分钟过期，防止虚假账户

### 敏感信息保护

#### 安全响应类型
项目使用专门的安全响应类型来防止敏感信息泄露：

```go
// 安全用户响应类型（排除 password 和 email）
type SafeUser struct {
    ID        int       `json:"id"`
    Username  string    `json:"username"`
    Nickname  string    `json:"nickname"`
    Bio       string    `json:"bio"`
    Avatar    string    `json:"avatar"`
    Role      int       `json:"role"`
    Status    int       `json:"status"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}

// 安全博客响应类型（包含安全的作者信息）
type SafeBlog struct {
    ID        int       `json:"id"`
    Title     string    `json:"title"`
    Content   string    `json:"content"`
    Summary   string    `json:"summary"`
    AuthorID  int       `json:"author_id"`
    Author    SafeUser  `json:"author"`
    Status    int       `json:"status"`
    ViewCount int       `json:"view_count"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}
```

#### 转换方法
模型提供自动转换方法：

```go
// 用户模型转换
func (u *User) ToSafeUser() SafeUser {
    return SafeUser{
        ID:        u.ID,
        Username:  u.Username,
        Nickname:  u.Nickname,
        Bio:       u.Bio,
        Avatar:    u.Avatar,
        Role:      u.Role,
        Status:    u.Status,
        CreatedAt: u.CreatedAt,
        UpdatedAt: u.UpdatedAt,
    }
}

// 博客模型转换
func (b *Blog) ToSafeBlog() SafeBlog {
    return SafeBlog{
        ID:        b.ID,
        Title:     b.Title,
        Content:   b.Content,
        Summary:   b.Summary,
        AuthorID:  b.AuthorID,
        Author:    b.Author.ToSafeUser(),
        Status:    b.Status,
        ViewCount: b.ViewCount,
        CreatedAt: b.CreatedAt,
        UpdatedAt: b.UpdatedAt,
    }
}
```

#### API 响应示例
所有用户相关的 API 响应都使用安全类型：

```json
// 用户登录响应
{
  "code": 200,
  "message": "success",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
      "id": 1,
      "username": "john_doe",
      "nickname": "John",
      "bio": "Software developer",
      "avatar": "https://example.com/avatar.jpg",
      "role": 0,
      "status": 1,
      "created_at": "2024-01-01T00:00:00Z",
      "updated_at": "2024-01-01T00:00:00Z"
    }
  }
}

// 博客响应
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "title": "My First Blog",
    "content": "Blog content here...",
    "summary": "A brief summary",
    "author_id": 1,
    "author": {
      "id": 1,
      "username": "john_doe",
      "nickname": "John",
      "bio": "Software developer",
      "avatar": "https://example.com/avatar.jpg",
      "role": 0,
      "status": 1,
      "created_at": "2024-01-01T00:00:00Z",
      "updated_at": "2024-01-01T00:00:00Z"
    },
    "status": 1,
    "view_count": 42,
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  }
}
```

#### 实现原则
- **不修改原始模型**: 保持 `User` 和 `Blog` 模型不变，确保数据库操作正常
- **服务层转换**: 在服务层自动将模型转换为安全响应类型
- **选择性赋值**: 只将安全的字段赋值给响应类型
- **类型安全**: 使用强类型确保编译时检查
- **一致应用**: 所有用户相关的 API 都使用相同的安全模式

### 输入验证

- **请求绑定**: 使用 Gin 的绑定标签进行请求验证
- **JWT 上下文**: 处理请求前验证 JWT 上下文
- **输入清理**: 防止注入攻击
- **类型转换**: JWT 声明的正确类型转换

## Redis 计数系统

### 系统概述

为了提高博客浏览计数的性能，项目实现了基于Redis的计数系统，通过将计数操作从MySQL转移到Redis，显著减少数据库负担。

### 核心特性

- **高性能计数**: 使用Redis内存计数，支持高并发访问
- **自动同步**: 后台服务每5分钟自动同步Redis计数到MySQL
- **降级机制**: Redis故障时自动降级到MySQL查询
- **批量操作**: 使用Redis Pipeline提高批量查询效率
- **数据一致性**: 通过事务保证批量同步的数据一致性
- **内存管理**: 7天TTL防止内存泄漏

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

- **博客浏览计数**: `blog:view:{blog_id}` - 存储单个博客的浏览计数
- **邮箱验证**: `verify:{username}:{email}` - 存储验证码和用户数据
- **数据类型**: String (存储计数值)
- **过期时间**: 7天 (防止内存泄漏)
- **示例**: `blog:view:1` 存储博客ID为1的浏览计数

### 邮箱验证系统

#### Redis 键设计
- **键格式**: `verify:{username}:{email}`
- **数据结构**: Hash 存储用户数据和验证码
- **过期时间**: 5分钟
- **自动清理**: 验证成功后删除键

#### 验证流程
1. 用户注册时，将验证码和用户数据存储到 Redis
2. 发送包含验证码的邮件
3. 用户提交验证码进行验证
4. 验证成功后，从 Redis 获取用户数据并创建账户
5. 删除 Redis 中的验证数据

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

## 中间件系统

### JWT 认证中间件

#### 功能特性
- **Token 验证**: 提取和验证 Bearer token
- **上下文存储**: 在 Gin 上下文中存储用户信息
- **错误处理**: 适当的 HTTP 状态码和错误消息
- **管理员检查**: 管理员端点的额外角色验证

#### 上下文数据
```go
// 存储在上下文中的用户信息
c.Set("user_id", claims["user_id"])
c.Set("username", claims["username"])
c.Set("email", claims["email"])
c.Set("role", claims["role"])
c.Set("status", claims["status"])
```

#### 使用示例
```go
// 在处理器中获取用户信息
userID, exists := ctx.Get("user_id")
if exists {
    id := int(userID.(float64))
    // 使用用户ID
}
```

### CORS 中间件
已配置跨域中间件，支持前端跨域请求：
- **允许所有来源**: `*`
- **支持方法**: GET, POST, PUT, DELETE, OPTIONS
- **自动处理**: 预检请求自动处理

### Gzip 压缩中间件

#### 实现原理
- **客户端检测**: 通过检查 `Accept-Encoding` 请求头判断客户端是否支持 gzip
- **自动压缩**: 对支持的客户端自动压缩响应数据
- **响应头设置**: 自动设置 `Content-Encoding: gzip` 和 `Vary: Accept-Encoding` 头
- **透明处理**: 对业务代码完全透明，无需修改现有处理器

#### 性能优势
- **减少带宽**: 通常可减少 60-80% 的传输数据量
- **兼容性强**: 只对支持 gzip 的客户端启用压缩
- **接口完整**: 实现了 `http.Flusher` 和 `http.Hijacker` 接口，支持 WebSocket 和流式传输

#### 技术实现
- **压缩器**: 使用 Go 标准库 `compress/gzip` 包
- **Writer 替换**: 通过自定义 `gzipWriter` 替换默认的响应写入器
- **内存管理**: 使用 `defer` 确保压缩器正确关闭，避免内存泄漏
- **错误处理**: 优雅处理压缩过程中的错误，保证服务稳定性

#### 使用示例
```go
// 在 main.go 中自动注册
r.Use(middlewares.Gzip())

// 无需在处理器中添加任何特殊处理
func GetBlog(ctx *gin.Context) {
    blog, err := services.GetBlogByID(id)
    if err != nil {
        response.InternalServerError(ctx)
        return
    }
    response.Success(ctx, blog)  // 自动压缩响应数据
}
```

## 性能优化指南

### Redis 缓存策略
- **博客浏览计数**: Redis 缓存高性能读取操作
- **批量操作**: 使用管道操作进行多键访问
- **后台同步**: 自动同步防止数据丢失同时保持性能
- **降级机制**: Redis 不可用时优雅降级到 MySQL

### 数据库优化
- **索引**: 在频繁查询的字段上建立适当索引（title, author_id, status）
- **连接池**: MySQL 和 Redis 的高效连接管理
- **分页**: 大数据集的限制分页

### 响应优化
- **Gzip 压缩**: 显著减少带宽使用
- **结构化响应**: 一致的 JSON 格式便于客户端处理
- **错误处理**: 适当的 HTTP 状态码和错误消息

## 开发流程

### 1. 添加新功能

1. **定义模型** (internal/models/) - 定义数据结构和 GORM 标签
2. **创建仓库** (internal/repositories/) - 实现数据访问层
3. **实现服务** (internal/services/) - 实现业务逻辑和 Redis 集成
4. **创建处理器** (internal/handlers/) - 实现 HTTP 处理和 JWT 上下文使用
5. **配置路由** (internal/routes/) - 配置 API 路由和中间件

### 2. 安全开发流程

1. **身份验证**: 为需要保护的端点添加适当的认证中间件
2. **用户上下文**: 使用 JWT 上下文而不是请求参数获取用户信息
3. **输入验证**: 使用 Gin 绑定标签验证所有输入
4. **错误处理**: 实现适当的错误处理和日志记录
5. **权限检查**: 验证用户权限和角色
6. **敏感信息保护**: 使用安全响应类型，确保 API 响应不包含敏感信息

#### 敏感信息保护开发流程

1. **定义安全响应类型**: 在 `internal/models/responses.go` 中定义安全类型
2. **实现转换方法**: 为模型添加 `ToSafeXXX()` 转换方法
3. **更新服务层**: 修改服务方法返回安全类型而不是原始模型
4. **测试响应**: 验证 API 响应不包含敏感信息
5. **文档更新**: 更新 API 文档反映新的响应结构

### 3. 数据库操作

- 使用 `db.GetMysqlConn()` 获取数据库连接
- 使用 GORM 进行 CRUD 操作
- 支持链式调用和预加载
- 实现适当的错误处理

### 4. 缓存操作

- 使用 `db.GetRedisConn()` 获取 Redis 客户端
- 支持 String、Hash、List 等数据结构
- 实现适当的错误处理和降级机制
- 使用批量操作提高性能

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

# 停止 Docker
make docker-down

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
   curl http://localhost:8080/api/v1/ping
   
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

## 代码规范

### 语言要求
- **代码注释**: 所有代码注释必须使用中文
- **日志信息**: 所有日志信息必须使用英文
- **变量名**: 变量名和函数名使用英文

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

## 错误处理最佳实践

### 1. Redis 错误处理
```go
// 始终处理 Redis 错误并提供 MySQL 降级
viewCount, err := services.GetBlogViewCount(blogID)
if err != nil {
    // 自动降级到 MySQL，记录错误日志
    logger.Logger.Error("Redis error, falling back to MySQL", zap.Error(err))
}
```

### 2. 数据库错误处理
```go
// 使用适当的 HTTP 状态码
user, err := services.GetUserByID(id)
if err != nil {
    if errors.Is(err, gorm.ErrRecordNotFound) {
        response.NotFound(ctx)
        return
    }
    response.InternalServerError(ctx)
    return
}
```

### 3. JWT 错误处理
```go
// 验证 JWT 上下文
userID, exists := ctx.Get("user_id")
if !exists {
    response.Unauthorized(ctx)
    return
}
```

## 监控和调试

### 日志监控

系统会记录以下关键日志：

- **认证日志**: 用户登录、登出、验证失败
- **Redis 连接**: Redis 连接状态和错误
- **计数操作**: 博客浏览计数递增操作
- **同步操作**: Redis 到 MySQL 的同步结果
- **降级操作**: Redis 故障时的降级记录
- **错误日志**: 所有系统错误的详细记录

### Redis Insight监控

使用Redis Insight可以：

- **查看计数键**: `blog:view:*` 查看所有博客计数
- **查看验证键**: `verify:*` 查看邮箱验证数据
- **监控过期时间**: 检查键的 TTL 设置
- **检查实时值**: 监控计数器的实时值

### phpMyAdmin监控

可以通过phpMyAdmin验证同步的数据：

```sql
-- 查看博客浏览计数
SELECT id, title, view_count FROM blogs ORDER BY view_count DESC;

-- 查看用户统计
SELECT COUNT(*) as total_users, 
       SUM(CASE WHEN status = 1 THEN 1 ELSE 0 END) as active_users
FROM users;

-- 查看博客统计
SELECT COUNT(*) as total_blogs,
       SUM(CASE WHEN status = 1 THEN 1 ELSE 0 END) as published_blogs,
       SUM(view_count) as total_views
FROM blogs;
```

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
3. 确保适当的错误处理和日志记录

### 添加新的工具函数
1. 在 `pkg/` 下创建对应的包
2. 确保函数可复用且无副作用
3. 添加适当的文档和测试

### 扩展 Redis 功能
1. 在 `redis_counter_service.go` 中添加新的函数
2. 定义新的键格式和过期时间
3. 在同步服务中添加对应的同步逻辑
4. 更新相关 API 和业务逻辑

## 监控面板

### phpMyAdmin
- **访问地址**: http://localhost:8081
- **功能**: MySQL 数据库管理
- **配置**: 自动连接到 MySQL 容器
- **使用**: 查看数据、执行查询、管理表结构

### Redis Insight
- **访问地址**: http://localhost:5540
- **功能**: Redis 数据库可视化管理
- **配置**: 需要手动连接到 Redis 容器 (host: blog-redis, port: 6379)
- **使用**: 查看键值、监控性能、执行命令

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
- **security**: 安全改进和修复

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

### 安全修复示例
```
security(blog): 修复博客创建中的用户ID操纵漏洞

- 从 BlogCreateRequest 中移除 author_id 防止 ID 伪造
- 更新 CreateBlog 使用 JWT 上下文中的用户 ID
- 更新 GetUserProfile 使用 JWT 用户 ID 而不是路径参数
- 添加 JWT 上下文提取的错误处理
```

### 自动生成要求
当要求生成 commit 信息时，应包含：
1. 使用正确的 type 类型
2. 清晰描述本次变更的主要内容
3. 列出具体的功能点或修复内容
4. 添加 Claude Code 生成标识
5. 包含所有相关文件的变更

## 注意事项

1. **配置文件**: 运行前请确保 `internal/config/settings/common.yml` 配置正确
2. **数据库连接**: 确保 MySQL 和 Redis 服务正常运行
3. **依赖管理**: 使用 Go Modules 管理依赖
4. **日志记录**: 所有操作都应记录适当的日志
5. **错误处理**: 统一使用 response 包处理错误响应
6. **代码规范**: 严格按照项目代码规范进行开发
7. **安全开发**: 遵循安全开发指南，使用 JWT 上下文
8. **敏感信息保护**: 所有 API 响应必须使用安全响应类型，绝不返回敏感信息
9. **性能优化**: 合理使用 Redis 缓存和批量操作
10. **监控调试**: 使用监控面板检查系统状态

## 生产环境部署

### 环境变量
可以通过环境变量覆盖配置文件中的设置：

```bash
export DATABASE_MYSQL_HOST=production-db
export DATABASE_REDIS_HOST=production-redis
export JWT_SECRET=your-production-secret
```

### 数据库初始化
确保在生产环境中执行数据库初始化脚本：

```bash
# 运行数据库迁移脚本
docker exec -i blog-mysql mysql -uroot -ppassword blog_db < scripts/init.sql
```

### 安全配置
1. **JWT 密钥**: 使用强密钥，定期更换
2. **数据库密码**: 使用强密码，限制访问权限
3. **Redis 密码**: 启用 Redis 密码认证
4. **HTTPS**: 生产环境必须使用 HTTPS
5. **CORS**: 限制允许的来源域名

### 性能监控
- 监控 Redis 内存使用情况
- 监控 MySQL 查询性能
- 监控应用响应时间
- 设置适当的告警阈值