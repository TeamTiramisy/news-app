package repository

import (
	"news"

	"github.com/jmoiron/sqlx"
)

type Authorization interface {
	CreateUser(user news.User) (news.User, error)
	GetUser(username, password string) (news.User, error)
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

type Repository struct {
	Authorization
	News
	Comment
}

func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{
		Authorization: NewAuthPostgres(db),
		News:          NewNewsPostgres(db),
		Comment:       NewCommentPostgres(db),
	}
}
