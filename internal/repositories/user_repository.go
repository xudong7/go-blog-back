package repositories

import (
	"go-blog-back/internal/db"
	"go-blog-back/internal/models"
)

// GetUserByID retrieves a user by their ID from the database.
func GetUserByID(id int) (*models.User, error) {
	var user models.User
	if err := db.GetMysqlConn().
		Where("id = ?", id).
		First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserByUsername retrieves a user by username from the database.
func GetUserByUsername(username string) (*models.User, error) {
	var user models.User
	if err := db.GetMysqlConn().
		Where("username = ?", username).
		First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserByEmail retrieves a user by email from the database.
func GetUserByEmail(email string) (*models.User, error) {
	var user models.User
	if err := db.GetMysqlConn().
		Where("email = ?", email).
		First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// CreateUser creates a new user in the database.
func CreateUser(user *models.User) error {
	return db.GetMysqlConn().Create(user).Error
}

// UpdateUser updates a user in the database.
func UpdateUser(user *models.User) error {
	return db.GetMysqlConn().Save(user).Error
}

// CheckUserExists checks if a user exists by username or email.
func CheckUserExists(username, email string) (bool, error) {
	var count int64
	err := db.GetMysqlConn().
		Model(&models.User{}).
		Where("username = ? OR email = ?", username, email).
		Count(&count).Error
	return count > 0, err
}
