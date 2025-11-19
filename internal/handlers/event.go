package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/ilgazcolak/insider-case/internal/models"
	"github.com/ilgazcolak/insider-case/internal/services"
)

type EventHandler struct {
	Service *services.EventService
}

func NewEventHandler(s *services.EventService) *EventHandler {
	return &EventHandler{Service: s}
}

func (h *EventHandler) CreateEvent(c *fiber.Ctx) error {
	var evt models.Event
	if err := c.BodyParser(&evt); err != nil {
		return fiber.ErrBadRequest
	}
	
	if err := h.Service.Process(evt); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"status": "ok"})
}
