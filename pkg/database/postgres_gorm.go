// Package database ini tukang bikin koneksi ke PostgreSQL, baik lewat
// GORM (buat master/write DB) maupun SQLX (buat reporting/read DB).
package database

import (
	"fmt"
	"time"

	"github.com/enterprise/fiber-ddd-skeleton/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// NewGormConnection buka koneksi GORM ke PostgreSQL pakai DatabaseConfig
// yang dikasih. Ini dipakai buat master DB (yang buat nulis data), soalnya
// enaknya GORM itu di ORM-nya — mapping struct ke tabel jadi gampang,
// gak perlu nulis query manual mulu.
func NewGormConnection(cfg config.DatabaseConfig, gormLogLevel logger.LogLevel) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(cfg.DSN()), &gorm.Config{
		Logger: logger.Default.LogMode(gormLogLevel),
	})
	if err != nil {
		return nil, fmt.Errorf("gorm: open connection: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("gorm: get underlying sql.DB: %w", err)
	}

	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)

	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("gorm: ping: %w", err)
	}

	return db, nil
}

// PingGormWithTimeout ngecek koneksi DB tapi dikasih batas waktu. Ini
// penting biar kalau DB-nya lagi ngambek/stuck, health check kita gak
// ikutan nge-hang selama-lamanya nunggu jawaban yang gak pernah dateng.
func PingGormWithTimeout(db *gorm.DB, timeout time.Duration) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- sqlDB.Ping() }()

	select {
	case err := <-done:
		return err
	case <-time.After(timeout):
		return fmt.Errorf("database ping timed out after %s", timeout)
	}
}
