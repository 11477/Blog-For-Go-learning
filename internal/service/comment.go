package service

import (
	"errors"

	"github.com/yincharm/go-learn/internal/model"
	"github.com/yincharm/go-learn/internal/repository"
)

type CommentService struct {
	repo *repository.CommentRepo
}

func NewCommentService(repo *repository.CommentRepo) *CommentService {
	return &CommentService{repo: repo}
}

func (s *CommentService) ListByPostID(postID int) ([]model.Comment, error) {
	return s.repo.ListByPostID(postID)
}

func (s *CommentService) Create(content string, postID, userID int) (*model.Comment, error) {
	return s.repo.Create(content, postID, userID)
}

func (s *CommentService) Delete(id, userID int) error {
	comment, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	if comment.UserID != userID {
		return errors.New("unauthorized")
	}
	return s.repo.Delete(id)
}
