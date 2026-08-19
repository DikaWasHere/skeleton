package database

import (
	"fmt"
	"time"

	"github.com/enterprise/fiber-ddd-skeleton/config"
	_ "github.com/jackc/pgx/v5/stdlib" // ini "driver" postgres yang otomatis kedaftar sebagai "pgx", walau gak kepake langsung
	"github.com/jmoiron/sqlx"
)

// NewSqlxConnection buka koneksi SQLX ke PostgreSQL. Ini dipakai buat
// database reporting/read, soalnya query SQL manual yang kita tulis
// sendiri (raw SQL) bisa lebih ngebut dibanding query hasil generate
// ORM — cocok banget buat kebutuhan agregasi/laporan/list data.
func NewSqlxConnection(cfg config.DatabaseConfig) (*sqlx.DB, error) {
	db, err := sqlx.Connect("pgx", cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("sqlx: connect: %w", err)
	}

	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxLifetime(cfg.ConnMaxLifetime)

	return db, nil
}

func PingSqlxWithTimeout(db *sqlx.DB, timeout time.Duration) error {
	done := make(chan error, 1)
	go func() { done <- db.Ping() }()

	select {
	case err := <-done:
		return err
	case <-time.After(timeout):
		return fmt.Errorf("database ping timed out after %s", timeout)
	}
}
