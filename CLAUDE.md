# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Development Commands

### Build and Run
- `make build` - Build the Go application (cleans, tidies modules, builds to `bin/app`)
- `make run` - Build and run the application
- `make dev` - Run with hot reload using Air (requires `.air.toml` config)
- `make clean` - Remove build artifacts, dependencies, and cache

### Docker Commands
- `make docker-up` - Start MySQL, Redis, phpMyAdmin, and Redis Insight containers via Docker Compose
- `make docker-down` - Stop and remove Docker containers

## Architecture Overview

Production-ready Go blog backend with clean architecture, security measures, and performance optimizations.

### Key Patterns

1. **Database Connections**: 
   - MySQL: `internal/db.GetMysqlConn()` → `*gorm.DB`
   - Redis: `internal/db.GetRedisConn()` → `*redis.Client`
   - Elasticsearch: `internal/db.GetElasticsearchConn()` → `*es.Client`

2. **Layer Architecture**:
   - **Models** (`internal/models/`): Data structures with GORM tags
   - **Repositories** (`internal/repositories/`): Data access layer
   - **Services** (`internal/services/`): Business logic with singleton pattern
   - **Handlers** (`internal/handlers/`): HTTP request handlers with JWT context
   - **Routes** (`internal/routes/`): Route definitions with middleware

3. **Service Container Pattern** (`internal/services/interfaces.go`):
   - **Singleton Services**: All services use singleton pattern with `sync.Once`
   - **Service Container**: `Services` struct manages all service instances
   - **Dependency Injection**: Services are created once and reused throughout the application
   - **Service Access**: Use `GetServices()` or individual getters like `GetBlogService()`

4. **Configuration**: YAML in `internal/config/settings/common.yml` with Viper and environment variable support

### Core Features

1. **Security Response Types** (`internal/models/responses.go`):
   - `SafeUser`: Excludes password and email fields
   - `SafeBlog`: Contains only safe author information
   - Automatic conversion via `ToSafeUser()`, `ToSafeBlog()` methods

2. **Redis Systems**:
   - **View Counting**: `blog:view:{blog_id}` pattern, 5-minute auto-sync to MySQL
   - **Email Verification**: `verify:{username}:{email}` pattern, 5-minute TTL
   - **Fallback**: Graceful degradation to MySQL when Redis unavailable

3. **Elasticsearch Search**:
   - Full-text search with IK Chinese tokenizer
   - Automatic blog data synchronization
   - Graceful degradation when unavailable
   - Manual sync via admin APIs
   - **Search Service** (`internal/services/search/`): Dedicated search service with index management

4. **Service Organization**:
   - **Core Services**: `AuthService`, `BlogService`, `UserService`, `CounterService`, `SyncService`
   - **Search Module**: `SearchService` with `BlogIndexManager` for Elasticsearch operations
   - **Inter-Service Communication**: Services communicate through well-defined interfaces
   - **Request/Response Types**: All service request/response types defined in `interfaces.go`

5. **Middleware Stack**:
   - JWT authentication (Required, Optional, Admin-only)
   - CORS handling
   - Gzip compression (60-80% bandwidth reduction)

### API Endpoints

**Authentication**:
- `POST /api/v1/auth/register` - User registration with email verification
- `POST /api/v1/auth/verify` - Email verification code validation
- `POST /api/v1/auth/login` - User login with JWT
- `POST /api/v1/auth/logout` - User logout

**Blogs**:
- `POST /api/v1/blogs` - Create blog (requires auth)
- `GET /api/v1/blogs` - List blogs with pagination
- `GET /api/v1/blogs/:id` - Get blog by ID
- `PUT /api/v1/blogs/:id` - Update blog (requires auth)
- `DELETE /api/v1/blogs/:id` - Delete blog (requires auth)
- `POST /api/v1/blogs/sync-view-counts` - Manual view count sync

**Users**:
- `GET /api/v1/users/profile` - Get user profile (requires auth)

**Search**:
- `GET /api/v1/search/blogs` - Full-text search
- `POST /api/v1/search/sync-all` - Sync all blogs to Elasticsearch
- `POST /api/v1/search/sync-recent` - Sync recent blogs

**System**:
- `GET /api/v1/ping` - Health check

### Database Schema

**User Model**:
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

**Blog Model**:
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

### Environment Setup

**Docker Services**:
- MySQL: `blog_db` database, root/password
- Redis: Port 6379, no password
- Elasticsearch: Port 9200
- phpMyAdmin: http://localhost:8081
- Redis Insight: http://localhost:5540

**Application**: Runs on port 8080 with hot reload via `make dev`

**Development Pattern**: Models → Repositories → Services → Handlers → Routes

**Service Usage Pattern**:
```go
// Get service instance
blogService := services.GetBlogService()

// Use service methods
blog, err := blogService.GetBlogByID(ctx, id)
```

## Security Guidelines

### JWT Authentication
- **Token Generation**: 24-hour expiration with HS256 signing
- **Context Usage**: Always use `ctx.Get("user_id")` instead of request parameters
- **Security Pattern**: 
  ```go
  userID, exists := ctx.Get("user_id")
  if !exists {
      response.Unauthorized(ctx)
      return
  }
  authorID := int(userID.(float64))
  ```

### Critical Security Rules
1. **Use JWT Context**: Never trust request parameters for user identification
2. **Safe Response Types**: Always return `SafeUser`/`SafeBlog` instead of raw models
3. **Input Validation**: Use Gin binding tags and sanitize all inputs
4. **Password Security**: bcrypt hashing with strong password requirements

### Authentication Middleware
- `AuthMiddleware()`: Required authentication
- `OptionalAuthMiddleware()`: Optional for public endpoints
- `AdminOnlyMiddleware()`: Admin-only access (role = 1)

## Code Standards

### Language Requirements
- **Code Comments**: Chinese only
- **Log Messages**: English only
- **Variable Names**: English only

### API Documentation Format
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

## Performance Guidelines

### Redis Integration
- Use `services.GetCounterService()` for blog view counting
- Implement MySQL fallback for Redis errors
- Use batch operations with Redis pipeline
- Follow key naming patterns: `blog:view:{id}`, `verify:{username}:{email}`
- **Counter Service**: Provides view counting with Redis caching and MySQL persistence

### Elasticsearch Integration
- Use `services.GetSearchService()` for search operations
- Implement graceful degradation when ES is unavailable
- Automatic data synchronization on blog CRUD operations
- **Search Service Features**: Full-text search, index management, batch synchronization

### Response Optimization
- Gzip compression enabled by default
- Consistent JSON response format
- Proper HTTP status codes and error handling

## Git Commit Guidelines

### Format
```
<type>(<scope>): <subject>

<body>

<footer>
```

### Types
- **feat**: New feature
- **fix**: Bug fix
- **docs**: Documentation changes
- **style**: Code formatting
- **refactor**: Code refactoring
- **test**: Test-related changes
- **chore**: Build process changes
- **security**: Security improvements

### Security Commit Example
```
security(blog): fix user ID manipulation in blog creation

- Remove author_id from BlogCreateRequest to prevent ID spoofing
- Update CreateBlog to use JWT user ID from context
- Add proper error handling for JWT context extraction
```

## Key Dependencies

- **Gin**: Web framework
- **GORM**: MySQL ORM
- **go-redis**: Redis client
- **go-elasticsearch**: Elasticsearch client
- **JWT**: Authentication tokens
- **Viper**: Configuration management
- **Zap**: Structured logging
- **bcrypt**: Password hashing
- **gomail**: Email sending