package services

import (
	"go-blog-back/internal/models"
	"go-blog-back/internal/repositories"
)

// 根据ID获取用户信息
func GetUserByID(id int) (*models.SafeUser, error) {
	user, err := repositories.GetUserByID(id)
	if err != nil {
		return nil, err
	}
	
	// 返回安全的用户响应
	safeUser := user.ToSafeUser()
	return &safeUser, nil
}
