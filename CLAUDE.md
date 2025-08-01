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

This is a Go blog backend following a clean architecture pattern with clear separation of concerns.

### Key Architectural Patterns

1. **Database Connection Management**: 
   - MySQL connections are obtained via `internal/db.GetMysqlConn()` (returns `*gorm.DB`)
   - Redis connections are obtained via `internal/db.GetRedisConn()` (returns `*redis.Client`)
   - Both are initialized in `config.Init()` during application startup

2. **Layer Architecture**:
   - **Models** (`internal/models/`): Data structures with GORM tags
   - **Repositories** (`internal/repositories/`): Data access layer using `db.GetMysqlConn()`
   - **Services** (`internal/services/`): Business logic layer
   - **Handlers** (`internal/handlers/`): HTTP request handlers
   - **Routes** (`internal/routes/`): Route definitions grouped by API version

3. **Configuration**:
   - YAML configuration in `internal/config/settings/common.yml`
   - Viper handles configuration loading
   - Database credentials, Redis settings, JWT secret, and email configuration are configured here
   - Key sections: `database`, `email`, `jwt`

4. **Response Handling**:
   - Standardized responses via `pkg/response` package
   - Consistent JSON response format with code, message, and data fields
   - Helper functions for common HTTP status codes

### Project Structure Notes

- **`cmd/main.go`**: Application entry point, initializes config and starts Gin server
- **`internal/`**: Private application code not exposed outside the module
- **`pkg/`**: Public packages that could be reused across projects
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
- **phpMyAdmin**: MySQL database management interface
- **Redis Insight**: Redis database management interface

When adding new features, follow the established pattern: Models → Repositories → Services → Handlers → Routes.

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