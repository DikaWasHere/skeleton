// Package container ini "composition root"-nya aplikasi — tempat semua
// dependency dibikin SEKALI doang (config, logger, dua koneksi database,
// repository, service, sampe handler), terus disambung-sambungin manual.
// Sengaja gak pake DI framework/reflection apapun, biar alur dependency-nya
// keliatan jelas dan gampang ditelusurin dari atas ke bawah — gak "ajaib".
package container

import (
	"fmt"

	"github.com/enterprise/fiber-ddd-skeleton/config"
	appauth "github.com/enterprise/fiber-ddd-skeleton/internal/application/auth"
	appdoc "github.com/enterprise/fiber-ddd-skeleton/internal/application/documentcr"
	appuser "github.com/enterprise/fiber-ddd-skeleton/internal/application/user"
	gormrepo "github.com/enterprise/fiber-ddd-skeleton/internal/infrastructure/persistence/gorm"

	sqlxrepo "github.com/enterprise/fiber-ddd-skeleton/internal/infrastructure/persistence/sqlx"
	"github.com/enterprise/fiber-ddd-skeleton/internal/interfaces/http/handler"
	"github.com/enterprise/fiber-ddd-skeleton/internal/interfaces/http/router"
	"github.com/enterprise/fiber-ddd-skeleton/pkg/database"
	"github.com/enterprise/fiber-ddd-skeleton/pkg/jwtutil"
	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// Container isinya semua dependency yang "hidupnya" selama aplikasi
// jalan. main() yang pegang kendali penuh atas siklus hidupnya — dipanggil
// Build() pas start, terus Close() pas mau shutdown.
type Container struct {
	Config *config.Config
	Logger zerolog.Logger

	MasterDB    *gorm.DB
	ReportingDB *sqlx.DB

	TokenManager *jwtutil.Manager

	Handlers router.Handlers
}

// Build bikin seluruh dependency graph dari nol. Kalau ada yang gagal di
// sini, dianggap fatal — soalnya service gak boleh jalan setengah-setengah,
// mendingan gak jalan sama sekali daripada error random pas udah dipake.
func Build(cfg *config.Config, log zerolog.Logger) (*Container, error) {
	gormLogLevel := gormlogger.Warn
	if !cfg.IsProduction() {
		gormLogLevel = gormlogger.Info
	}

	masterDB, err := database.NewGormConnection(cfg.MasterDB, gormLogLevel)
	if err != nil {
		return nil, fmt.Errorf("connect master db: %w", err)
	}

	reportingDB, err := database.NewSqlxConnection(cfg.ReportingDB)
	if err != nil {
		return nil, fmt.Errorf("connect reporting db: %w", err)
	}

	tokenManager := jwtutil.NewManager(
		cfg.JWT.AccessSecret,
		cfg.JWT.RefreshSecret,
		cfg.JWT.AccessTokenTTL,
		cfg.JWT.RefreshTokenTTL,
		cfg.JWT.Issuer,
	)

	// Repository-repository (adapter infrastructure yang implementasi port domain).
	userRepo := gormrepo.NewUserRepository(masterDB)
	userQueryRepo := sqlxrepo.NewUserQueryRepository(reportingDB)
	refreshTokenRepo := gormrepo.NewRefreshTokenRepository(masterDB)
	documentCRQueryRepo := sqlxrepo.NewDocumentCRQueryRepository(reportingDB)
	txManager := gormrepo.NewTxManager(masterDB)

	// Application service (tempat use-case-nya jalan).
	authService := appauth.NewService(userRepo, refreshTokenRepo, tokenManager, txManager)
	userService := appuser.NewService(userRepo, userQueryRepo)
	documentCRService := appdoc.NewService(documentCRQueryRepo)

	// Handler HTTP-nya.
	handlers := router.Handlers{
		Auth:       handler.NewAuthHandler(authService),
		User:       handler.NewUserHandler(userService),
		DocumentCR: handler.NewDocumentCRHandler(documentCRService),
		Health:     handler.NewHealthHandler(masterDB, reportingDB),
	}

	return &Container{
		Config:       cfg,
		Logger:       log,
		MasterDB:     masterDB,
		ReportingDB:  reportingDB,
		TokenManager: tokenManager,
		Handlers:     handlers,
	}, nil
}

// Close nutup dua-duanya connection pool database. Aman dipanggil sekali
// aja pas lagi proses graceful shutdown.
func (c *Container) Close() error {
	if sqlDB, err := c.MasterDB.DB(); err == nil {
		_ = sqlDB.Close()
	}
	return c.ReportingDB.Close()
}
