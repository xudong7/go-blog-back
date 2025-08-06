package models

import "time"

type User struct {
	ID        int       `json:"id" gorm:"primaryKey"`
	Email     string    `json:"email" gorm:"unique;not null"`
	Password  string    `json:"password" gorm:"not null"`
	Username  string    `json:"username" gorm:"default:''"`
	Bio       string    `json:"bio" gorm:"default:''"`
	Avatar    string    `json:"avatar" gorm:"default:''"`
	Role      int       `json:"role" gorm:"default:0;comment:0-普通用户，1-管理员"`
	Status    int       `json:"status" gorm:"default:0;comment:0-未启用，1-启用"`
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

// 用戶註冊請求
type RegisterUserRequest struct {
	Email string `json:"email" binding:"required,email"`
}

// 驗證信息請求
type VerifyEmailRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,password"`
	Code     string `json:"code" binding:"required"`
}

// 用戶登錄請求
type LoginUserRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,password"`
}

// 用戶登錄響應
type LoginUserResponse struct {
	Email string `json:"email"`
	Token string `json:"token"`
}

// 用戶信息返回格式
type ReturnUserResponse struct {
	ID        int    `json:"id"`
	Email     string `json:"email"`
	Username  string `json:"username"`
	Bio       string `json:"bio"`
	Avatar    string `json:"avatar"`
	Role      int    `json:"role"`
	Status    int    `json:"status"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// 用戶上下文信息
type UserContextInfo struct {
	UserID int    `json:"user_id"`
	Email  string `json:"email"`
	Role   int    `json:"role"`
}
