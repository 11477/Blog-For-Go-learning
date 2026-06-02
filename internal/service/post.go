package service

import (
	"errors"

	"github.com/yincharm/go-learn/internal/model"
	"github.com/yincharm/go-learn/internal/repository"
)

type PostService struct {
	repo *repository.PostRepo
}

func NewPostService(repo *repository.PostRepo) *PostService {
	return &PostService{repo: repo}
}

func (s *PostService) List() ([]model.Post, error) {
	return s.repo.List()
}

func (s *PostService) FindByID(id int) (*model.Post, error) {
	return s.repo.FindByID(id)
}

func (s *PostService) Create(title, content string, userID int) (*model.Post, error) {
	return s.repo.Create(title, content, userID)
}

func (s *PostService) Update(id, userID int, title, content string) error {
	post, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	if post.UserID != userID {
		return errors.New("unauthorized")
	}
	return s.repo.Update(id, title, content)
}

func (s *PostService) Delete(id, userID int) error {
	post, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	if post.UserID != userID {
		return errors.New("unauthorized")
	}
	return s.repo.Delete(id)
}
