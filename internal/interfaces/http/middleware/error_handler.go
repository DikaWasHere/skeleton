package middleware

import (
	"errors"

	"github.com/enterprise/fiber-ddd-skeleton/pkg/apperror"
	"github.com/enterprise/fiber-ddd-skeleton/pkg/response"
	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog"
)

// NewErrorHandler ini "jaring pengaman" terakhir buat error yang lolos.
// Soalnya di codebase ini, biasanya tiap handler udah nanganin error-nya
// sendiri lewat response.Fail. Jadi fungsi ini cuma nangkep sisa-sisanya:
// error routing (404), error internal Fiber, atau kalau ada handler yang
// lupa nulis response-nya sendiri dan cuma "return err" gitu aja.
func NewErrorHandler(log zerolog.Logger) fiber.ErrorHandler {
	return func(c *fiber.Ctx, err error) error {
		var fiberErr *fiber.Error
		if errors.As(err, &fiberErr) {
			return response.Fail(c, apperror.New(apperror.CodeBadRequest, fiberErr.Code, fiberErr.Message))
		}

		appErr := apperror.As(err)
		if appErr.Status >= 500 {
			log.Error().Str("request_id", requestIDFrom(c)).Err(err).Msg("unhandled_error")
		}
		return response.Fail(c, appErr)
	}
}
