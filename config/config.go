// Package config
package config

import (
	"fmt"
	"log"

	httpserver "github.com/Amirhan0/mentoring-backend/internal/infrastructure/http/server"
	"github.com/Amirhan0/mentoring-backend/internal/infrastructure/jwt"
	"github.com/Amirhan0/mentoring-backend/internal/infrastructure/logger"
	"github.com/Amirhan0/mentoring-backend/internal/infrastructure/otel"
	"github.com/Amirhan0/mentoring-backend/internal/infrastructure/postgres"
	"github.com/Amirhan0/mentoring-backend/internal/infrastructure/redis"
	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

// App holds basic application metadata.
type App struct {
	Name    string `envconfig:"APP_NAME" required:"true"`
	Version string `envconfig:"APP_VERSION" required:"true"`
}

// Config represents the complete application configuration.
type Config struct {
	App      App
	HTTP     httpserver.Config
	JWT      jwt.Config
	Logger   logger.Config
	OTEL     otel.Config
	Postgres postgres.Config
	Redis    redis.Config
}

// New loads the configuration from environment variables and .end file.
func New() (Config, error) {
	var config Config

	err := godotenv.Load(".env")
	if err != nil {
		log.Printf("warning: .env not loaded: %v", err)
	}

	err = envconfig.Process("", &config)
	if err != nil {
		return config, fmt.Errorf("envconfig.Process: %w", err)
	}
	return config, nil
}
