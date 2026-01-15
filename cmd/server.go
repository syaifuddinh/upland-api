package main

import (
	"log"

	
	"github.com/gofiber/fiber/v2"
	"github.com/syaifuddinh/upland-api/internal/controller"
)

func main() {
	app := fiber.New()

	controller.NewNoteController(app)

	log.Fatal(app.Listen(":3000"))
}