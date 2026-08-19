package config

import (
	"fmt"
	"strings"
	"time"

	"path/filepath"
	"runtime"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

// ni punya gweh
var (
	_, b, _, _      = runtime.Caller(0)
	ProjectRootPath = filepath.Join(filepath.Dir(b), "../")
)

// Config ini "induk" dari semua konfigurasi aplikasi, isinya diambil dari
// environment variable. Tiap subsistem (HTTP, JWT, DB, dll) punya struct-nya
// masing-masing biar rapi dan gampang dicari, gak numpuk jadi satu.
type Config struct {
	App         AppConfig
	HTTP        HTTPConfig
	JWT         JWTConfig
	Log         LogConfig
	MasterDB    DatabaseConfig // DB utama buat nulis data (dipake GORM)
	ReportingDB DatabaseConfig // DB kedua buat baca data aja, misal read replica atau khusus reporting (dipake SQLX)
}

type AppConfig struct {
	Name string `mapstructure:"APP_NAME"`
	Env  string `mapstructure:"APP_ENV"` // isinya salah satu: local | development | staging | production
}

type HTTPConfig struct {
	Port            string        `mapstructure:"HTTP_PORT"`
	ReadTimeout     time.Duration `mapstructure:"HTTP_READ_TIMEOUT"`
	WriteTimeout    time.Duration `mapstructure:"HTTP_WRITE_TIMEOUT"`
	ShutdownTimeout time.Duration `mapstructure:"HTTP_SHUTDOWN_TIMEOUT"`
	AllowedOrigins  string        `mapstructure:"HTTP_ALLOWED_ORIGINS"`
}

type JWTConfig struct {
	AccessSecret    string        `mapstructure:"JWT_ACCESS_SECRET"`
	RefreshSecret   string        `mapstructure:"JWT_REFRESH_SECRET"`
	AccessTokenTTL  time.Duration `mapstructure:"JWT_ACCESS_TOKEN_TTL"`
	RefreshTokenTTL time.Duration `mapstructure:"JWT_REFRESH_TOKEN_TTL"`
	Issuer          string        `mapstructure:"JWT_ISSUER"`
}

type LogConfig struct {
	Level  string `mapstructure:"LOG_LEVEL"`
	Format string `mapstructure:"LOG_FORMAT"` // pilihannya: json | console
}

type DatabaseConfig struct {
	Host            string        `mapstructure:"HOST"`
	Port            string        `mapstructure:"PORT"`
	User            string        `mapstructure:"USER"`
	Password        string        `mapstructure:"PASSWORD"`
	Name            string        `mapstructure:"NAME"`
	SSLMode         string        `mapstructure:"SSLMODE"`
	MaxOpenConns    int           `mapstructure:"MAX_OPEN_CONNS"`
	MaxIdleConns    int           `mapstructure:"MAX_IDLE_CONNS"`
	ConnMaxLifetime time.Duration `mapstructure:"CONN_MAX_LIFETIME"`
}

func (d DatabaseConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		d.Host, d.Port, d.User, d.Password, d.Name, d.SSLMode,
	)
}

// Load bakal baca konfigurasi dari file .env (kalau ada) sama environment
// variable di sistem, terus nge-set default value yang masuk akal, dan
// balikin Config yang udah divalidasi. Jadi kalau ada yang lupa isi env
// wajib, langsung ketauan pas app start, bukan pas lagi jalan.
func Load() (*Config, error) {
	_ = godotenv.Load() // file .env sifatnya opsional aja (misal di production biasanya emang gak ada file .env)

	v := viper.New()
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	setDefaults(v)

	cfg := &Config{
		App: AppConfig{
			Name: v.GetString("APP_NAME"),
			Env:  v.GetString("APP_ENV"),
		},
		HTTP: HTTPConfig{
			Port:            v.GetString("HTTP_PORT"),
			ReadTimeout:     v.GetDuration("HTTP_READ_TIMEOUT"),
			WriteTimeout:    v.GetDuration("HTTP_WRITE_TIMEOUT"),
			ShutdownTimeout: v.GetDuration("HTTP_SHUTDOWN_TIMEOUT"),
			AllowedOrigins:  v.GetString("HTTP_ALLOWED_ORIGINS"),
		},
		JWT: JWTConfig{
			AccessSecret:    v.GetString("JWT_ACCESS_SECRET"),
			RefreshSecret:   v.GetString("JWT_REFRESH_SECRET"),
			AccessTokenTTL:  v.GetDuration("JWT_ACCESS_TOKEN_TTL"),
			RefreshTokenTTL: v.GetDuration("JWT_REFRESH_TOKEN_TTL"),
			Issuer:          v.GetString("JWT_ISSUER"),
		},
		Log: LogConfig{
			Level:  v.GetString("LOG_LEVEL"),
			Format: v.GetString("LOG_FORMAT"),
		},
		MasterDB: DatabaseConfig{
			Host:            v.GetString("MASTER_DB_HOST"),
			Port:            v.GetString("MASTER_DB_PORT"),
			User:            v.GetString("MASTER_DB_USER"),
			Password:        v.GetString("MASTER_DB_PASSWORD"),
			Name:            v.GetString("MASTER_DB_NAME"),
			SSLMode:         v.GetString("MASTER_DB_SSLMODE"),
			MaxOpenConns:    v.GetInt("MASTER_DB_MAX_OPEN_CONNS"),
			MaxIdleConns:    v.GetInt("MASTER_DB_MAX_IDLE_CONNS"),
			ConnMaxLifetime: v.GetDuration("MASTER_DB_CONN_MAX_LIFETIME"),
		},
		ReportingDB: DatabaseConfig{
			Host:            v.GetString("REPORTING_DB_HOST"),
			Port:            v.GetString("REPORTING_DB_PORT"),
			User:            v.GetString("REPORTING_DB_USER"),
			Password:        v.GetString("REPORTING_DB_PASSWORD"),
			Name:            v.GetString("REPORTING_DB_NAME"),
			SSLMode:         v.GetString("REPORTING_DB_SSLMODE"),
			MaxOpenConns:    v.GetInt("REPORTING_DB_MAX_OPEN_CONNS"),
			MaxIdleConns:    v.GetInt("REPORTING_DB_MAX_IDLE_CONNS"),
			ConnMaxLifetime: v.GetDuration("REPORTING_DB_CONN_MAX_LIFETIME"),
		},
	}

	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("config: %w", err)
	}

	return cfg, nil
}

func setDefaults(v *viper.Viper) {
	v.SetDefault("APP_NAME", "fiber-ddd-skeleton")
	v.SetDefault("APP_ENV", "local")

	v.SetDefault("HTTP_PORT", "8080")
	v.SetDefault("HTTP_READ_TIMEOUT", 10*time.Second)
	v.SetDefault("HTTP_WRITE_TIMEOUT", 10*time.Second)
	v.SetDefault("HTTP_SHUTDOWN_TIMEOUT", 15*time.Second)
	v.SetDefault("HTTP_ALLOWED_ORIGINS", "*")

	v.SetDefault("JWT_ACCESS_TOKEN_TTL", 15*time.Minute)
	v.SetDefault("JWT_REFRESH_TOKEN_TTL", 7*24*time.Hour)
	v.SetDefault("JWT_ISSUER", "fiber-ddd-skeleton")

	v.SetDefault("LOG_LEVEL", "info")
	v.SetDefault("LOG_FORMAT", "json")

	v.SetDefault("MASTER_DB_SSLMODE", "disable")
	v.SetDefault("MASTER_DB_MAX_OPEN_CONNS", 25)
	v.SetDefault("MASTER_DB_MAX_IDLE_CONNS", 5)
	v.SetDefault("MASTER_DB_CONN_MAX_LIFETIME", 30*time.Minute)

	v.SetDefault("REPORTING_DB_SSLMODE", "disable")
	v.SetDefault("REPORTING_DB_MAX_OPEN_CONNS", 15)
	v.SetDefault("REPORTING_DB_MAX_IDLE_CONNS", 5)
	v.SetDefault("REPORTING_DB_CONN_MAX_LIFETIME", 30*time.Minute)
}

func (c *Config) validate() error {
	var missing []string

	if c.JWT.AccessSecret == "" {
		missing = append(missing, "JWT_ACCESS_SECRET")
	}
	if c.JWT.RefreshSecret == "" {
		missing = append(missing, "JWT_REFRESH_SECRET")
	}
	if c.MasterDB.Host == "" {
		missing = append(missing, "MASTER_DB_HOST")
	}
	if c.MasterDB.Name == "" {
		missing = append(missing, "MASTER_DB_NAME")
	}
	if c.ReportingDB.Host == "" {
		missing = append(missing, "REPORTING_DB_HOST")
	}
	if c.ReportingDB.Name == "" {
		missing = append(missing, "REPORTING_DB_NAME")
	}

	if len(missing) > 0 {
		return fmt.Errorf("missing required environment variables: %s", strings.Join(missing, ", "))
	}
	return nil
}

func (c *Config) IsProduction() bool {
	return strings.EqualFold(c.App.Env, "production")
}
