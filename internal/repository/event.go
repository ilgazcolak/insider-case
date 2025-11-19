package repository

import (
	"github.com/ilgazcolak/insider-case/internal/models"
	"gorm.io/gorm"
)

type EventRepository struct {
	DB *gorm.DB
}

func NewEventRepository(db *gorm.DB) *EventRepository {
	return &EventRepository{DB: db}
}

func (r *EventRepository) Insert(evt models.Event) error {
	return r.DB.Where("id = ?", evt.ID).FirstOrCreate(&evt).Error
}
