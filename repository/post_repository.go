package repository

import (
	"gogin-board/database"
	"gogin-board/model"
)

type PostRepository struct{}

func NewPostRepository() *PostRepository {
	return &PostRepository{}
}

func (r *PostRepository) Create(post *model.Post) error {
	return database.DB.Create(post).Error
}

func (r *PostRepository) GetAll() ([]model.Post, error) {
	var posts []model.Post
	err := database.DB.Find(&posts).Error
	return posts, err
}

func (r *PostRepository) GetByID(id uint) (model.Post, error) {
	var post model.Post
	err := database.DB.First(&post, id).Error
	return post, err
}

func (r *PostRepository) Update(post *model.Post) error {
	return database.DB.Save(post).Error
}

func (r *PostRepository) Delete(id uint) error {
	return database.DB.Delete(&model.Post{}, id).Error
}
