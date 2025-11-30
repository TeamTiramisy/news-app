package service

import (
	"news"
	"news/pkg/repository"
)

type Authorization interface {
	CreateUser(user news.User) (news.User, error)
	GenerateToken(username, password string) (string, error)
	ParseToken(token string) (news.User, error)
}

type News interface {
	CreateNews(news news.News) (news.News, error)
	GetAllNews() ([]news.News, error)
	GetById(id int) (news.News, error)
	Delete(id int) error
	Update(id int, news news.News) (news.News, error)
}

type Comment interface {
	CreateComment(comment news.Comment) (news.Comment, error)
	GetAllComment(newsId int) ([]news.Comment, error)
	GetCommentById(id int) (news.Comment, error)
	DeleteComment(id int) error
	UpdateComment(id int, comment news.Comment) (news.Comment, error)
}

type Service struct {
	Authorization
	News
	Comment
}

func NewService(repos *repository.Repository) *Service {
	return &Service{
		Authorization: NewAuthService(repos.Authorization),
		News:          NewNewsService(repos.News),
		Comment:       NewCommentService(repos.Comment),
	}
}
