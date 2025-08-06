package utils

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/golang-jwt/jwt/v5"
	"github.com/spf13/viper"
	"github.com/xudong7/go-blog-back/internal/db"
	"github.com/xudong7/go-blog-back/pkg/constants"
	"golang.org/x/crypto/bcrypt"
)

// 驗證用戶密碼
func ValidatePassword(userPassword, storedHash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(userPassword))
	return err == nil
}

// 獲取 JWT 密鑰
func GetJWTSecretKey() string {
	// 從配置文件或環境變量中獲取 JWT 密鑰
	secretKey := viper.GetString("jwt.secret")
	if secretKey == "" {
		// 如果沒有配置，則返回一個默認值或錯誤
		return "your-secret-key-here"
	}
	return secretKey
}

// 獲取 JWT 過期時間
func GetJWTExpiration() time.Duration {
	// 從配置文件中獲取 JWT 過期時間
	expiration := viper.GetDuration("jwt.expiration_hours")
	if expiration <= 0 {
		// 如果配置文件中沒有設置，默認為 24 小時
		expiration = 24 * time.Hour
	}
	return expiration
}

// 生成 JWT token
func GenerateJWTToken(userID int, email string, role int) (string, error) {
	secretKey := GetJWTSecretKey()
	if secretKey == "" {
		return "", errors.New("JWT secret key not configured")
	}

	claims := jwt.MapClaims{
		"user_id": userID,
		"email":   email,
		"role":    role,
		"exp":     time.Now().Add(GetJWTExpiration()).Unix(),
		"iat":     time.Now().Unix(),
	}

	// 使用 JWT 庫生成 token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secretKey))
}

// 驗證 JWT token
func ValidateJWTToken(tokenString string) (*jwt.Token, error) {
	secretKey := GetJWTSecretKey()

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(secretKey), nil
	})

	return token, err
}

// 檢查用戶是否已登出
func CheckUserNotLogout(tokenString, userID string) error {
	redisConn, err := db.GetRedisConn()
	if err != nil {
		return fmt.Errorf("failed to connect to Redis: %w", err)
	}

	ctx := context.Background()
	// redisKey := fmt.Sprintf("auth_token:%s", userID)
	redisKey := fmt.Sprintf(constants.REDIS_AUTH_TOKEN_PREFIX+"%s", userID)

	// 檢查 Redis 中是否存在用戶 token
	redisToken, err := redisConn.Get(ctx, redisKey).Result()
	if err != nil {
		if err == redis.Nil {
			return fmt.Errorf("user is not logged in")
		}
		return fmt.Errorf("failed to get user token from Redis: %w", err)
	}

	// 比較 Redis 中的 token 和傳入的 token
	if redisToken != tokenString {
		return fmt.Errorf("user is logged out or token mismatch")
	}

	return nil
}
