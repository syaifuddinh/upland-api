package controller

import (
	"github.com/gofiber/fiber/v2"

	"github.com/syaifuddinh/upland-api/pkg/web"
)

type NoteControllerInterface struct {
}

func NewNoteController(router fiber.Router) {
	h := &NoteControllerInterface{}

	note := router.Group("/v1/note")

	note.Get("/", h.Get)
	note.Get("/:id", h.Show)
}

func (h *NoteControllerInterface) Get(c *fiber.Ctx) error {
	return web.Response().Send(c)
}

func (h *NoteControllerInterface) Show(c *fiber.Ctx) error {
	id := c.Params("id")
	response := map[string]string{
		"id": id,
	}
	return web.Response().WithData(response).Send(c)
}