// Package response ini isinya satu "amplop" JSON standar yang dipakai
// semua endpoint buat balesan. Jadi siapapun yang consume API kita,
// bentuk response-nya konsisten terus, gak ganti-ganti tiap endpoint.
package response

import (
	"github.com/enterprise/fiber-ddd-skeleton/pkg/apperror"
	"github.com/gofiber/fiber/v2"
)

type Envelope struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   *ErrorBody  `json:"error,omitempty"`
	Meta    *Meta       `json:"meta,omitempty"`
}

type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type Meta struct {
	Page       int   `json:"page,omitempty"`
	PageSize   int   `json:"page_size,omitempty"`
	TotalItems int64 `json:"total_items,omitempty"`
	TotalPages int   `json:"total_pages,omitempty"`
}

func OK(c *fiber.Ctx, message string, data interface{}) error {
	return c.Status(fiber.StatusOK).JSON(Envelope{Success: true, Message: message, Data: data})
}

func Created(c *fiber.Ctx, message string, data interface{}) error {
	return c.Status(fiber.StatusCreated).JSON(Envelope{Success: true, Message: message, Data: data})
}

func Paginated(c *fiber.Ctx, message string, data interface{}, meta *Meta) error {
	return c.Status(fiber.StatusOK).JSON(Envelope{Success: true, Message: message, Data: data, Meta: meta})
}

func NoContent(c *fiber.Ctx) error {
	return c.SendStatus(fiber.StatusNoContent)
}

// Fail ngubah AppError jadi amplop error standar, pakai status/code
// yang emang udah nempel di error-nya sendiri. Tinggal panggil, beres.
func Fail(c *fiber.Ctx, err *apperror.AppError) error {
	return c.Status(err.Status).JSON(Envelope{
		Success: false,
		Error: &ErrorBody{
			Code:    string(err.Code),
			Message: err.Message,
		},
	})
}
