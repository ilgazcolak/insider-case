package services

import "github.com/ilgazcolak/insider-case/internal/repository"

type MetricsService struct {
	Repo *repository.MetricsRepository
}

func NewMetricsService(repo *repository.MetricsRepository) *MetricsService {
	return &MetricsService{Repo: repo}
}

func (s *MetricsService) Get(name string, from, to int64) (any, error) {
	return s.Repo.GetMetrics(name, from, to)
}
