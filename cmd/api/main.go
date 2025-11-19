package main

import (
	"github.com/gofiber/fiber/v2"
	"github.com/ilgazcolak/insider-case/internal/database"
	"github.com/ilgazcolak/insider-case/internal/router"
	"log"
)

func main() {
	db := database.Connect()
	app := fiber.New()
	router.SetupRoutes(app, db)
	
	log.Fatal(app.Listen(":3000"))
}
