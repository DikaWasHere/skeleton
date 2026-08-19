// Command server ini "pintu masuk" aplikasi: load config, bangun semua
// dependency, pasang route, terus jalanin server sampe ada sinyal OS
// (misal Ctrl+C atau kill) yang bilang "udah, matiin".
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/enterprise/fiber-ddd-skeleton/config"
	"github.com/enterprise/fiber-ddd-skeleton/internal/container"
	"github.com/enterprise/fiber-ddd-skeleton/internal/interfaces/http/middleware"
	"github.com/enterprise/fiber-ddd-skeleton/internal/interfaces/http/router"
	"github.com/enterprise/fiber-ddd-skeleton/pkg/logger"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/rs/zerolog"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	log := logger.New(cfg.Log.Level, cfg.Log.Format)
	log.Info().Str("env", cfg.App.Env).Msg("starting " + cfg.App.Name)

	c, err := container.Build(cfg, log)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to build dependency container")
	}

	app := fiber.New(fiber.Config{
		ReadTimeout:  cfg.HTTP.ReadTimeout,
		WriteTimeout: cfg.HTTP.WriteTimeout,
		ErrorHandler: middleware.NewErrorHandler(log),
		AppName:      cfg.App.Name,
	})

	app.Use(recover.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: cfg.HTTP.AllowedOrigins,
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET, POST, PUT, PATCH, DELETE, OPTIONS",
	}))
	app.Use(middleware.RequestID())
	app.Use(middleware.RequestLogger(log))

	router.Register(app, c.Handlers, c.TokenManager)

	// Server-nya dijalanin di goroutine terpisah, biar main() bisa lanjut
	// "nunggu" sinyal shutdown tanpa nge-block proses listen di atas.
	go func() {
		addr := ":" + cfg.HTTP.Port
		log.Info().Str("addr", addr).Msg("http server listening")
		if err := app.Listen(addr); err != nil {
			log.Fatal().Err(err).Msg("http server stopped unexpectedly")
		}
	}()

	waitForShutdown(app, c, log, cfg.HTTP.ShutdownTimeout)
}

// waitForShutdown nunggu sinyal berhenti dari OS (Ctrl+C / kill), terus
// matiin server secara "graceful" — request yang lagi jalan dikasih
// kesempatan selesai dulu (sampe batas timeout), baru abis itu koneksi
// database ditutup. Jadi gak ada request yang tiba-tiba keputus paksa.
func waitForShutdown(app *fiber.App, c *container.Container, log zerolog.Logger, timeout time.Duration) {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	log.Info().Msg("shutdown signal received, draining connections")

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	if err := app.ShutdownWithContext(ctx); err != nil {
		log.Error().Err(err).Msg("error during http server shutdown")
	}

	if err := c.Close(); err != nil {
		log.Error().Err(err).Msg("error closing database connections")
	}

	log.Info().Msg("shutdown complete")
}
