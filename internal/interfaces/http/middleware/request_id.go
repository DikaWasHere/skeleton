package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

const (
	HeaderRequestID = "X-Request-ID"
	LocalsRequestID = "request_id"
)

// RequestID nempelin ID unik ke tiap request (atau pake ID yang udah
// dikasih sama proxy/load balancer di depannya kalau ada), biar log sama
// response error bisa ditelusurin dari ujung ke ujung — gampang banget
// pas lagi debug "request yang mana sih yang error tadi?".
func RequestID() fiber.Handler {
	return func(c *fiber.Ctx) error {
		id := c.Get(HeaderRequestID)
		if id == "" {
			id = uuid.New().String()
		}
		c.Locals(LocalsRequestID, id)
		c.Set(HeaderRequestID, id)
		return c.Next()
	}
}
