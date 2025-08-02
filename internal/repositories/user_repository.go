package repositories

import (
	"go-blog-back/internal/db"
	"go-blog-back/internal/models"
)

// 根据用户ID获取用户信息
func GetUserByID(id int) (*models.User, error) {
	var user models.User
	if err := db.GetMysqlConn().
		Where("id = ?", id).
		First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// 根据用户名获取用户信息
func GetUserByUsername(username string) (*models.User, error) {
	var user models.User
	if err := db.GetMysqlConn().
		Where("username = ?", username).
		First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// 根据用户邮箱获取用户信息
func GetUserByEmail(email string) (*models.User, error) {
	var user models.User
	if err := db.GetMysqlConn().
		Where("email = ?", email).
		First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// 创建新用户
func CreateUser(user *models.User) error {
	return db.GetMysqlConn().Create(user).Error
}

// 更新用户
func UpdateUser(user *models.User) error {
	return db.GetMysqlConn().Save(user).Error
}

// 检查用户是否存在
func CheckUserExists(username, email string) (bool, error) {
	var count int64
	err := db.GetMysqlConn().
		Model(&models.User{}).
		Where("username = ? OR email = ?", username, email).
		Count(&count).Error
	return count > 0, err
}
