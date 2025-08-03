package services

import (
	"context"
	"errors"
	"fmt"
	"go-blog-back/internal/db"
	"go-blog-back/internal/models"
	"go-blog-back/internal/repositories"
	"math/rand/v2"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/redis/go-redis/v9"
	"github.com/spf13/viper"
	"golang.org/x/crypto/bcrypt"
	"gopkg.in/gomail.v2"
)

// AuthService 认证服务实现
type AuthService struct {
	redisClient *redis.Client
	config      *viper.Viper
}

// NewAuthService 创建认证服务实例
func NewAuthService() *AuthService {
	return &AuthService{
		redisClient: db.GetRedisConn(),
		config:      viper.GetViper(),
	}
}

// getJWTSecret 从配置中获取JWT密钥
func (s *AuthService) getJWTSecret() []byte {
	secret := s.config.GetString("jwt.secret")
	if secret == "" {
		// 如果未配置，回退到默认密钥
		return []byte("your-secret-key-change-in-production")
	}
	return []byte(secret)
}

// RegisterUser 通过发送验证码注册新用户
func (s *AuthService) RegisterUser(ctx context.Context, req *RegisterRequest) (map[string]string, error) {
	// 检查用户是否已存在
	exists, err := repositories.CheckUserExists(req.Username, req.Email)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New("username or email already exists")
	}

	// 生成6位验证码
	code := s.generateVerificationCode()

	// 在Redis中存储验证码，设置过期时间（5分钟）
	redisKey := fmt.Sprintf("verify:%s:%s", req.Username, req.Email)
	expiration := time.Duration(s.config.GetInt("email.verification_code.expire_minutes")) * time.Minute
	if expiration == 0 {
		expiration = 5 * time.Minute // 默认5分钟
	}

	// 存储用户注册数据和验证码
	userData := map[string]interface{}{
		"username": req.Username,
		"email":    req.Email,
		"password": req.Password,
		"code":     code,
	}

	// 以哈希形式在Redis中存储数据
	err = s.redisClient.HSet(ctx, redisKey, userData).Err()
	if err != nil {
		return nil, err
	}

	// 为整个哈希设置过期时间
	err = s.redisClient.Expire(ctx, redisKey, expiration).Err()
	if err != nil {
		return nil, err
	}

	// 发送验证邮件
	err = s.sendVerificationEmail(req.Email, req.Username, code)
	if err != nil {
		return nil, fmt.Errorf("failed to send verification email: %v", err)
	}

	return map[string]string{
		"message": "Verification code sent to your email",
		"email":   req.Email,
	}, nil
}

// LoginUser 认证用户并返回JWT令牌
func (s *AuthService) LoginUser(ctx context.Context, req *LoginRequest) (*AuthResponse, error) {
	// 通过用户名查找用户
	user, err := repositories.GetUserByUsername(req.Username)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	// 检查用户是否活跃
	if user.Status != 1 {
		return nil, errors.New("account is not active")
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, errors.New("invalid credentials")
	}

	// 生成JWT令牌
	token, err := s.generateJWTToken(user)
	if err != nil {
		return nil, err
	}

	return &AuthResponse{
		Token: token,
		User:  user.ToSafeUser(),
	}, nil
}

// generateJWTToken 为用户生成JWT令牌
func (s *AuthService) generateJWTToken(user *models.User) (string, error) {
	claims := jwt.MapClaims{
		"user_id":  user.ID,
		"username": user.Username,
		"email":    user.Email,
		"role":     user.Role,
		"status":   user.Status,
		"exp":      time.Now().Add(s.getJWTExpiration()).Unix(),
		"iat":      time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.getJWTSecret())
}

func (s *AuthService) getJWTExpiration() time.Duration {
	expiration := s.config.GetInt("jwt.expiration_hours")
	if expiration <= 0 {
		return 24 * time.Hour // 默认24小时
	}
	return time.Duration(expiration) * time.Hour
}

// ValidateToken 验证JWT令牌并返回声明
func (s *AuthService) ValidateToken(tokenString string) (map[string]interface{}, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return s.getJWTSecret(), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("invalid token")
}

// VerifyEmail 验证邮箱并创建用户账户
func (s *AuthService) VerifyEmail(ctx context.Context, req *VerifyEmailRequest) (*AuthResponse, error) {
	// 从Redis获取验证数据
	redisKey := fmt.Sprintf("verify:%s:%s", req.Username, req.Email)
	verificationData, err := s.redisClient.HGetAll(ctx, redisKey).Result()
	if err != nil {
		return nil, errors.New("verification session expired or invalid")
	}

	// 检查验证数据是否存在
	if len(verificationData) == 0 {
		return nil, errors.New("verification session expired or invalid")
	}

	// 验证码
	storedCode := verificationData["code"]
	if storedCode != req.Code {
		return nil, errors.New("invalid verification code")
	}

	// 检查用户是否已存在（双重检查）
	exists, err := repositories.CheckUserExists(req.Username, req.Email)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New("username or email already exists")
	}

	// 哈希密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// 创建用户
	user := &models.User{
		Username: req.Username,
		Email:    req.Email,
		Password: string(hashedPassword),
		Status:   1, // 默认活跃
		Role:     0, // 普通用户
	}

	if err := repositories.CreateUser(user); err != nil {
		return nil, err
	}

	// 从Redis删除验证数据
	s.redisClient.Del(ctx, redisKey)

	// 生成JWT令牌
	token, err := s.generateJWTToken(user)
	if err != nil {
		return nil, err
	}

	return &AuthResponse{
		Token: token,
		User:  user.ToSafeUser(),
	}, nil
}

// generateVerificationCode 生成6位验证码
func (s *AuthService) generateVerificationCode() string {
	code := rand.IntN(900000) + 100000 // 100000 to 999999
	return strconv.Itoa(code)
}

// sendVerificationEmail 向用户发送验证邮件
func (s *AuthService) sendVerificationEmail(email, username, code string) error {
	smtpHost := s.config.GetString("email.smtp.host")
	smtpPort := s.config.GetInt("email.smtp.port")
	smtpUsername := s.config.GetString("email.smtp.username")
	smtpPassword := s.config.GetString("email.smtp.password")
	fromEmail := s.config.GetString("email.from")

	if smtpHost == "" || smtpUsername == "" || smtpPassword == "" {
		return errors.New("email configuration is not complete")
	}

	m := gomail.NewMessage()
	m.SetHeader("From", fromEmail)
	m.SetHeader("To", email)
	m.SetHeader("Subject", "Verify your email address")

	body := fmt.Sprintf(`
Hello %s,

Thank you for registering! Please use the following verification code to complete your registration:

Verification Code: %s

This code will expire in 5 minutes.

If you did not request this verification, please ignore this email.

Best regards,
Blog Team
`, username, code)

	m.SetBody("text/plain", body)

	d := gomail.NewDialer(smtpHost, smtpPort, smtpUsername, smtpPassword)
	d.TLSConfig = nil // 使用STARTTLS

	return d.DialAndSend(m)
}