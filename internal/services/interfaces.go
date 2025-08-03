package services

import (
	"go-blog-back/internal/models"
	"go-blog-back/internal/services/search"
	"sync"
)

// RegisterRequest 表示用户注册请求
type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=20"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

// LoginRequest 表示用户登录请求
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// VerifyEmailRequest 表示邮箱验证请求
type VerifyEmailRequest struct {
	Username string `json:"username" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	Code     string `json:"code" binding:"required,len=6"`
}

// AuthResponse 表示认证响应
type AuthResponse struct {
	Token string          `json:"token"`
	User  models.SafeUser `json:"user"`
}

// BlogCreateRequest 创建博客请求
type BlogCreateRequest struct {
	Title   string `json:"title" binding:"required,min=1,max=255"`
	Content string `json:"content" binding:"required,min=1"`
	Summary string `json:"summary"`
	Status  int    `json:"status" binding:"omitempty,oneof=0 1 2"`
}

// BlogUpdateRequest 更新博客请求
type BlogUpdateRequest struct {
	Title   string `json:"title" binding:"omitempty,min=1,max=255"`
	Content string `json:"content" binding:"omitempty,min=1"`
	Summary string `json:"summary"`
	Status  int    `json:"status" binding:"omitempty,oneof=0 1 2"`
}

// BlogListResponse 博客列表响应
type BlogListResponse struct {
	Blogs []models.SafeBlog `json:"blogs"`
	Total int64             `json:"total"`
	Page  int               `json:"page"`
	Limit int               `json:"limit"`
}

// Services 服务容器
type Services struct {
	Auth    *AuthService
	Blog    *BlogService
	User    *UserService
	Counter *CounterService
	Sync    *SyncService
	Search  *search.SearchService
}

// NewServices 创建服务容器
func NewServices() *Services {
	return &Services{
		Auth:    NewAuthService(),
		Blog:    NewBlogService(),
		User:    NewUserService(),
		Counter: NewCounterService(),
		Sync:    NewSyncService(),
		Search:  search.GetSearchService(),
	}
}

// GetServices 获取全局服务实例
var (
	globalServices *Services
	once           sync.Once
)

// GetServices 获取服务实例
func GetServices() *Services {
	once.Do(func() {
		globalServices = NewServices()
	})
	return globalServices
}

// GetAuthService 获取认证服务
func GetAuthService() *AuthService {
	return GetServices().Auth
}

// GetBlogService 获取博客服务
func GetBlogService() *BlogService {
	return GetServices().Blog
}

// GetUserService 获取用户服务
func GetUserService() *UserService {
	return GetServices().User
}

// GetCounterService 获取计数服务
func GetCounterService() *CounterService {
	return GetServices().Counter
}

// GetSyncService 获取同步服务
func GetSyncService() *SyncService {
	return GetServices().Sync
}

// GetSearchService 获取搜索服务
func GetSearchService() *search.SearchService {
	return GetServices().Search
}
