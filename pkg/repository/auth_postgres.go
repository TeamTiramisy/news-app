package repository

import (
	"news"

	"github.com/jmoiron/sqlx"
)

const (
	createUser = "INSERT INTO users (username, password, firstname, lastname, role) VALUES ($1, $2, $3, $4, $5) RETURNING id, username, firstname, lastname, role"
	getUser    = "SELECT  id, username, password, firstname, lastname, role FROM users WHERE username = $1 AND password = $2"
)

type AuthPostgres struct {
	db *sqlx.DB
}

func NewAuthPostgres(db *sqlx.DB) *AuthPostgres {
	return &AuthPostgres{db: db}
}

func (r *AuthPostgres) CreateUser(user news.User) (news.User, error) {
	var userCreated news.User

	row := r.db.QueryRow(createUser, user.Username, user.Password, user.Firstname, user.Lastname, user.Role)
	err := row.Scan(
		&userCreated.Id,
		&userCreated.Username,
		&userCreated.Firstname,
		&userCreated.Lastname,
		&userCreated.Role,
	)
	if err != nil {
		return userCreated, err
	}
	return userCreated, nil
}

func (r *AuthPostgres) GetUser(username, password string) (news.User, error) {
	var user news.User
	err := r.db.Get(&user, getUser, username, password)

	return user, err
}
