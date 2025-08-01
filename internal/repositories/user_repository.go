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
