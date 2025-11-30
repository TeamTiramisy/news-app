package service

import (
	"news"
	"news/pkg/repository"
)

type NewsService struct {
	repo repository.News
}

func NewNewsService(repo repository.News) *NewsService {
	return &NewsService{repo: repo}
}

func (s *NewsService) CreateNews(news news.News) (news.News, error) {
	return s.repo.CreateNews(news)
}

func (s *NewsService) GetAllNews() ([]news.News, error) {
	return s.repo.GetAllNews()
}

func (s *NewsService) GetById(id int) (news.News, error) {
	return s.repo.GetById(id)
}

func (s *NewsService) Delete(id int) error {
	return s.repo.Delete(id)
}

func (s *NewsService) Update(id int, news news.News) (news.News, error) {
	return s.repo.Update(id, news)
}
