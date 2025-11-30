package service

import (
	"news"
	"news/pkg/repository"
)

type CommentService struct {
	repo repository.Comment
}

func NewCommentService(repo repository.Comment) *CommentService {
	return &CommentService{repo: repo}
}

func (s *CommentService) CreateComment(comment news.Comment) (news.Comment, error) {
	return s.repo.CreateComment(comment)
}

func (s *CommentService) GetAllComment(newsId int) ([]news.Comment, error) {
	return s.repo.GetAllComment(newsId)
}

func (s *CommentService) GetCommentById(id int) (news.Comment, error) {
	return s.repo.GetCommentById(id)
}

func (s *CommentService) DeleteComment(id int) error {
	return s.repo.DeleteComment(id)
}

func (s *CommentService) UpdateComment(id int, comment news.Comment) (news.Comment, error) {
	return s.repo.UpdateComment(id, comment)
}
