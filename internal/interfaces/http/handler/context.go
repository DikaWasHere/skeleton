package handler

import (
	"github.com/enterprise/fiber-ddd-skeleton/internal/interfaces/http/middleware"
	"github.com/enterprise/fiber-ddd-skeleton/pkg/apperror"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// currentUserID ngambil ID user yang lagi login, yang tadinya udah
// "dititipin" sama middleware JWT auth ke request context setelah
// token-nya berhasil diverifikasi.
func currentUserID(c *fiber.Ctx) (uuid.UUID, *apperror.AppError) {
	raw, ok := c.Locals(middleware.LocalsUserIDKey).(string)
	if !ok || raw == "" {
		return uuid.UUID{}, apperror.Unauthorized("authentication required")
	}

	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.UUID{}, apperror.Unauthorized("invalid authentication context")
	}
	return id, nil
}
