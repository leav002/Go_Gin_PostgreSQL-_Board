package service

import (
	"gogin-board/model"
	"gogin-board/repository"
)

type PostService struct {
	repo *repository.PostRepository
}

func NewPostService(repo *repository.PostRepository) *PostService {
	return &PostService{repo: repo}
}

func (s *PostService) CreatePost(post *model.Post) error {
	return s.repo.Create(post)
}

func (s *PostService) GetAllPosts() ([]model.Post, error) {
	return s.repo.GetAll()
}

func (s *PostService) GetPostByID(id uint) (model.Post, error) {
	return s.repo.GetByID(id)
}

func (s *PostService) UpdatePost(post *model.Post) error {
	return s.repo.Update(post)
}

func (s *PostService) DeletePost(id uint) error {
	return s.repo.Delete(id)
}
