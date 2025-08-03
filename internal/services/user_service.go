package services

import (
	"context"
	"go-blog-back/internal/models"
	"go-blog-back/internal/repositories"
)

// UserService 用户服务实现
type UserService struct{}

// NewUserService 创建用户服务实例
func NewUserService() *UserService {
	return &UserService{}
}

// GetUserByID 根据ID获取用户信息
func (s *UserService) GetUserByID(ctx context.Context, id int) (*models.SafeUser, error) {
	user, err := repositories.GetUserByID(id)
	if err != nil {
		return nil, err
	}
	
	// 返回安全的用户响应
	safeUser := user.ToSafeUser()
	return &safeUser, nil
}