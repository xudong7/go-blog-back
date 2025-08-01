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
	"github.com/spf13/viper"
	"golang.org/x/crypto/bcrypt"
	"gopkg.in/gomail.v2"
)

// getJWTSecret returns JWT secret from configuration
func getJWTSecret() []byte {
	secret := viper.GetString("jwt.secret")
	if secret == "" {
		// Fallback to default secret if not configured
		return []byte("your-secret-key-change-in-production")
	}
	return []byte(secret)
}

// RegisterRequest represents user registration request
type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=20"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

// LoginRequest represents user login request
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// VerifyEmailRequest represents email verification request
type VerifyEmailRequest struct {
	Username string `json:"username" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	Code     string `json:"code" binding:"required,len=6"`
}

// AuthResponse represents authentication response
type AuthResponse struct {
	Token string       `json:"token"`
	User  *models.User `json:"user"`
}

// RegisterUser registers a new user by sending verification code
func RegisterUser(req *RegisterRequest) (map[string]string, error) {
	// Check if user already exists
	exists, err := repositories.CheckUserExists(req.Username, req.Email)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New("username or email already exists")
	}

	// Generate 6-digit verification code
	code := generateVerificationCode()

	// Store verification code in Redis with expiration (5 minutes)
	redisKey := fmt.Sprintf("verify:%s:%s", req.Username, req.Email)
	expiration := time.Duration(viper.GetInt("email.verification_code.expire_minutes")) * time.Minute
	if expiration == 0 {
		expiration = 5 * time.Minute // default 5 minutes
	}

	// Store user registration data along with verification code
	userData := map[string]interface{}{
		"username": req.Username,
		"email":    req.Email,
		"password": req.Password,
		"code":     code,
	}

	// Store data in Redis as hash
	err = db.GetRedisConn().HSet(context.Background(), redisKey, userData).Err()
	if err != nil {
		return nil, err
	}

	// Set expiration for the entire hash
	err = db.GetRedisConn().Expire(context.Background(), redisKey, expiration).Err()
	if err != nil {
		return nil, err
	}

	// Send verification email
	err = sendVerificationEmail(req.Email, req.Username, code)
	if err != nil {
		return nil, fmt.Errorf("failed to send verification email: %v", err)
	}

	return map[string]string{
		"message": "Verification code sent to your email",
		"email":   req.Email,
	}, nil
}

// LoginUser authenticates a user and returns JWT token
func LoginUser(req *LoginRequest) (*AuthResponse, error) {
	// Find user by username
	user, err := repositories.GetUserByUsername(req.Username)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	// Check if user is active
	if user.Status != 1 {
		return nil, errors.New("account is not active")
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, errors.New("invalid credentials")
	}

	// Generate JWT token
	token, err := generateJWTToken(user)
	if err != nil {
		return nil, err
	}

	return &AuthResponse{
		Token: token,
		User:  user,
	}, nil
}

// generateJWTToken generates a JWT token for the user
func generateJWTToken(user *models.User) (string, error) {
	claims := jwt.MapClaims{
		"user_id":  user.ID,
		"username": user.Username,
		"email":    user.Email,
		"role":     user.Role,
		"status":   user.Status,
		"exp":      time.Now().Add(time.Hour * 24).Unix(), // 24 hours expiration
		"iat":      time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(getJWTSecret())
}

// ValidateToken validates a JWT token and returns the claims
func ValidateToken(tokenString string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return getJWTSecret(), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("invalid token")
}

// VerifyEmail verifies email and creates user account
func VerifyEmail(req *VerifyEmailRequest) (*AuthResponse, error) {
	// Get verification data from Redis
	redisKey := fmt.Sprintf("verify:%s:%s", req.Username, req.Email)
	verificationData, err := db.GetRedisConn().HGetAll(context.Background(), redisKey).Result()
	if err != nil {
		return nil, errors.New("verification session expired or invalid")
	}

	// Check if verification data exists
	if len(verificationData) == 0 {
		return nil, errors.New("verification session expired or invalid")
	}

	// Verify the code
	storedCode := verificationData["code"]
	if storedCode != req.Code {
		return nil, errors.New("invalid verification code")
	}

	// Check if user already exists (double check)
	exists, err := repositories.CheckUserExists(req.Username, req.Email)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New("username or email already exists")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// Create user
	user := &models.User{
		Username: req.Username,
		Email:    req.Email,
		Password: string(hashedPassword),
		Status:   1, // Active by default
		Role:     0, // Regular user
	}

	if err := repositories.CreateUser(user); err != nil {
		return nil, err
	}

	// Delete verification data from Redis
	db.GetRedisConn().Del(context.Background(), redisKey)

	// Generate JWT token
	token, err := generateJWTToken(user)
	if err != nil {
		return nil, err
	}

	return &AuthResponse{
		Token: token,
		User:  user,
	}, nil
}

// generateVerificationCode generates a 6-digit verification code
func generateVerificationCode() string {
	code := rand.IntN(900000) + 100000 // 100000 to 999999
	return strconv.Itoa(code)
}

// sendVerificationEmail sends verification email to user
func sendVerificationEmail(email, username, code string) error {
	smtpHost := viper.GetString("email.smtp.host")
	smtpPort := viper.GetInt("email.smtp.port")
	smtpUsername := viper.GetString("email.smtp.username")
	smtpPassword := viper.GetString("email.smtp.password")
	fromEmail := viper.GetString("email.from")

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
	d.TLSConfig = nil // Use STARTTLS

	return d.DialAndSend(m)
}
