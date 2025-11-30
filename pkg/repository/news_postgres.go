package repository

import (
	"news"
	"time"

	"github.com/jmoiron/sqlx"
)

const (
	createNews     = "INSERT INTO news (date, title, text, user_id) VALUES (NOW(), $1, $2, $3) RETURNING id, date, title, text"
	getUserId      = "SELECT  id, username, firstname, lastname, role FROM users WHERE id = $1"
	getAllComments = "SELECT id, date, text, user_id, news_id FROM comment WHERE news_id = $1"
	getAllNews     = "SELECT id, date, title, text FROM news"
	getById        = "SELECT id, date, title, text, user_id FROM news WHERE id = $1"
	delete         = "DELETE FROM news WHERE id = $1"
	update         = "UPDATE news SET title = $1, text = $2 WHERE id = $3 RETURNING id, date, title, text, user_id"
)

type NewsPostgres struct {
	db *sqlx.DB
}

func NewNewsPostgres(db *sqlx.DB) *NewsPostgres {
	return &NewsPostgres{db: db}
}

func (r *NewsPostgres) CreateNews(input news.News) (news.News, error) {
	var createdNews news.News
	var user news.User

	if err := r.db.Get(&user, getUserId, input.User.Id); err != nil {
		return createdNews, err
	}

	row := r.db.QueryRow(createNews, input.Title, input.Text, input.User.Id)
	err := row.Scan(
		&createdNews.Id,
		&createdNews.Date,
		&createdNews.Title,
		&createdNews.Text,
	)

	createdNews.User = user

	if err != nil {
		return createdNews, err
	}
	return createdNews, nil
}

func (r *NewsPostgres) GetAllNews() ([]news.News, error) {
	var newsPosts []news.News

	if err := r.db.Select(&newsPosts, getAllNews); err != nil {
		return nil, err
	}

	return newsPosts, nil
}

func (r *NewsPostgres) GetById(id int) (news.News, error) {
	var commentsAll []news.Comment
	var user news.User
	var newsReturn news.News
	var dto newsDto

	if err := r.db.Get(&dto, getById, id); err != nil {
		return newsReturn, err
	}

	if err := r.db.Select(&commentsAll, getAllComments, dto.Id); err != nil {
		return newsReturn, err
	}

	if err := r.db.Get(&user, getUserId, dto.UserId); err != nil {
		return newsReturn, err
	}
	newsReturn = news.News{Id: dto.Id, Date: dto.Date, Title: dto.Title, Text: dto.Text, User: user, Comments: commentsAll}
	return newsReturn, nil
}

func (r *NewsPostgres) Delete(id int) error {
	_, err := r.db.Exec(delete, id)
	return err
}

func (r *NewsPostgres) Update(id int, input news.News) (news.News, error) {
	var updateNews news.News
	var user news.User
	var commentsAll []news.Comment

	row := r.db.QueryRow(update, input.Title, input.Text, id)
	err := row.Scan(
		&updateNews.Id,
		&updateNews.Date,
		&updateNews.Title,
		&updateNews.Text,
		&updateNews.User.Id,
	)

	if err != nil {
		return updateNews, err
	}

	if err := r.db.Get(&user, getUserId, updateNews.User.Id); err != nil {
		return updateNews, err
	}

	if err := r.db.Select(&commentsAll, getAllComments, id); err != nil {
		return updateNews, err
	}

	updateNews.User = user
	updateNews.Comments = commentsAll
	return updateNews, nil
}

type newsDto struct {
	Id     int       `json:"id"`
	Date   time.Time `json:"date"`
	Title  string    `json:"title" binding:"required"`
	Text   string    `json:"text" binding:"required"`
	UserId int       `json:"userId" db:"user_id"`
}
