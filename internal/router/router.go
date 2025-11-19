package router

import (
	"github.com/gofiber/fiber/v2"
	"github.com/ilgazcolak/insider-case/internal/handlers"
	"github.com/ilgazcolak/insider-case/internal/repository"
	"github.com/ilgazcolak/insider-case/internal/services"
	"gorm.io/gorm"
)

func SetupRoutes(app *fiber.App, db *gorm.DB) {
	eRepo := repository.NewEventRepository(db)
	eService := services.NewEventService(eRepo)
	eHandler := handlers.NewEventHandler(eService)
	
	mRepo := repository.NewMetricsRepository(db)
	mService := services.NewMetricsService(mRepo)
	mHandler := handlers.NewMetricsHandler(mService)
	
	app.Post("/events", eHandler.CreateEvent)
	app.Get("/metrics", mHandler.GetMetrics)
}
