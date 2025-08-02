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

### Go Module Commands
- `go mod tidy` - Clean up dependencies
- `go build -o bin/app ./cmd/main.go` - Direct build command

## Architecture Overview

This is a production-ready Go blog backend following clean architecture principles with comprehensive security measures, performance optimizations, and scalable design patterns.

### Key Architectural Patterns

1. **Database Connection Management**: 
   - MySQL connections are obtained via `internal/db.GetMysqlConn()` (returns `*gorm.DB`)
   - Redis connections are obtained via `internal/db.GetRedisConn()` (returns `*redis.Client`)
   - Both are initialized in `config.Init()` during application startup

2. **Layer Architecture**:
   - **Models** (`internal/models/`): Data structures with GORM tags and proper relationships
   - **Repositories** (`internal/repositories/`): Data access layer using `db.GetMysqlConn()`
   - **Services** (`internal/services/`): Business logic layer with Redis integration
   - **Handlers** (`internal/handlers/`): HTTP request handlers with JWT context usage
   - **Routes** (`internal/routes/`): Route definitions grouped by API version and middleware

3. **Configuration**:
   - YAML configuration in `internal/config/settings/common.yml`
   - Viper handles configuration loading with environment variable support
   - Database credentials, Redis settings, JWT secret, and email configuration are configured here
   - Key sections: `database`, `email`, `jwt`

4. **Response Handling**:
   - Standardized responses via `pkg/response` package
   - Consistent JSON response format with code, message, and data fields
   - Helper functions for common HTTP status codes
   - **Sensitive Data Protection**: API responses exclude sensitive user information (password, email) using safe response types

5. **Security Response Types**:
   - **SafeUser**: Secure user response type that excludes `password` and `email` fields
   - **SafeBlog**: Secure blog response type that includes only safe author information
   - **Conversion Methods**: `ToSafeUser()`, `ToSafeBlog()`, `ToSafeUserSlice()`, `ToSafeBlogSlice()`
   - **Location**: `internal/models/responses.go`

6. **Redis Caching and Counting System**:
   - **Blog View Counting**: Uses Redis to cache blog view counts for high performance
   - **Key Pattern**: `blog:view:{blog_id}` for storing individual blog view counts
   - **Automatic Sync**: Background service syncs Redis counts to MySQL every 5 minutes
   - **Fallback Mechanism**: Automatic fallback to MySQL if Redis is unavailable
   - **Batch Operations**: Uses Redis pipeline for efficient batch operations
   - **Cache Expiration**: 7-day TTL to prevent memory leaks
   - **Manual Sync**: Available via `POST /api/v1/blogs/sync-view-counts`

7. **Email Verification System**:
   - **Key Pattern**: `verify:{username}:{email}` for verification codes
   - **Expiration**: 5-minute TTL for verification codes
   - **Automatic Cleanup**: Redis key deletion after successful verification

8. **Middleware System**:
   - **JWT Authentication**: Three-tier authentication middleware (Required, Optional, Admin-only)
   - **CORS Middleware**: Handles cross-origin requests with proper headers
   - **Gzip Compression**: Automatically compresses response data for supported clients
   - **Client Detection**: Checks `Accept-Encoding` header to determine if client supports gzip
   - **Transparent Integration**: Middleware works transparently without affecting business logic
   - **Performance Optimization**: Reduces bandwidth usage by 60-80% for compressible content

### Complete API Endpoints

#### Authentication Endpoints
- **POST** `/api/v1/auth/register` - User registration with email verification
- **POST** `/api/v1/auth/verify` - Email verification code validation
- **POST** `/api/v1/auth/login` - User login with JWT token generation
- **POST** `/api/v1/auth/logout` - User logout (placeholder for token blacklisting)

#### Blog Endpoints
- **POST** `/api/v1/blogs` - Create blog (requires authentication, uses JWT user ID)
- **GET** `/api/v1/blogs` - Get blog list with pagination (optional authentication)
- **GET** `/api/v1/blogs/:id` - Get blog by ID (optional authentication)
- **PUT** `/api/v1/blogs/:id` - Update blog (requires authentication)
- **DELETE** `/api/v1/blogs/:id` - Delete blog (requires authentication)
- **POST** `/api/v1/blogs/sync-view-counts` - Manual view count sync (requires authentication)

#### Author Endpoints
- **GET** `/api/v1/authors/:author_id/blogs` - Get blogs by author (optional authentication)

#### User Endpoints
- **GET** `/api/v1/users/profile` - Get user profile (requires authentication, uses JWT user ID)

#### System Endpoints
- **GET** `/api/v1/ping` - Health check endpoint

### Database Schema

#### User Model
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

#### Blog Model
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

### Project Structure Notes

- **`cmd/main.go`**: Application entry point, initializes config, starts Gin server and background sync services
- **`internal/`**: Private application code not exposed outside the module
  - **`services/`**: Business logic including Redis counter service, sync service, and auth service
  - **`handlers/`**: HTTP request handlers with Redis and JWT integration
  - **`repositories/`**: Data access layer with GORM operations
  - **`models/`**: Data structures with GORM tags and relationships
  - **`routes/`**: Route definitions grouped by API version with middleware
  - **`middlewares/`**: HTTP middleware including JWT auth, CORS, and gzip compression
  - **`db/`**: Database connection management for MySQL and Redis
  - **`config/`**: Configuration management with Viper
- **`pkg/`**: Public packages that could be reused across projects
  - **`response/`**: Standardized HTTP response handling
  - **`logger/`**: Structured logging with Zap
  - **`constants/`**: Application constants
- **`docs/`**: Documentation including development guide
- **`scripts/`**: Database initialization scripts (mounted in Docker container)

### Database Setup

The application expects:
- **MySQL**: Database `blog_db` with user `root`/`password` (configurable)
- **Redis**: Default port 6379, no password (configurable)

Docker Compose sets up both services with persistent volumes and monitoring panels:
- **phpMyAdmin**: http://localhost:8081 - MySQL management interface
- **Redis Insight**: http://localhost:5540 - Redis management interface

### Development Environment

- **Port**: Application runs on port 8080
- **Hot Reload**: Use `make dev` for development with automatic restart
- **Dependencies**: Managed via Go Modules in `go.mod`
- **Logging**: Uses Zap logger configured in `pkg/logger`

### Key Dependencies

- **Gin**: Web framework
- **GORM**: ORM for MySQL
- **go-redis**: Redis client
- **JWT**: Authentication using JWT tokens
- **Viper**: Configuration management
- **Zap**: Structured logging
- **bcrypt**: Password hashing
- **gomail**: Email sending
- **phpMyAdmin**: MySQL database management interface
- **Redis Insight**: Redis database management interface

When adding new features, follow the established pattern: Models → Repositories → Services → Handlers → Routes.

## Security Guidelines

### JWT Authentication Security

1. **Token Generation**: 24-hour expiration with comprehensive user claims
2. **Token Validation**: HS256 signing method with configurable secret
3. **Context Usage**: Always extract user information from JWT context using `ctx.Get("user_id")`
4. **Security Fixes**: Recent updates prevent user ID manipulation in CreateBlog and GetUserProfile

### Critical Security Patterns

**For User-Specific Operations**:
```go
// Always use JWT context instead of request parameters
userID, exists := ctx.Get("user_id")
if !exists {
    response.Unauthorized(ctx)
    return
}

// Convert from float64 to int
id, ok := userID.(float64)
if !ok {
    response.InternalServerError(ctx)
    return
}

authorID := int(id)
```

**Secure API Design**:
- CreateBlog: Uses JWT user ID instead of request body author_id
- GetUserProfile: Uses JWT user ID instead of path parameter
- All authenticated endpoints use proper middleware stack

### Authentication Middleware Types

1. **AuthMiddleware()**: Required authentication for protected endpoints
2. **OptionalAuthMiddleware()**: Optional authentication for public endpoints
3. **AdminOnlyMiddleware()**: Admin-only access (role = 1)

### Password Security

- **Hashing**: bcrypt with default cost for password storage
- **Validation**: Strong password requirements in registration
- **Email Verification**: 6-digit code with 5-minute expiration prevents fake accounts

### Sensitive Data Protection

- **Safe Response Types**: All API responses use `SafeUser` and `SafeBlog` types that exclude sensitive information
- **Excluded Fields**: User responses never include `password` or `email` fields
- **Model Preservation**: Original `User` and `Blog` models remain unchanged for database operations
- **Selective Assignment**: Conversion methods selectively assign only safe fields to response types
- **Automatic Conversion**: Service layer methods automatically convert models to safe response types

**Security Implementation**:
```go
// Service layer automatically returns safe types
func GetUserByID(id int) (*models.SafeUser, error) {
    user, err := repositories.GetUserByID(id)
    if err != nil {
        return nil, err
    }
    safeUser := user.ToSafeUser()
    return &safeUser, nil
}
```

**Safe User Response Structure**:
```json
{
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
```

## Code Standards

### Language Requirements
- **Code Comments**: All code comments must be written in Chinese
- **Log Messages**: All log messages must be written in English
- **Variable Names**: Use English for variable and function names

### API Documentation Format
For handler functions, use the following comment format:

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

**Example:**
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

### Redis Integration Guidelines

When working with Redis in this project:

1. **Use the Redis Counter Service**: For blog view counting, use `IncrementBlogViewCount()` and `GetBlogViewCount()` from `redis_counter_service.go`

2. **Batch Operations**: Use `GetBlogViewCountsBatch()` for efficient batch retrieval of view counts

3. **Error Handling**: Always handle Redis errors gracefully with MySQL fallback

4. **Data Consistency**: The background sync service handles automatic synchronization between Redis and MySQL

5. **Key Naming**: Follow the established key pattern `blog:view:{blog_id}` for consistency

6. **Email Verification**: Use `verify:{username}:{email}` pattern for verification codes

### Gzip Middleware Guidelines

When working with gzip compression in this project:

1. **Automatic Registration**: Gzip middleware is automatically registered in `main.go`
2. **Client Compatibility**: Middleware automatically detects client support via `Accept-Encoding` header
3. **Response Headers**: Automatically sets `Content-Encoding: gzip` and `Vary: Accept-Encoding` headers
4. **Interface Compatibility**: Implements `http.Flusher` and `http.Hijacker` interfaces for WebSocket and streaming support
5. **Performance**: Reduces bandwidth usage by 60-80% for text-based responses
6. **Transparent Usage**: No changes required in existing handlers or routes

## Performance Optimization Guidelines

### Redis Caching Strategy
- **Blog View Counts**: Cache in Redis for high-performance read operations
- **Batch Operations**: Use pipeline operations for multiple key access
- **Background Sync**: Automatic sync prevents data loss while maintaining performance
- **Fallback Mechanism**: Graceful degradation to MySQL when Redis is unavailable

### Database Optimization
- **Indexing**: Proper indexes on frequently queried fields (title, author_id, status)
- **Connection Pooling**: Efficient connection management for both MySQL and Redis
- **Pagination**: Limit-based pagination for large datasets

### Response Optimization
- **Gzip Compression**: Reduces bandwidth usage significantly
- **Structured Responses**: Consistent JSON format for better client-side handling
- **Error Handling**: Proper HTTP status codes and error messages

## Git Commit Guidelines

### Commit Message Format
When generating commit messages, follow this format:

```
<type>(<scope>): <subject>

<body>

<footer>
```

### Type Categories
- **feat**: New feature
- **fix**: Bug fix
- **docs**: Documentation changes
- **style**: Code formatting (no functional changes)
- **refactor**: Code refactoring
- **test**: Test-related changes
- **chore**: Build process or auxiliary tool changes
- **security**: Security improvements and fixes

### Commit Message Requirements
When asked to generate commit information:
1. Use appropriate type for the change
2. Provide clear description of main changes
3. List specific features or fixes implemented
4. Include Claude Code generation标识
5. Cover all relevant file changes
6. Follow conventional commit format

### Example Format
```
feat(auth): implement user registration and login

- Add user registration with email verification
- Implement JWT authentication
- Add login and logout functionality
- Integrate email verification code sending
```

### Security Commit Example
```
security(blog): fix user ID manipulation in blog creation

- Remove author_id from BlogCreateRequest to prevent ID spoofing
- Update CreateBlog to use JWT user ID from context
- Update GetUserProfile to use JWT user ID instead of path parameter
- Add proper error handling for JWT context extraction
```

## Development Best Practices

### Error Handling
- Always handle Redis errors with MySQL fallback
- Use proper HTTP status codes for different error types
- Log errors in English with proper context
- Provide user-friendly error messages in Chinese

### Input Validation
- Use Gin's binding tags for request validation
- Validate JWT context before processing requests
- Sanitize user inputs to prevent injection attacks
- Use proper type conversions for JWT claims

### Database Operations
- Use GORM for type-safe database operations
- Implement proper error handling for database queries
- Use transactions for multi-step operations
- Optimize queries with proper indexing

### Sensitive Data Handling
- **Always use SafeUser for API responses**: Never return raw User models
- **Service layer conversion**: Convert models to safe types in service methods
- **Repository layer isolation**: Keep repositories working with full models
- **Consistent security**: Apply the same pattern to all user-related data
- **Testing security**: Verify that sensitive fields are never exposed in API responses

### Testing
- Test both success and error scenarios
- Mock external dependencies (Redis, database)
- Test middleware functionality
- Include integration tests for API endpoints
- **Security testing**: Verify that sensitive data is not leaked in responses