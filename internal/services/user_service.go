package services

import (
	"golang.org/x/crypto/bcrypt"

	"github.com/xudong7/go-blog-back/internal/models"
	"github.com/xudong7/go-blog-back/internal/repositories"
	"github.com/xudong7/go-blog-back/internal/utils"
)

type UserService struct {
	userRepository *repositories.UserRepository
}

func NewUserService(userRepository *repositories.UserRepository) *UserService {
	return &UserService{
		userRepository: userRepository,
	}
}

// 新建用戶
func (s *UserService) CreateUser(user *models.User) error {
	// 密碼加密 bcrypt
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user.Password = string(hashedPassword)

	return s.userRepository.CreateUser(user)
}

// 用戶登錄
func (s *UserService) LoginUser(email, password string) (*models.LoginUserResponse, error) {
	// 根據 email 獲取用戶信息
	user, err := s.userRepository.GetUserByEmail(email)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, nil // 用戶不存在
	}

	// 驗證密碼
	if !utils.ValidatePassword(password, user.Password) {
		return nil, nil // 密碼錯誤
	}

	// 生成 JWT token
	token, err := utils.GenerateJWTToken(user.ID, user.Email, user.Role)
	if err != nil {
		return nil, err
	}

	// 將 token 存入 Redis
	if err := s.userRepository.CacheUserToken(utils.IntToString(user.ID), token); err != nil {
		return nil, err
	}

	// 返回用戶信息和 token
	return &models.LoginUserResponse{
		Email: email,
		Token: token,
	}, nil
}

// 用戶登出
func (s *UserService) LogoutUser(userID string) error {
	// 清除 Redis 中的用戶 token
	return s.userRepository.UncacheUserToken(userID)
}

// 獲取用戶信息
func (s *UserService) GetUser(id string) (*models.User, error) {
	return s.userRepository.GetUserByID(id)
}
