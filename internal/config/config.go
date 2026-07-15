// Package config собирает все настройки приложения из переменных окружения.
// Один источник правды: весь код читает конфиг отсюда, а не os.Getenv напрямую.
package config

import (
	"fmt"
	"os"
)

type Config struct {
	HTTPAddr string
	DB       DBConfig
}

type DBConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

// DSN — строка подключения к Postgres в формате, который понимает pgx.
func (c DBConfig) DSN() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		c.User, c.Password, c.Host, c.Port, c.Name, c.SSLMode,
	)
}

// Load читает окружение. Если переменной нет — берётся значение по умолчанию.
func Load() Config {
	return Config{
		HTTPAddr: env("HTTP_ADDR", ":8080"),
		DB: DBConfig{
			Host:     env("DB_HOST", "localhost"),
			Port:     env("DB_PORT", "5432"),
			User:     env("DB_USER", "app"),
			Password: env("DB_PASSWORD", "secret"),
			Name:     env("DB_NAME", "mentoring"),
			SSLMode:  env("DB_SSLMODE", "disable"),
		},
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
