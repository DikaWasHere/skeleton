// Package router isinya cuma nyambung-nyambungin route HTTP ke handler
// sama middleware-nya. Gak ada logic bisnis sama sekali di sini — murni
// "colok-colokan" doang.
package router

import (
	"path/filepath"

	"github.com/enterprise/fiber-ddd-skeleton/config"
	"github.com/enterprise/fiber-ddd-skeleton/internal/interfaces/http/handler"
	"github.com/enterprise/fiber-ddd-skeleton/internal/interfaces/http/middleware"
	"github.com/enterprise/fiber-ddd-skeleton/pkg/jwtutil"
	"github.com/gofiber/fiber/v2"
)

type Handlers struct {
	Auth       *handler.AuthHandler
	User       *handler.UserHandler
	DocumentCR *handler.DocumentCRHandler
	Health     *handler.HealthHandler
}

func Register(app *fiber.App, h Handlers, tokenManager *jwtutil.Manager) {
	app.Get("/livez", h.Health.Liveness)
	app.Get("/readyz", h.Health.Readiness)

	v1 := app.Group("/api/v1")

	authGroup := v1.Group("/auth")
	authGroup.Post("/register", h.Auth.Register)
	authGroup.Post("/login", h.Auth.Login)
	authGroup.Post("/refresh", h.Auth.Refresh)
	authGroup.Post("/logout", h.Auth.Logout)

	users := v1.Group("/users", middleware.JWTAuth(tokenManager))
	users.Get("/me", h.User.Me)
	users.Get("/", middleware.RequireRole("admin"), h.User.List)
	users.Get("/:id", middleware.RequireRole("admin"), h.User.GetByID)
	users.Put("/:id", middleware.RequireRole("admin"), h.User.Update)
	users.Delete("/:id", middleware.RequireRole("admin"), h.User.Deactivate)

	app.Static("/attachment", filepath.Join(config.ProjectRootPath, "public", "attachment"))

	//Document CR
	docCR := v1.Group("/doc-cr")
	docCR.Post("", h.DocumentCR.GetAll)
}
