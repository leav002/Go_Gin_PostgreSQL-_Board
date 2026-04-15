package repository

import (
	"gogin-board/database"
	"gogin-board/model"
)

type UserRepository struct{}

func NewUserRepository() *UserRepository {
	return &UserRepository{}
}

func (r *UserRepository) Create(user *model.User) error {
	return database.DB.Create(user).Error
}

func (r *UserRepository) GetByUsername(username string) (model.User, error) {
	var user model.User
	err := database.DB.Where("username = ?", username).First(&user).Error
	return user, err
}
