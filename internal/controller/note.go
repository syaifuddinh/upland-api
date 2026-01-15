package controller

import (
	"github.com/gofiber/fiber/v2"
	"strconv"

	"github.com/syaifuddinh/upland-api/pkg/web"
	"github.com/syaifuddinh/upland-api/internal/repository"
)

type NoteControllerInterface struct {
	repository repository.NoteRepositoryMethod
}

func NewNoteController(router fiber.Router, repository repository.NoteRepositoryMethod) {
	h := &NoteControllerInterface{
		repository: repository,
	}

	note := router.Group("/notes")

	note.Get("/", h.Get)
	note.Post("/", h.Store)
	note.Get("/:id", h.Show)
	note.Put("/:id", h.Update)
	note.Delete("/:id", h.Destroy)
}

type NoteListParam struct {
	Sort string `query:"sort"`	
}

func (r *NoteControllerInterface) Get(c *fiber.Ctx) error {
	var param NoteListParam
	if err := c.QueryParser(&param); err!= nil {
		return web.Response().WithBadRequest().Send(c)
	}
	if param.Sort == "" {
		param.Sort = "desc"
	}
	response := r.repository.Get(param.Sort)
	return web.Response().WithData(response).Send(c)
}

func (r *NoteControllerInterface) Show(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		web.Response().WithNotFound().Send(c)
	}
	
	response, err := r.repository.Show(id)
	if err != nil {
		return web.Response().WithNotFound().Send(c)
	}
	return web.Response().WithData(response).Send(c)
}

type NoteRequest struct {
	Content string `json:"content"`
}

func (r *NoteControllerInterface) Store(c *fiber.Ctx) error {
	var body NoteRequest
	if err := c.BodyParser(&body); err != nil {
		return web.Response().WithBadRequest().Send(c)
	}

	if body.Content == "" {
		return web.Response().WithBadRequest().Send(c)
	}

	err := r.repository.Store(body.Content)
	if err!= nil {
		return web.Response().WithBadRequest().Send(c)
	}

	return web.Response().Send(c)
}

func (r *NoteControllerInterface) Update(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.Atoi(idParam)
	if err!= nil {
		web.Response().WithNotFound().Send(c)
	}

	var body NoteRequest
	if err := c.BodyParser(&body); err!= nil {
		return web.Response().WithBadRequest().Send(c)
	}

	if body.Content == "" {
		return web.Response().WithBadRequest().Send(c)
	}

	err = r.repository.Update(id, body.Content)
	if err!= nil {
		return web.Response().WithNotFound().Send(c)
	}

	return web.Response().Send(c)
}

func (r *NoteControllerInterface) Destroy(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.Atoi(idParam)
	if err!= nil {
		web.Response().WithNotFound().Send(c)
	}


	err = r.repository.Destroy(id)
	if err!= nil {
		return web.Response().WithNotFound().Send(c)
	}

	return web.Response().Send(c)
}