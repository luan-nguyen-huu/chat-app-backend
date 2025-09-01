package config

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"
	"github.com/sethvargo/go-envconfig"
)

var (
	Cfg = Load()
)

type Config struct {
	API         APIConfig      `env:",prefix=API_"`
	DB   		DBAttributes `env:",prefix=DB_"`
	Token 		TokenConfig   `env:",prefix=TOKEN_"`
	HttpHandler *chi.Mux
	Frontend    string         `env:"FRONTEND_URL, default=http://localhost:3000"`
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

type APIConfig struct {
	Host     string `env:"SERVER_HOST, default=0.0.0.0"`
	Port     int    `env:"SERVER_PORT, default=8080"`
	LogLevel string `env:"LOG_LEVEL, default=WARN"`
}

type TokenConfig struct {
	AccessSecretKey 	string        `env:"ACCESS_SECRET_KEY, default=supersecret_access"`
	RefreshSecretKey 	string       `env:"REFRESH_SECRET_KEY, default=supersecret_refresh"`
	Secure     			bool          `env:"SECURE, default=true"`
	AccessTTL  			time.Duration `env:"ACCESS_TTL, default=5m"`
	RefreshTTL 			time.Duration `env:"REFRESH_TTL, default=24h"`
	TestToken  			string        `env:"TEST, default=nothing_here"`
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