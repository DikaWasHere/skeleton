package handler

import (
	"time"

	"github.com/enterprise/fiber-ddd-skeleton/pkg/database"
	"github.com/enterprise/fiber-ddd-skeleton/pkg/response"
	"github.com/gofiber/fiber/v2"
	"github.com/jmoiron/sqlx"
	"gorm.io/gorm"
)

const pingTimeout = 2 * time.Second

type HealthHandler struct {
	masterDB    *gorm.DB
	reportingDB *sqlx.DB
}

func NewHealthHandler(masterDB *gorm.DB, reportingDB *sqlx.DB) *HealthHandler {
	return &HealthHandler{masterDB: masterDB, reportingDB: reportingDB}
}

// Liveness cuma laporan "proses ini masih idup gak", tanpa ngecek
// dependency lain sama sekali (gak nyentuh DB dll).
func (h *HealthHandler) Liveness(c *fiber.Ctx) error {
	return response.OK(c, "alive", fiber.Map{"status": "ok"})
}

// Readiness ini yang beneran ngecek apakah service ini siap ngelayanin
// traffic atau enggak — dicek dari master DB dan reporting DB, dua-duanya
// harus bisa dijangkau.
func (h *HealthHandler) Readiness(c *fiber.Ctx) error {
	checks := fiber.Map{}
	healthy := true

	if err := database.PingGormWithTimeout(h.masterDB, pingTimeout); err != nil {
		checks["master_db"] = "unreachable: " + err.Error()
		healthy = false
	} else {
		checks["master_db"] = "ok"
	}

	if err := database.PingSqlxWithTimeout(h.reportingDB, pingTimeout); err != nil {
		checks["reporting_db"] = "unreachable: " + err.Error()
		healthy = false
	} else {
		checks["reporting_db"] = "ok"
	}

	if !healthy {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
			"success": false,
			"checks":  checks,
		})
	}

	return response.OK(c, "ready", checks)
}
