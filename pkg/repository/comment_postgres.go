package repository

import (
	"news"

	"github.com/jmoiron/sqlx"
)

const (
	createComment  = "INSERT INTO comment (date, text, user_id, news_id) VALUES (NOW(), $1, $2, $3) RETURNING id, date, text, user_id, news_id"
	getCommentAll  = "SELECT id, date, text, user_id, news_id FROM comment WHERE news_id = $1"
	getCommentById = "SELECT id, date, text, user_id, news_id FROM comment WHERE id = $1"
	deleteComment  = "DELETE FROM comment WHERE id = $1"
	updateComment  = "UPDATE comment SET text = $1 WHERE id = $2 RETURNING id, date, text, user_id, news_id"
)

type CommentPostgres struct {
	db *sqlx.DB
}

func NewCommentPostgres(db *sqlx.DB) *CommentPostgres {
	return &CommentPostgres{db: db}
}

func (r *CommentPostgres) CreateComment(comment news.Comment) (news.Comment, error) {
	var createdComment news.Comment

	row := r.db.QueryRow(createComment, comment.Text, comment.UserId, comment.NewsId)
	err := row.Scan(
		&createdComment.Id,
		&createdComment.Date,
		&createdComment.Text,
		&createdComment.UserId,
		&createdComment.NewsId,
	)

	if err != nil {
		return createdComment, err
	}
	return createdComment, nil
}

func (r *CommentPostgres) GetAllComment(newsId int) ([]news.Comment, error) {
	var comments []news.Comment

	if err := r.db.Select(&comments, getCommentAll, newsId); err != nil {
		return nil, err
	}

	return comments, nil
}

func (r *CommentPostgres) GetCommentById(id int) (news.Comment, error) {
	var comment news.Comment

	if err := r.db.Get(&comment, getCommentById, id); err != nil {
		return comment, err
	}

	return comment, nil
}

func (r *CommentPostgres) DeleteComment(id int) error {
	_, err := r.db.Exec(deleteComment, id)
	return err
}

func (r *CommentPostgres) UpdateComment(id int, comment news.Comment) (news.Comment, error) {
	var commentUpdate news.Comment

	row := r.db.QueryRow(updateComment, comment.Text, id)
	err := row.Scan(
		&commentUpdate.Id,
		&commentUpdate.Date,
		&commentUpdate.Text,
		&commentUpdate.UserId,
		&commentUpdate.NewsId,
	)

	if err != nil {
		return commentUpdate, err
	}

	return commentUpdate, nil
}
