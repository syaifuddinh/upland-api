package web

import (
	"net/http"
	"github.com/gofiber/fiber/v2"
)

type DefaultResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    any 		`json:"data",omitempty`
}

func Response() *DefaultResponse {
	return &DefaultResponse{
		Success: true,
		Message: "success",
	}	
}

func (res *DefaultResponse) WithMessage(message string) *DefaultResponse {
	res.Message = message

	return res
}

func (res *DefaultResponse) WithData(data any) *DefaultResponse {
	res.Data = data

	return res	
}

func (res *DefaultResponse) Send(ctx *fiber.Ctx) error {
	status := http.StatusOK

	if !res.Success {
		status = http.StatusBadRequest
	}

	return ctx.Status(status).JSON(res)
}