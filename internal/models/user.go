package models

import "time"

type User struct {
	ID        int       `json:"id" gorm:"primaryKey"`
	Username  string    `json:"username" gorm:"unique;not null"`
	Password  string    `json:"password" gorm:"not null"`
	Nickname  string    `json:"nickname" gorm:"default:''"`
	Bio       string    `json:"bio" gorm:"default:''"`
	Avatar    string    `json:"avatar" gorm:"default:''"`
	Role      int       `json:"role" gorm:"default:0;comment:0-普通用户，1-管理员"`
	Status    int       `json:"status" gorm:"default:0;comment:0-未启用，1-启用"`
	Email     string    `json:"email" gorm:"unique;not null"`
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}
