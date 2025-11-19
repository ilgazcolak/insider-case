package repository

import (
	"github.com/ilgazcolak/insider-case/internal/models"
	"gorm.io/gorm"
)

type MetricsRepository struct {
	DB *gorm.DB
}

func NewMetricsRepository(db *gorm.DB) *MetricsRepository {
	return &MetricsRepository{DB: db}
}

func (r *MetricsRepository) GetMetrics(eventName string, from, to int64) ([]models.MetricsResponse, error) {
	var result []models.MetricsResponse
	query := `
        SELECT channel, COUNT(*) as total, COUNT(DISTINCT user_id) as unique_users
        FROM events
        WHERE event_name = ? AND timestamp BETWEEN ? AND ?
        GROUP BY channel;
    `
	err := r.DB.Raw(query, eventName, from, to).Scan(&result).Error
	return result, err
}
