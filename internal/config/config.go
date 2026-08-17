package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Logging  LoggingConfig
	Storage  StorageConfig
	Security SecurityConfig
}

type ServerConfig struct {
	Host            string
	Port            int
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	ShutdownTimeout time.Duration
	AllowedOrigins  []string
}

type DatabaseConfig struct {
	Host            string
	Port            int
	User            string
	Password        string
	Name            string
	SSLMode         string
	MaxOpenConns    int32
	MaxIdleConns    int32
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
}

type LoggingConfig struct {
	Level  string
	Format string
	Output string
}

type StorageConfig struct {
	RootDir        string
	MaxUploadBytes int64
	AllowedTypes   []string
}

type SecurityConfig struct {
	RequestIDHeader string
}

func Load() (*Config, error) {
	cfg := &Config{
		Server: ServerConfig{
			Host:            getenv("SERVER_HOST", "0.0.0.0"),
			Port:            getenvInt("SERVER_PORT", 8080),
			ReadTimeout:     getenvDuration("SERVER_READ_TIMEOUT", 15*time.Second),
			WriteTimeout:    getenvDuration("SERVER_WRITE_TIMEOUT", 30*time.Second),
			ShutdownTimeout: getenvDuration("SERVER_SHUTDOWN_TIMEOUT", 20*time.Second),
			AllowedOrigins:  strings.Split(getenv("SERVER_ALLOWED_ORIGINS", "http://localhost:5173"), ","),
		},
		Database: DatabaseConfig{
			Host:            getenv("DB_HOST", "127.0.0.1"),
			Port:            getenvInt("DB_PORT", 5432),
			User:            getenv("DB_USER", "kitchen"),
			Password:        getenv("DB_PASSWORD", "kitchen"),
			Name:            getenv("DB_NAME", "kitchen"),
			SSLMode:         getenv("DB_SSL_MODE", "disable"),
			MaxOpenConns:    int32(getenvInt("DB_MAX_OPEN_CONNS", 10)),
			MaxIdleConns:    int32(getenvInt("DB_MAX_IDLE_CONNS", 2)),
			ConnMaxLifetime: getenvDuration("DB_CONN_MAX_LIFETIME", 30*time.Minute),
			ConnMaxIdleTime: getenvDuration("DB_CONN_MAX_IDLE_TIME", 5*time.Minute),
		},
		Logging: LoggingConfig{
			Level:  getenv("LOG_LEVEL", "info"),
			Format: getenv("LOG_FORMAT", "json"),
			Output: getenv("LOG_OUTPUT", "stderr"),
		},
		Storage: StorageConfig{
			RootDir:        getenv("STORAGE_ROOT_DIR", "./var/attachments"),
			MaxUploadBytes: int64(getenvInt("STORAGE_MAX_UPLOAD_BYTES", 10*1024*1024)),
			AllowedTypes:   strings.Split(getenv("STORAGE_ALLOWED_TYPES", "image/jpeg,image/png,image/webp,application/pdf"), ","),
		},
		Security: SecurityConfig{
			RequestIDHeader: "X-Request-Id",
		},
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (c *Config) Validate() error {
	if c.Server.Port <= 0 || c.Server.Port > 65535 {
		return fmt.Errorf("invalid server port: %d", c.Server.Port)
	}
	if c.Database.Name == "" {
		return fmt.Errorf("database name must be set")
	}
	if c.Storage.MaxUploadBytes <= 0 {
		return fmt.Errorf("storage max upload bytes must be positive")
	}
	if len(c.Storage.AllowedTypes) == 0 {
		return fmt.Errorf("at least one allowed upload type required")
	}
	return nil
}

func (c *Config) DatabaseDSN() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		c.Database.User, c.Database.Password,
		c.Database.Host, c.Database.Port,
		c.Database.Name, c.Database.SSLMode,
	)
}

func getenv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

func getenvInt(key string, fallback int) int {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

func getenvDuration(key string, fallback time.Duration) time.Duration {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}
