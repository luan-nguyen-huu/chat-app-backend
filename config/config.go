package config

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/sethvargo/go-envconfig"
	"github.com/joho/godotenv"
)

type Config struct {
	DB   DBAttributes `env:",prefix=DB_"`
}

type DBAttributes struct {
	Dsn      string `env:"DSN"`
	Host     string `env:"HOST, default=127.0.0.1"`
	Port     int    `env:"PORT, default=5432"`
	Database string `env:"DATABASE, default=lusca"`
	Username string `env:"USERNAME, default=postgres_user"`
	Password string `env:"PASSWORD, default=postgres_pw"`
	SSLMode  string `env:"SSL_MODE, default=disable"`
}

func (c *Config) GetDSN() string {
	if c.DB.Dsn != "" {
		return c.DB.Dsn
	}

	dsn := "host=%s port=%d user=%s password=%s dbname=%s sslmode=%s"
	return fmt.Sprintf(dsn, c.DB.Host, c.DB.Port, c.DB.Username, c.DB.Password, c.DB.Database, c.DB.SSLMode)
}

func Load() Config {
	ctx := context.Background()
	_ = godotenv.Load()
	var c Config
	if err := envconfig.Process(ctx, &c); err != nil {
		slog.Default().ErrorContext(ctx, "Failed to load config", slog.Any("error", err))
	}
	return c
}