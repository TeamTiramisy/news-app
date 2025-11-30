package service

import (
	"errors"
	"news"
	"news/pkg/repository"
	"time"

	"github.com/dgrijalva/jwt-go"
)

const signingKey = "c7f8d0e5b9a4f1d2c6e3b7a8d9f1c2b3"
const tokenTTL = 12 * time.Hour

type AuthService struct {
	repo repository.Authorization
}

type tokenClaims struct {
	jwt.StandardClaims
	Id   int    `json:"id"`
	Role string `json:"role"`
}

func NewAuthService(repo repository.Authorization) *AuthService {
	return &AuthService{repo: repo}
}

func (s *AuthService) CreateUser(user news.User) (news.User, error) {
	return s.repo.CreateUser(user)
}

func (s *AuthService) GenerateToken(username, password string) (string, error) {
	user, err := s.repo.GetUser(username, password)
	if err != nil {
		return "", err
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, &tokenClaims{
		jwt.StandardClaims{
			ExpiresAt: time.Now().Add(tokenTTL).Unix(),
			IssuedAt:  time.Now().Unix(),
		},
		user.Id,
		user.Role,
	})

	return token.SignedString([]byte(signingKey))
}

func (s *AuthService) ParseToken(token string) (news.User, error) {
	tokenParse, err := jwt.ParseWithClaims(token, &tokenClaims{},
		func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, errors.New("invalid signing method")
			}
			return []byte(signingKey), nil
		})

	if err != nil {
		return news.User{}, err
	}

	claims, ok := tokenParse.Claims.(*tokenClaims)
	if !ok {
		return news.User{}, errors.New("invalid token")
	}

	return news.User{Id: claims.Id, Role: claims.Role}, err
}
