package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/ilgazcolak/insider-case/internal/services"
	"strconv"
)

type MetricsHandler struct {
	Service *services.MetricsService
}

func NewMetricsHandler(s *services.MetricsService) *MetricsHandler {
	return &MetricsHandler{Service: s}
}

func (h *MetricsHandler) GetMetrics(c *fiber.Ctx) error {
	eventName := c.Query("event_name")
	fromUnix, _ := strconv.ParseInt(c.Query("from"), 10, 64)
	toUnix, _ := strconv.ParseInt(c.Query("to"), 10, 64)
	
	data, err := h.Service.Get(eventName, fromUnix, toUnix)
	if err != nil {
		return fiber.NewError(500, err.Error())
	}
	return c.JSON(data)
}
