package news

import "time"

type News struct {
	Id       int       `json:"id"`
	Date     time.Time `json:"date"`
	Title    string    `json:"title" binding:"required"`
	Text     string    `json:"text" binding:"required"`
	User     User      `json:"user"`
	Comments []Comment `json:"comments"`
}

type Comment struct {
	Id     int       `json:"id"`
	Date   time.Time `json:"date"`
	Text   string    `json:"text" binding:"required"`
	UserId int       `json:"userId" db:"user_id"`
	NewsId int       `json:"newsId" db:"news_id"`
}
