package services

import (
	"context"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/xudong7/go-blog-back/internal/utils"
	"github.com/xudong7/go-blog-back/pkg/constants"
)

type EmailService struct {
	Rdb *redis.Client
}

func NewEmailService(rdb *redis.Client) *EmailService {
	return &EmailService{
		Rdb: rdb,
	}
}

// 發送驗證郵件
func (s *EmailService) SendVerificationEmail(email string) error {
	// 生成 token 並存入 Redis
	verificationCode, err := utils.GenerateVerificationCode()
	if err != nil {
		return err
	}

	// 將 token 存入 Redis
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 臨時存儲郵件驗證碼到 Redis
	// redisKey := fmt.Sprintf("verification_code:%s", email)
	redisKey := fmt.Sprintf(constants.REDIS_VERIFICATION_CODE_PREFIX+"%s", email)
	err = s.Rdb.Set(ctx, redisKey, verificationCode, utils.GetVerificationCodeExpiration()).Err()
	if err != nil {
		return err
	}

	// 發送驗證郵件
	err = utils.SendEmail(email,
		constants.VERIFICATION_EMAIL_SUBJECT,
		fmt.Sprintf(constants.VERIFICATION_EMAIL_BODY, verificationCode))
	if err != nil {
		return err
	}

	return nil
}

// 驗證郵件
func (s *EmailService) VerifyEmail(email, password, code string) error {
	// 從 Redis 獲取驗證碼
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 從 Redis 獲取驗證碼
	// redisKey := fmt.Sprintf("verification_code:%s", email)
	redisKey := fmt.Sprintf(constants.REDIS_VERIFICATION_CODE_PREFIX+"%s", email)
	storedCode, err := s.Rdb.Get(ctx, redisKey).Result()
	if err == redis.Nil {
		return fmt.Errorf("verification code expired or does not exist")
	} else if err != nil {
		return err
	}

	// 比較驗證碼
	if storedCode != code {
		return fmt.Errorf("invalid verification code")
	}

	// 如果驗證碼正確，刪除 Redis 中的驗證碼
	err = s.Rdb.Del(ctx, redisKey).Err()
	if err != nil {
		return err
	}

	return nil
}
