package services

import (
	"github.com/ilgazcolak/insider-case/internal/models"
	"github.com/ilgazcolak/insider-case/internal/repository"
	"github.com/ilgazcolak/insider-case/internal/validator"
)

type EventService struct {
	Repo *repository.EventRepository
}

func NewEventService(repo *repository.EventRepository) *EventService {
	return &EventService{Repo: repo}
}

func (s *EventService) Process(evt models.Event) error {
	if err := validator.ValidateEvent(evt); err != nil {
		return err
	}
	return s.Repo.Insert(evt)
}
