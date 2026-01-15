package main

import (
	"log"

	
	"github.com/gofiber/fiber/v2"
	"github.com/syaifuddinh/upland-api/internal/controller"
	"github.com/syaifuddinh/upland-api/internal/repository"
)

func main() {
	app := fiber.New()
	noteRepository := repository.NewNoteRepository()
	controller.NewNoteController(app, noteRepository)

	log.Fatal(app.Listen(":3000"))
}