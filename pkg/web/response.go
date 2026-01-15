package web

import (
	"net/http"
	"github.com/gofiber/fiber/v2"
)

type ResponseInterface struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    any 		`json:"data",omitempty`
	Status  int 	
}
type DefaultResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    any 		`json:"data",omitempty`
}

func Response() *ResponseInterface {
	return &ResponseInterface{
		Success: true,
		Message: "success",
		Status:  http.StatusOK,
	}	
}

func (res *ResponseInterface) WithMessage(message string) *ResponseInterface {
	res.Message = message

	return res
}

func (res *ResponseInterface) WithData(data any) *ResponseInterface {
	res.Data = data

	return res	
}

func (res *ResponseInterface) WithNotFound() *ResponseInterface {
	res.Success = false
	res.Message = "not found"
	res.Status = http.StatusNotFound

	return res
}
func (res *ResponseInterface) WithBadRequest() *ResponseInterface {
	res.Success = false
	res.Message = "bad request"
	res.Status = http.StatusBadRequest

	return res
}

func (res *ResponseInterface) Send(ctx *fiber.Ctx) error {
	response := DefaultResponse{
		Success: res.Success,
		Message: res.Message,
		Data: res.Data,
	}

	return ctx.Status(res.Status).JSON(response)
}