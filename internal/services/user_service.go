package services

import (
	"go-blog-back/internal/models"
	"go-blog-back/internal/repositories"
)

// GetUserByID retrieves a user by their ID using the user repository.
func GetUserByID(id int) (*models.User, error) {
	user, err := repositories.GetUserByID(id)
	if err != nil {
		return nil, err
	}
	return user, nil
}
