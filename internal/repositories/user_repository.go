package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/xudong7/go-blog-back/internal/models"
	"github.com/xudong7/go-blog-back/internal/utils"
	"github.com/xudong7/go-blog-back/pkg/constants"
	"gorm.io/gorm"
)

type UserRepository struct {
	Db  *gorm.DB
	Rdb *redis.Client
}

func NewUserRepository(db *gorm.DB, rdb *redis.Client) *UserRepository {
	return &UserRepository{
		Db:  db,
		Rdb: rdb,
	}
}

// 根據 ID 獲取用戶信息
func (r *UserRepository) GetUserByID(id string) (*models.User, error) {
	var user models.User
	if err := r.Db.Where("id = ?", id).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil // User not found
		}
		return nil, err // Other error
	}
	return &user, nil
}

// 根據 email 獲取用戶信息
func (r *UserRepository) GetUserByEmail(email string) (*models.User, error) {
	var user models.User
	if err := r.Db.Where("email = ?", email).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil // User not found
		}
		return nil, err // Other error
	}
	return &user, nil
}

// 將用戶 token 存入 Redis
func (r *UserRepository) CacheUserToken(userID string, token string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 使用 Redis 存儲用戶 token
	// redisKey := fmt.Sprintf("auth_token:%s", userID)
	redisKey := fmt.Sprintf(constants.REDIS_AUTH_TOKEN_PREFIX+"%s", userID)
	expiration := utils.GetJWTExpiration()
	err := r.Rdb.Set(ctx, redisKey, token, expiration).Err()
	if err != nil {
		return err
	}

	return nil
}

// 從 Redis 中刪除用戶 token
func (r *UserRepository) UncacheUserToken(userID string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 使用 Redis 刪除用戶 token
	// redisKey := fmt.Sprintf("auth_token:%s", userID)
	redisKey := fmt.Sprintf(constants.REDIS_AUTH_TOKEN_PREFIX+"%s", userID)
	err := r.Rdb.Del(ctx, redisKey).Err()
	if err != nil {
		return err
	}

	return nil
}

// 創建新用戶
func (r *UserRepository) CreateUser(user *models.User) error {
	return r.Db.Create(user).Error
}
